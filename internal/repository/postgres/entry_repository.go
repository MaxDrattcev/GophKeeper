package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/MaxDrattcev/GophKeeper/internal/repository/retry"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EntryRepository struct {
	pool *pgxpool.Pool
}

func NewEntryRepository(pool *pgxpool.Pool) domain.EntryRepository {
	return &EntryRepository{pool: pool}
}

func (r *EntryRepository) Create(ctx context.Context, entry models.Entry) error {
	query := `
		INSERT INTO entries (id, user_id, type, payload, metadata, binary_object_key, version, deleted, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	return retry.WithRetry(ctx, func() error {
		_, err := r.pool.Exec(ctx, query,
			entry.ID,
			entry.UserID,
			string(entry.Type),
			entry.Payload,
			entry.Metadata,
			nullString(entry.BinaryObjectKey),
			entry.Version,
			entry.Deleted,
			entry.CreatedAt,
			entry.UpdatedAt,
		)
		if err != nil {
			return fmt.Errorf("insert entry: %w", err)
		}
		return nil
	})
}

func (r *EntryRepository) Update(ctx context.Context, entry models.Entry, expectedVersion int64) (models.Entry, error) {
	query := `
		UPDATE entries
		SET payload = $1, metadata = $2, version = version + 1, updated_at = NOW()
		WHERE id = $3 AND user_id = $4 AND version = $5 AND deleted = FALSE
		RETURNING id, user_id, type, payload, metadata, binary_object_key, version, deleted, created_at, updated_at`

	var updated models.Entry
	var entryType string
	var binaryObjectKey *string
	err := retry.WithRetry(ctx, func() error {
		return r.pool.QueryRow(ctx, query,
			entry.Payload,
			entry.Metadata,
			entry.ID,
			entry.UserID,
			expectedVersion,
		).Scan(
			&updated.ID,
			&updated.UserID,
			&entryType,
			&updated.Payload,
			&updated.Metadata,
			&binaryObjectKey,
			&updated.Version,
			&updated.Deleted,
			&updated.CreatedAt,
			&updated.UpdatedAt,
		)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Entry{}, domain.ErrVersionConflict
		}
		return models.Entry{}, fmt.Errorf("update entry: %w", err)
	}
	updated.Type = models.EntryType(entryType)
	updated.BinaryObjectKey = derefString(binaryObjectKey)
	return updated, nil
}

func (r *EntryRepository) GetByID(ctx context.Context, userID, entryID uuid.UUID) (models.Entry, error) {
	query := `
		SELECT id, user_id, type, payload, metadata, binary_object_key, version, deleted, created_at, updated_at
		FROM entries
		WHERE id = $1 AND user_id = $2`

	var entry models.Entry
	var entryType string
	var binaryObjectKey *string
	err := retry.WithRetry(ctx, func() error {
		return r.pool.QueryRow(ctx, query, entryID, userID).Scan(
			&entry.ID,
			&entry.UserID,
			&entryType,
			&entry.Payload,
			&entry.Metadata,
			&binaryObjectKey,
			&entry.Version,
			&entry.Deleted,
			&entry.CreatedAt,
			&entry.UpdatedAt,
		)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Entry{}, domain.ErrEntryNotFound
		}
		return models.Entry{}, fmt.Errorf("get entry: %w", err)
	}
	entry.Type = models.EntryType(entryType)
	entry.BinaryObjectKey = derefString(binaryObjectKey)
	return entry, nil
}

func (r *EntryRepository) ListChangedSince(ctx context.Context, userID uuid.UUID, since time.Time) ([]models.Entry, error) {
	query := `
		SELECT id, user_id, type, payload, metadata, binary_object_key, version, deleted, created_at, updated_at
		FROM entries
		WHERE user_id = $1 AND updated_at > $2
		ORDER BY updated_at ASC`

	var entries []models.Entry
	err := retry.WithRetry(ctx, func() error {
		rows, err := r.pool.Query(ctx, query, userID, since)
		if err != nil {
			return err
		}
		defer rows.Close()

		entries = entries[:0]
		for rows.Next() {
			var entry models.Entry
			var entryType string
			var binaryObjectKey *string
			if err := rows.Scan(
				&entry.ID,
				&entry.UserID,
				&entryType,
				&entry.Payload,
				&entry.Metadata,
				&binaryObjectKey,
				&entry.Version,
				&entry.Deleted,
				&entry.CreatedAt,
				&entry.UpdatedAt,
			); err != nil {
				return err
			}
			entry.Type = models.EntryType(entryType)
			entry.BinaryObjectKey = derefString(binaryObjectKey)
			entries = append(entries, entry)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("list entries: %w", err)
	}
	if entries == nil {
		return []models.Entry{}, nil
	}
	return entries, nil
}

func (r *EntryRepository) SoftDelete(ctx context.Context, userID, entryID uuid.UUID) error {
	query := `
		UPDATE entries
		SET deleted = TRUE, version = version + 1, updated_at = NOW()
		WHERE id = $1 AND user_id = $2 AND deleted = FALSE`

	return retry.WithRetry(ctx, func() error {
		tag, err := r.pool.Exec(ctx, query, entryID, userID)
		if err != nil {
			return fmt.Errorf("soft delete entry: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrEntryNotFound
		}
		return nil
	})
}

func (r *EntryRepository) SoftDeleteWithVersion(ctx context.Context, userID, entryID uuid.UUID, expectedVersion int64) (models.Entry, error) {
	query := `
		UPDATE entries
		SET deleted = TRUE, version = version + 1, updated_at = NOW()
		WHERE id = $1 AND user_id = $2 AND version = $3 AND deleted = FALSE
		RETURNING id, user_id, type, payload, metadata, binary_object_key, version, deleted, created_at, updated_at`

	var updated models.Entry
	var entryType string
	var binaryObjectKey *string
	err := retry.WithRetry(ctx, func() error {
		return r.pool.QueryRow(ctx, query, entryID, userID, expectedVersion).Scan(
			&updated.ID,
			&updated.UserID,
			&entryType,
			&updated.Payload,
			&updated.Metadata,
			&binaryObjectKey,
			&updated.Version,
			&updated.Deleted,
			&updated.CreatedAt,
			&updated.UpdatedAt,
		)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Entry{}, domain.ErrVersionConflict
		}
		return models.Entry{}, fmt.Errorf("soft delete entry with version: %w", err)
	}
	updated.Type = models.EntryType(entryType)
	updated.BinaryObjectKey = derefString(binaryObjectKey)
	return updated, nil
}

func (r *EntryRepository) SetBinaryObjectKey(ctx context.Context, userID, entryID uuid.UUID, key string, expectedVersion int64) (models.Entry, error) {
	query := `
		UPDATE entries
		SET binary_object_key = $1, version = version + 1, updated_at = NOW()
		WHERE id = $2 AND user_id = $3 AND type = $4 AND version = $5 AND deleted = FALSE
		RETURNING id, user_id, type, payload, metadata, binary_object_key, version, deleted, created_at, updated_at`

	var updated models.Entry
	var entryType string
	var binaryObjectKey *string
	err := retry.WithRetry(ctx, func() error {
		return r.pool.QueryRow(ctx, query,
			key,
			entryID,
			userID,
			string(models.EntryTypeBinary),
			expectedVersion,
		).Scan(
			&updated.ID,
			&updated.UserID,
			&entryType,
			&updated.Payload,
			&updated.Metadata,
			&binaryObjectKey,
			&updated.Version,
			&updated.Deleted,
			&updated.CreatedAt,
			&updated.UpdatedAt,
		)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Entry{}, domain.ErrVersionConflict
		}
		return models.Entry{}, fmt.Errorf("set binary object key: %w", err)
	}
	updated.Type = models.EntryType(entryType)
	updated.BinaryObjectKey = derefString(binaryObjectKey)
	return updated, nil
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func nullString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

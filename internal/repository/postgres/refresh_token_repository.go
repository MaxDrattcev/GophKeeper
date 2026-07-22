package postgres

import (
	"context"
	"errors"
	"fmt"
	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/MaxDrattcev/GophKeeper/internal/repository/retry"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshTokenRepository struct {
	pool *pgxpool.Pool
}

func NewRefreshTokenRepository(pool *pgxpool.Pool) domain.RefreshTokenRepository {
	return &RefreshTokenRepository{
		pool: pool,
	}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, refresh models.RefreshToken) error {
	query := "INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at) " +
		"VALUES ($1, $2, $3, $4)"

	return retry.WithRetry(ctx, func() error {
		_, err := r.pool.Exec(ctx, query, refresh.ID, refresh.UserID, refresh.TokenHash, refresh.ExpiresAt)
		if err != nil {
			return fmt.Errorf("insert refresh token: %w", err)
		}
		return nil
	})
}

func (r *RefreshTokenRepository) GetByTokenHash(ctx context.Context, tokenHash string) (models.RefreshToken, error) {
	query := "SELECT id, user_id, token_hash, expires_at, created_at FROM refresh_tokens WHERE token_hash = $1"

	var refresh models.RefreshToken

	err := retry.WithRetry(ctx, func() error {
		return r.pool.QueryRow(ctx, query, tokenHash).Scan(
			&refresh.ID,
			&refresh.UserID,
			&refresh.TokenHash,
			&refresh.ExpiresAt,
			&refresh.CreatedAt,
		)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.RefreshToken{}, domain.ErrTokenHashNotFound
		}
		return models.RefreshToken{}, fmt.Errorf("get user by login: %w", err)
	}
	return refresh, nil
}

func (r *RefreshTokenRepository) Replace(ctx context.Context, oldTokenID uuid.UUID, userID uuid.UUID, newToken models.RefreshToken) error {
	return retry.WithTxRetry(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			"DELETE FROM refresh_tokens WHERE id = $1 AND user_id = $2",
			oldTokenID, userID,
		)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx,
			"INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at) VALUES ($1, $2, $3, $4)",
			newToken.ID, newToken.UserID, newToken.TokenHash, newToken.ExpiresAt,
		)
		return err
	})
}

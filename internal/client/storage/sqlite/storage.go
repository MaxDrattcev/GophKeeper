package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS tokens (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    access_token TEXT NOT NULL,
    refresh_token TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS sync_state (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    last_sync_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS entries (
    id TEXT PRIMARY KEY,
    type TEXT NOT NULL,
    payload BLOB NOT NULL,
    metadata BLOB,
    binary_object_key TEXT,
    binary_local_path TEXT,
    version INTEGER NOT NULL DEFAULT 0,
    deleted INTEGER NOT NULL DEFAULT 0,
    dirty INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_entries_dirty ON entries (dirty);
CREATE INDEX IF NOT EXISTS idx_entries_type ON entries (type);

CREATE TABLE IF NOT EXISTS session_prefs (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    last_login TEXT NOT NULL
);
`

// LocalEntry represents an entry stored in SQLite.
type LocalEntry struct {
	models.Entry
	Dirty           bool
	BinaryLocalPath string
}

// Storage provides local SQLite persistence for the CLI client.
type Storage struct {
	db *sql.DB
}

// Open opens SQLite database and applies schema migrations.
func Open(dbPath, filesDir string) (*Storage, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}
	if err := os.MkdirAll(filesDir, 0o700); err != nil {
		return nil, fmt.Errorf("create files dir: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

type Tokens struct {
	AccessToken  string
	RefreshToken string
	UpdatedAt    time.Time
}

func (s *Storage) SaveTokens(_ context.Context, tokens Tokens) error {
	query := `
		INSERT INTO tokens (id, access_token, refresh_token, updated_at)
		VALUES (1, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			access_token = excluded.access_token,
			refresh_token = excluded.refresh_token,
			updated_at = excluded.updated_at`

	_, err := s.db.Exec(query, tokens.AccessToken, tokens.RefreshToken, tokens.UpdatedAt.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *Storage) GetTokens(_ context.Context) (Tokens, error) {
	query := `SELECT access_token, refresh_token, updated_at FROM tokens WHERE id = 1`
	var tokens Tokens
	var updatedAt string
	err := s.db.QueryRow(query).Scan(&tokens.AccessToken, &tokens.RefreshToken, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Tokens{}, errors.New("tokens not found")
	}
	if err != nil {
		return Tokens{}, err
	}
	tokens.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil {
		return Tokens{}, err
	}
	return tokens, nil
}

func (s *Storage) ClearTokens(_ context.Context) error {
	_, err := s.db.Exec(`DELETE FROM tokens WHERE id = 1`)
	return err
}

func (s *Storage) HasTokens(_ context.Context) bool {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(1) FROM tokens WHERE id = 1`).Scan(&count)
	return err == nil && count > 0
}

func (s *Storage) SaveLastLogin(_ context.Context, login string) error {
	query := `
		INSERT INTO session_prefs (id, last_login)
		VALUES (1, ?)
		ON CONFLICT(id) DO UPDATE SET last_login = excluded.last_login`
	_, err := s.db.Exec(query, login)
	return err
}

func (s *Storage) GetLastLogin(_ context.Context) (string, error) {
	var login string
	err := s.db.QueryRow(`SELECT last_login FROM session_prefs WHERE id = 1`).Scan(&login)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return login, nil
}

func (s *Storage) GetLastSync(_ context.Context) (time.Time, error) {
	var value string
	err := s.db.QueryRow(`SELECT last_sync_at FROM sync_state WHERE id = 1`).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339Nano, value)
}

func (s *Storage) SetLastSync(_ context.Context, ts time.Time) error {
	query := `
		INSERT INTO sync_state (id, last_sync_at)
		VALUES (1, ?)
		ON CONFLICT(id) DO UPDATE SET last_sync_at = excluded.last_sync_at`
	_, err := s.db.Exec(query, ts.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *Storage) SaveEntry(_ context.Context, entry LocalEntry) error {
	query := `
		INSERT INTO entries (
			id, type, payload, metadata, binary_object_key, binary_local_path,
			version, deleted, dirty, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			type = excluded.type,
			payload = excluded.payload,
			metadata = excluded.metadata,
			binary_object_key = excluded.binary_object_key,
			binary_local_path = excluded.binary_local_path,
			version = excluded.version,
			deleted = excluded.deleted,
			dirty = excluded.dirty,
			updated_at = excluded.updated_at`

	_, err := s.db.Exec(query,
		entry.ID.String(),
		string(entry.Type),
		entry.Payload,
		entry.Metadata,
		nullString(entry.BinaryObjectKey),
		nullString(entry.BinaryLocalPath),
		entry.Version,
		boolInt(entry.Deleted),
		boolInt(entry.Dirty),
		entry.CreatedAt.UTC().Format(time.RFC3339Nano),
		entry.UpdatedAt.UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *Storage) GetEntry(_ context.Context, id uuid.UUID) (LocalEntry, error) {
	query := `
		SELECT id, type, payload, metadata, binary_object_key, binary_local_path,
			version, deleted, dirty, created_at, updated_at
		FROM entries WHERE id = ?`

	var entry LocalEntry
	var entryID, entryType, createdAt, updatedAt string
	var deleted, dirty int
	var binaryObjectKey, binaryLocalPath sql.NullString

	err := s.db.QueryRow(query, id.String()).Scan(
		&entryID,
		&entryType,
		&entry.Payload,
		&entry.Metadata,
		&binaryObjectKey,
		&binaryLocalPath,
		&entry.Version,
		&deleted,
		&dirty,
		&createdAt,
		&updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return LocalEntry{}, errors.New("entry not found")
	}
	if err != nil {
		return LocalEntry{}, err
	}

	entry.ID = uuid.MustParse(entryID)
	entry.Type = models.EntryType(entryType)
	entry.Deleted = deleted == 1
	entry.Dirty = dirty == 1
	entry.BinaryObjectKey = binaryObjectKey.String
	entry.BinaryLocalPath = binaryLocalPath.String
	entry.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return LocalEntry{}, err
	}
	entry.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil {
		return LocalEntry{}, err
	}
	return entry, nil
}

func (s *Storage) ListEntries(_ context.Context, entryType models.EntryType, includeDeleted bool) ([]LocalEntry, error) {
	query := `
		SELECT id, type, payload, metadata, binary_object_key, binary_local_path,
			version, deleted, dirty, created_at, updated_at
		FROM entries`
	args := make([]any, 0, 2)
	where := make([]string, 0, 2)

	if entryType != "" {
		where = append(where, "type = ?")
		args = append(args, string(entryType))
	}
	if !includeDeleted {
		where = append(where, "deleted = 0")
	}
	if len(where) > 0 {
		query += " WHERE " + joinWhere(where)
	}
	query += " ORDER BY updated_at DESC"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanEntries(rows)
}

func (s *Storage) ListDirty(_ context.Context) ([]LocalEntry, error) {
	query := `
		SELECT id, type, payload, metadata, binary_object_key, binary_local_path,
			version, deleted, dirty, created_at, updated_at
		FROM entries
		WHERE dirty = 1
		ORDER BY updated_at ASC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanEntries(rows)
}

func (s *Storage) MarkClean(_ context.Context, id uuid.UUID, version int64, binaryObjectKey string) error {
	query := `
		UPDATE entries
		SET dirty = 0, version = ?, binary_object_key = COALESCE(?, binary_object_key), updated_at = updated_at
		WHERE id = ?`
	_, err := s.db.Exec(query, version, nullString(binaryObjectKey), id.String())
	return err
}

func (s *Storage) DeleteEntryLocal(_ context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	query := `
		UPDATE entries
		SET deleted = 1, dirty = 1, updated_at = ?
		WHERE id = ? AND deleted = 0`
	result, err := s.db.Exec(query, now.Format(time.RFC3339Nano), id.String())
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errors.New("entry not found")
	}
	return nil
}

func scanEntries(rows *sql.Rows) ([]LocalEntry, error) {
	entries := make([]LocalEntry, 0)
	for rows.Next() {
		var entry LocalEntry
		var entryID, entryType, createdAt, updatedAt string
		var deleted, dirty int
		var binaryObjectKey, binaryLocalPath sql.NullString

		if err := rows.Scan(
			&entryID,
			&entryType,
			&entry.Payload,
			&entry.Metadata,
			&binaryObjectKey,
			&binaryLocalPath,
			&entry.Version,
			&deleted,
			&dirty,
			&createdAt,
			&updatedAt,
		); err != nil {
			return nil, err
		}

		entry.ID = uuid.MustParse(entryID)
		entry.Type = models.EntryType(entryType)
		entry.Deleted = deleted == 1
		entry.Dirty = dirty == 1
		entry.BinaryObjectKey = binaryObjectKey.String
		entry.BinaryLocalPath = binaryLocalPath.String
		entry.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
		entry.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedAt)
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func nullString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func joinWhere(parts []string) string {
	result := parts[0]
	for i := 1; i < len(parts); i++ {
		result += " AND " + parts[i]
	}
	return result
}

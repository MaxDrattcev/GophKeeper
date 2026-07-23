package domain

import (
	"context"
	"io"
	"time"

	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

// EntryRepository persists encrypted private data entries.
type EntryRepository interface {
	Create(ctx context.Context, entry models.Entry) error
	Update(ctx context.Context, entry models.Entry, expectedVersion int64) (models.Entry, error)
	GetByID(ctx context.Context, userID, entryID uuid.UUID) (models.Entry, error)
	ListChangedSince(ctx context.Context, userID uuid.UUID, since time.Time) ([]models.Entry, error)
	SoftDelete(ctx context.Context, userID, entryID uuid.UUID) error
	SoftDeleteWithVersion(ctx context.Context, userID, entryID uuid.UUID, expectedVersion int64) (models.Entry, error)
	SetBinaryObjectKey(ctx context.Context, userID, entryID uuid.UUID, key string, expectedVersion int64) (models.Entry, error)
}

// BlobStorage stores binary object payloads outside PostgreSQL.
type BlobStorage interface {
	Put(ctx context.Context, key string, reader io.Reader, size int64) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

// EntryService manages private data entries for authenticated users.
type EntryService interface {
	CreateEntry(ctx context.Context, userID uuid.UUID, input models.CreateEntryInput) (models.Entry, error)
	UpdateEntry(ctx context.Context, userID uuid.UUID, input models.UpdateEntryInput) (models.Entry, error)
	DeleteEntry(ctx context.Context, userID, entryID uuid.UUID) error
	GetEntry(ctx context.Context, userID, entryID uuid.UUID) (models.Entry, error)
	Sync(ctx context.Context, userID uuid.UUID, since time.Time, localChanges []models.SyncChange) (models.SyncResult, error)
	UploadBinary(ctx context.Context, userID, entryID uuid.UUID, reader io.Reader, size int64) (models.Entry, error)
	DownloadBinary(ctx context.Context, userID, entryID uuid.UUID) (io.ReadCloser, error)
}

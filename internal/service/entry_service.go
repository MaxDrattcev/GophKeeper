// Package service implements server-side business logic for auth and private data.
package service

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

type EntryService struct {
	log         *slog.Logger
	entryRepo   domain.EntryRepository
	blobStorage domain.BlobStorage
}

func NewEntryService(log *slog.Logger, entryRepo domain.EntryRepository, blobStorage domain.BlobStorage) domain.EntryService {
	return &EntryService{
		log:         log,
		entryRepo:   entryRepo,
		blobStorage: blobStorage,
	}
}

func (s *EntryService) CreateEntry(ctx context.Context, userID uuid.UUID, input models.CreateEntryInput) (models.Entry, error) {
	if err := validateEntryType(input.Type); err != nil {
		return models.Entry{}, err
	}

	payload := input.Payload
	if payload == nil {
		payload = []byte{}
	}

	now := time.Now().UTC()
	entry := models.Entry{
		ID:        uuid.New(),
		UserID:    userID,
		Type:      input.Type,
		Payload:   payload,
		Metadata:  input.Metadata,
		Version:   1,
		Deleted:   false,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.entryRepo.Create(ctx, entry); err != nil {
		return models.Entry{}, err
	}
	return entry, nil
}

func (s *EntryService) UpdateEntry(ctx context.Context, userID uuid.UUID, input models.UpdateEntryInput) (models.Entry, error) {
	current, err := s.entryRepo.GetByID(ctx, userID, input.ID)
	if err != nil {
		return models.Entry{}, err
	}
	if current.Deleted {
		return models.Entry{}, domain.ErrEntryNotFound
	}

	payload := input.Payload
	if payload == nil {
		payload = []byte{}
	}

	current.Payload = payload
	current.Metadata = input.Metadata
	return s.entryRepo.Update(ctx, current, input.ExpectedVersion)
}

func (s *EntryService) DeleteEntry(ctx context.Context, userID, entryID uuid.UUID) error {
	entry, err := s.entryRepo.GetByID(ctx, userID, entryID)
	if err != nil {
		return err
	}
	if entry.Deleted {
		return domain.ErrEntryNotFound
	}

	if entry.Type == models.EntryTypeBinary && entry.BinaryObjectKey != "" {
		if err := s.blobStorage.Delete(ctx, entry.BinaryObjectKey); err != nil {
			s.log.Warn("failed to delete binary object", "key", entry.BinaryObjectKey, "error", err)
		}
	}

	return s.entryRepo.SoftDelete(ctx, userID, entryID)
}

func (s *EntryService) GetEntry(ctx context.Context, userID, entryID uuid.UUID) (models.Entry, error) {
	entry, err := s.entryRepo.GetByID(ctx, userID, entryID)
	if err != nil {
		return models.Entry{}, err
	}
	if entry.Deleted {
		return models.Entry{}, domain.ErrEntryNotFound
	}
	return entry, nil
}

func (s *EntryService) UploadBinary(ctx context.Context, userID, entryID uuid.UUID, reader io.Reader, size int64) (models.Entry, error) {
	entry, err := s.entryRepo.GetByID(ctx, userID, entryID)
	if err != nil {
		return models.Entry{}, err
	}
	if entry.Deleted {
		return models.Entry{}, domain.ErrEntryNotFound
	}
	if entry.Type != models.EntryTypeBinary {
		return models.Entry{}, domain.ErrInvalidEntryType
	}

	objectKey := binaryObjectKey(userID, entryID)
	if err := s.blobStorage.Put(ctx, objectKey, reader, size); err != nil {
		return models.Entry{}, err
	}

	updated, err := s.entryRepo.SetBinaryObjectKey(ctx, userID, entryID, objectKey, entry.Version)
	if err != nil {
		_ = s.blobStorage.Delete(ctx, objectKey)
		return models.Entry{}, err
	}
	return updated, nil
}

func (s *EntryService) DownloadBinary(ctx context.Context, userID, entryID uuid.UUID) (io.ReadCloser, error) {
	entry, err := s.entryRepo.GetByID(ctx, userID, entryID)
	if err != nil {
		return nil, err
	}
	if entry.Deleted {
		return nil, domain.ErrEntryNotFound
	}
	if entry.Type != models.EntryTypeBinary {
		return nil, domain.ErrInvalidEntryType
	}
	if entry.BinaryObjectKey == "" {
		return nil, domain.ErrBinaryNotUploaded
	}

	return s.blobStorage.Get(ctx, entry.BinaryObjectKey)
}

func validateEntryType(entryType models.EntryType) error {
	switch entryType {
	case models.EntryTypeCredentials, models.EntryTypeText, models.EntryTypeBinary, models.EntryTypeCard:
		return nil
	default:
		return domain.ErrInvalidEntryType
	}
}

func binaryObjectKey(userID, entryID uuid.UUID) string {
	return fmt.Sprintf("%s/%s", userID, entryID)
}

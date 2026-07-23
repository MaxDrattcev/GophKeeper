package service

import (
	"bytes"
	"context"
	"errors"
	"time"

	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

func (s *EntryService) Sync(
	ctx context.Context,
	userID uuid.UUID,
	since time.Time,
	localChanges []models.SyncChange,
) (models.SyncResult, error) {
	applied := make([]models.Entry, 0, len(localChanges))
	conflicts := make([]models.Entry, 0)
	reconciled := make([]models.Entry, 0)

	for _, change := range localChanges {
		result, err := s.applyLocalChange(ctx, userID, change)
		if err != nil {
			return models.SyncResult{}, err
		}
		switch result.kind {
		case syncApplied:
			applied = append(applied, result.entry)
		case syncConflict:
			conflicts = append(conflicts, result.entry)
		case syncReconciled:
			reconciled = append(reconciled, result.entry)
		}
	}

	remoteChanges, err := s.entryRepo.ListChangedSince(ctx, userID, since)
	if err != nil {
		return models.SyncResult{}, err
	}

	return models.SyncResult{
		RemoteChanges: remoteChanges,
		Conflicts:     conflicts,
		Applied:       applied,
		Reconciled:    reconciled,
		ServerTime:    time.Now().UTC(),
	}, nil
}

func sameEntryContent(change models.SyncChange, server models.Entry) bool {
	return bytes.Equal(change.Payload, server.Payload) &&
		bytes.Equal(change.Metadata, server.Metadata) &&
		change.BinaryObjectKey == server.BinaryObjectKey
}

type syncOutcomeKind int

const (
	syncApplied syncOutcomeKind = iota
	syncConflict
	syncSkipped
	syncReconciled
)

type syncOutcome struct {
	kind  syncOutcomeKind
	entry models.Entry
}

func (s *EntryService) applyLocalChange(ctx context.Context, userID uuid.UUID, change models.SyncChange) (syncOutcome, error) {
	if change.ID == uuid.Nil {
		return syncOutcome{}, domain.ErrInvalidSyncChange
	}

	serverEntry, err := s.entryRepo.GetByID(ctx, userID, change.ID)
	if errors.Is(err, domain.ErrEntryNotFound) {
		return s.applyCreate(ctx, userID, change)
	}
	if err != nil {
		return syncOutcome{}, err
	}

	if change.Deleted {
		return s.applyDelete(ctx, userID, change, serverEntry)
	}

	if change.Version == 0 && !serverEntry.Deleted {
		if sameEntryContent(change, serverEntry) {
			return syncOutcome{kind: syncReconciled, entry: serverEntry}, nil
		}
	}

	return s.applyUpdate(ctx, userID, change, serverEntry)
}

func (s *EntryService) applyCreate(ctx context.Context, userID uuid.UUID, change models.SyncChange) (syncOutcome, error) {
	if change.Deleted {
		return syncOutcome{kind: syncSkipped}, nil
	}
	if err := validateEntryType(change.Type); err != nil {
		return syncOutcome{}, err
	}

	payload := change.Payload
	if payload == nil {
		payload = []byte{}
	}

	now := time.Now().UTC()
	entry := models.Entry{
		ID:              change.ID,
		UserID:          userID,
		Type:            change.Type,
		Payload:         payload,
		Metadata:        change.Metadata,
		BinaryObjectKey: change.BinaryObjectKey,
		Version:         1,
		Deleted:         false,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.entryRepo.Create(ctx, entry); err != nil {
		return syncOutcome{}, err
	}
	return syncOutcome{kind: syncApplied, entry: entry}, nil
}

func (s *EntryService) applyDelete(ctx context.Context, userID uuid.UUID, change models.SyncChange, serverEntry models.Entry) (syncOutcome, error) {
	if serverEntry.Deleted {
		return syncOutcome{kind: syncSkipped}, nil
	}
	if change.Version != serverEntry.Version {
		return syncOutcome{kind: syncConflict, entry: serverEntry}, nil
	}

	if serverEntry.Type == models.EntryTypeBinary && serverEntry.BinaryObjectKey != "" {
		if err := s.blobStorage.Delete(ctx, serverEntry.BinaryObjectKey); err != nil {
			s.log.Warn("failed to delete binary object during sync", "key", serverEntry.BinaryObjectKey, "error", err)
		}
	}

	deleted, err := s.entryRepo.SoftDeleteWithVersion(ctx, userID, change.ID, change.Version)
	if err != nil {
		if errors.Is(err, domain.ErrVersionConflict) {
			current, getErr := s.entryRepo.GetByID(ctx, userID, change.ID)
			if getErr != nil {
				return syncOutcome{}, getErr
			}
			return syncOutcome{kind: syncConflict, entry: current}, nil
		}
		return syncOutcome{}, err
	}
	return syncOutcome{kind: syncApplied, entry: deleted}, nil
}

func (s *EntryService) applyUpdate(ctx context.Context, userID uuid.UUID, change models.SyncChange, serverEntry models.Entry) (syncOutcome, error) {
	if serverEntry.Deleted {
		return syncOutcome{kind: syncConflict, entry: serverEntry}, nil
	}
	if change.Version != serverEntry.Version {
		return syncOutcome{kind: syncConflict, entry: serverEntry}, nil
	}

	payload := change.Payload
	if payload == nil {
		payload = []byte{}
	}

	serverEntry.Payload = payload
	serverEntry.Metadata = change.Metadata
	if change.BinaryObjectKey != "" {
		serverEntry.BinaryObjectKey = change.BinaryObjectKey
	}

	updated, err := s.entryRepo.Update(ctx, serverEntry, change.Version)
	if err != nil {
		if errors.Is(err, domain.ErrVersionConflict) {
			current, getErr := s.entryRepo.GetByID(ctx, userID, change.ID)
			if getErr != nil {
				return syncOutcome{}, getErr
			}
			return syncOutcome{kind: syncConflict, entry: current}, nil
		}
		return syncOutcome{}, err
	}
	return syncOutcome{kind: syncApplied, entry: updated}, nil
}

package dto

import (
	"errors"
	"time"

	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var errInvalidSyncChange = errors.New("invalid sync change")

func EntryToProto(entry models.Entry) *gophkeeper.Entry {
	return gophkeeper.Entry_builder{
		Id:              entry.ID.String(),
		Type:            entryTypeToProto(entry.Type),
		Payload:         entry.Payload,
		Metadata:        entry.Metadata,
		Version:         entry.Version,
		Deleted:         entry.Deleted,
		CreatedAt:       timestamppb.New(entry.CreatedAt),
		UpdatedAt:       timestamppb.New(entry.UpdatedAt),
		BinaryObjectKey: entry.BinaryObjectKey,
	}.Build()
}

func EntriesToProto(entries []models.Entry) []*gophkeeper.Entry {
	result := make([]*gophkeeper.Entry, 0, len(entries))
	for _, entry := range entries {
		result = append(result, EntryToProto(entry))
	}
	return result
}

func SyncChangeFromProto(entry *gophkeeper.Entry) (models.SyncChange, error) {
	if entry == nil {
		return models.SyncChange{}, errInvalidSyncChange
	}

	entryID, err := uuid.Parse(entry.GetId())
	if err != nil {
		return models.SyncChange{}, errInvalidSyncChange
	}

	entryType := EntryTypeFromProto(entry.GetType())
	if !entry.GetDeleted() && entryType == "" {
		return models.SyncChange{}, errInvalidSyncChange
	}

	return models.SyncChange{
		ID:              entryID,
		Type:            entryType,
		Payload:         entry.GetPayload(),
		Metadata:        entry.GetMetadata(),
		BinaryObjectKey: entry.GetBinaryObjectKey(),
		Version:         entry.GetVersion(),
		Deleted:         entry.GetDeleted(),
	}, nil
}

func SyncChangesFromProto(entries []*gophkeeper.Entry) ([]models.SyncChange, error) {
	changes := make([]models.SyncChange, 0, len(entries))
	for _, entry := range entries {
		change, err := SyncChangeFromProto(entry)
		if err != nil {
			return nil, err
		}
		changes = append(changes, change)
	}
	return changes, nil
}

func EntryTypeFromProto(entryType gophkeeper.EntryType) models.EntryType {
	switch entryType {
	case gophkeeper.EntryType_ENTRY_TYPE_CREDENTIALS:
		return models.EntryTypeCredentials
	case gophkeeper.EntryType_ENTRY_TYPE_TEXT:
		return models.EntryTypeText
	case gophkeeper.EntryType_ENTRY_TYPE_BINARY:
		return models.EntryTypeBinary
	case gophkeeper.EntryType_ENTRY_TYPE_CARD:
		return models.EntryTypeCard
	default:
		return ""
	}
}

func entryTypeToProto(entryType models.EntryType) gophkeeper.EntryType {
	switch entryType {
	case models.EntryTypeCredentials:
		return gophkeeper.EntryType_ENTRY_TYPE_CREDENTIALS
	case models.EntryTypeText:
		return gophkeeper.EntryType_ENTRY_TYPE_TEXT
	case models.EntryTypeBinary:
		return gophkeeper.EntryType_ENTRY_TYPE_BINARY
	case models.EntryTypeCard:
		return gophkeeper.EntryType_ENTRY_TYPE_CARD
	default:
		return gophkeeper.EntryType_ENTRY_TYPE_UNSPECIFIED
	}
}

// EntryFromProto converts protobuf entry to domain model.
func EntryFromProto(entry *gophkeeper.Entry) (models.Entry, error) {
	if entry == nil {
		return models.Entry{}, errInvalidSyncChange
	}

	entryID, err := uuid.Parse(entry.GetId())
	if err != nil {
		return models.Entry{}, errInvalidSyncChange
	}

	var createdAt, updatedAt time.Time
	if entry.GetCreatedAt() != nil {
		createdAt = entry.GetCreatedAt().AsTime()
	}
	if entry.GetUpdatedAt() != nil {
		updatedAt = entry.GetUpdatedAt().AsTime()
	}

	return models.Entry{
		ID:              entryID,
		Type:            EntryTypeFromProto(entry.GetType()),
		Payload:         entry.GetPayload(),
		Metadata:        entry.GetMetadata(),
		BinaryObjectKey: entry.GetBinaryObjectKey(),
		Version:         entry.GetVersion(),
		Deleted:         entry.GetDeleted(),
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	}, nil
}

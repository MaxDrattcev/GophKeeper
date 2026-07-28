package dto

import (
	"testing"
	"time"

	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestEntryRoundtrip(t *testing.T) {
	id := uuid.New()
	now := time.Now().UTC().Truncate(time.Second)

	entry := models.Entry{
		ID:              id,
		Type:            models.EntryTypeText,
		Payload:         []byte("data"),
		Metadata:        []byte("meta"),
		BinaryObjectKey: "key",
		Version:         3,
		Deleted:         false,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	protoEntry := EntryToProto(entry)
	restored, err := EntryFromProto(protoEntry)
	if err != nil {
		t.Fatalf("from proto: %v", err)
	}
	if restored.ID != id || restored.Version != 3 || restored.Type != models.EntryTypeText {
		t.Fatalf("roundtrip mismatch: %+v", restored)
	}
}

func TestSyncChangesFromProto(t *testing.T) {
	id := uuid.New()
	changes, err := SyncChangesFromProto([]*gophkeeper.Entry{
		gophkeeper.Entry_builder{
			Id:      id.String(),
			Type:    gophkeeper.EntryType_ENTRY_TYPE_CREDENTIALS,
			Payload: []byte("p"),
			Version: 1,
		}.Build(),
	})
	if err != nil {
		t.Fatalf("sync changes: %v", err)
	}
	if len(changes) != 1 || changes[0].ID != id {
		t.Fatalf("unexpected changes: %+v", changes)
	}
}

func TestSyncChangeInvalid(t *testing.T) {
	if _, err := SyncChangeFromProto(nil); err == nil {
		t.Fatal("expected error for nil entry")
	}
	if _, err := SyncChangeFromProto(gophkeeper.Entry_builder{Id: "bad"}.Build()); err == nil {
		t.Fatal("expected error for bad id")
	}
}

func TestEntryTypeMapping(t *testing.T) {
	tests := []struct {
		proto gophkeeper.EntryType
		model models.EntryType
	}{
		{gophkeeper.EntryType_ENTRY_TYPE_TEXT, models.EntryTypeText},
		{gophkeeper.EntryType_ENTRY_TYPE_BINARY, models.EntryTypeBinary},
		{gophkeeper.EntryType_ENTRY_TYPE_CARD, models.EntryTypeCard},
		{gophkeeper.EntryType_ENTRY_TYPE_CREDENTIALS, models.EntryTypeCredentials},
	}
	for _, tc := range tests {
		if got := EntryTypeFromProto(tc.proto); got != tc.model {
			t.Fatalf("proto %v => %q, want %q", tc.proto, got, tc.model)
		}
		entry := EntryToProto(models.Entry{Type: tc.model})
		if entry.GetType() != tc.proto {
			t.Fatalf("model %q => proto %v", tc.model, entry.GetType())
		}
	}
}

func TestEntriesToProto(t *testing.T) {
	id := uuid.New()
	now := timestamppb.Now()
	items := EntriesToProto([]models.Entry{{
		ID:        id,
		Type:      models.EntryTypeText,
		Payload:   []byte("x"),
		Version:   1,
		CreatedAt: now.AsTime(),
		UpdatedAt: now.AsTime(),
	}})
	if len(items) != 1 || items[0].GetId() != id.String() {
		t.Fatalf("unexpected proto entries: %+v", items)
	}
}

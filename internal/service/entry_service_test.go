package service

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

type memoryBlob struct {
	objects map[string][]byte
}

func newMemoryBlob() *memoryBlob {
	return &memoryBlob{objects: make(map[string][]byte)}
}

func (b *memoryBlob) Put(_ context.Context, key string, reader io.Reader, _ int64) error {
	data, err := io.ReadAll(reader)
	if err != nil {
		return err
	}
	b.objects[key] = data
	return nil
}

func (b *memoryBlob) Get(_ context.Context, key string) (io.ReadCloser, error) {
	data, ok := b.objects[key]
	if !ok {
		return nil, domain.ErrBinaryNotUploaded
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (b *memoryBlob) Delete(_ context.Context, key string) error {
	delete(b.objects, key)
	return nil
}

func TestCreateEntryEmptyPayload(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, newMemoryBlob())
	userID := uuid.New()

	entry, err := svc.CreateEntry(context.Background(), userID, models.CreateEntryInput{
		Type:    models.EntryTypeText,
		Payload: nil,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(entry.Payload) != 0 {
		t.Fatalf("expected empty payload, got %d bytes", len(entry.Payload))
	}
}

func TestCreateEntry(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, newMemoryBlob())
	userID := uuid.New()

	entry, err := svc.CreateEntry(context.Background(), userID, models.CreateEntryInput{
		Type:    models.EntryTypeText,
		Payload: []byte("hello"),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if entry.Version != 1 || entry.UserID != userID {
		t.Fatalf("unexpected entry: %+v", entry)
	}
}

func TestCreateEntryInvalidType(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, newMemoryBlob())

	_, err := svc.CreateEntry(context.Background(), uuid.New(), models.CreateEntryInput{
		Type: "unknown",
	})
	if err == nil {
		t.Fatal("expected invalid type error")
	}
}

func TestUpdateEntry(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, newMemoryBlob())
	userID := uuid.New()
	entryID := uuid.New()

	repo.entries[entryID] = models.Entry{
		ID:        entryID,
		UserID:    userID,
		Type:      models.EntryTypeText,
		Payload:   []byte("old"),
		Version:   1,
		UpdatedAt: time.Now().UTC(),
	}

	updated, err := svc.UpdateEntry(context.Background(), userID, models.UpdateEntryInput{
		ID:              entryID,
		Payload:         []byte("new"),
		ExpectedVersion: 1,
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if string(updated.Payload) != "new" || updated.Version != 2 {
		t.Fatalf("unexpected update: %+v", updated)
	}
}

func TestGetEntryNotFoundWhenDeleted(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, newMemoryBlob())
	userID := uuid.New()
	entryID := uuid.New()

	repo.entries[entryID] = models.Entry{
		ID:      entryID,
		UserID:  userID,
		Type:    models.EntryTypeText,
		Deleted: true,
		Version: 1,
	}

	_, err := svc.GetEntry(context.Background(), userID, entryID)
	if err == nil {
		t.Fatal("expected not found")
	}
}

func TestUploadAndDownloadBinary(t *testing.T) {
	repo := newMockEntryRepo()
	blob := newMemoryBlob()
	svc := NewEntryService(slog.Default(), repo, blob)
	userID := uuid.New()
	entryID := uuid.New()

	repo.entries[entryID] = models.Entry{
		ID:      entryID,
		UserID:  userID,
		Type:    models.EntryTypeBinary,
		Version: 1,
	}

	content := []byte("binary-data")
	updated, err := svc.UploadBinary(context.Background(), userID, entryID, bytes.NewReader(content), int64(len(content)))
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	if updated.BinaryObjectKey == "" {
		t.Fatal("expected object key")
	}

	reader, err := svc.DownloadBinary(context.Background(), userID, entryID)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(data, content) {
		t.Fatalf("content mismatch")
	}
}

func TestDeleteEntryRemovesBinary(t *testing.T) {
	repo := newMockEntryRepo()
	blob := newMemoryBlob()
	svc := NewEntryService(slog.Default(), repo, blob)
	userID := uuid.New()
	entryID := uuid.New()
	key := "user/entry"

	repo.entries[entryID] = models.Entry{
		ID:              entryID,
		UserID:          userID,
		Type:            models.EntryTypeBinary,
		BinaryObjectKey: key,
		Version:         1,
	}
	blob.objects[key] = []byte("file")

	if err := svc.DeleteEntry(context.Background(), userID, entryID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, ok := blob.objects[key]; ok {
		t.Fatal("binary object should be deleted")
	}
}

func TestEntryServiceUpdateNotFound(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, newMemoryBlob())

	_, err := svc.UpdateEntry(context.Background(), uuid.New(), models.UpdateEntryInput{
		ID:              uuid.New(),
		Payload:         []byte("x"),
		ExpectedVersion: 1,
	})
	if err == nil {
		t.Fatal("expected not found")
	}
}

func TestGetEntryReturnsErrorForMissing(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, newMemoryBlob())

	_, err := svc.GetEntry(context.Background(), uuid.New(), uuid.New())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDownloadBinaryNotUploaded(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, newMemoryBlob())
	userID := uuid.New()
	entryID := uuid.New()

	repo.entries[entryID] = models.Entry{
		ID:      entryID,
		UserID:  userID,
		Type:    models.EntryTypeBinary,
		Version: 1,
	}

	_, err := svc.DownloadBinary(context.Background(), userID, entryID)
	if err == nil {
		t.Fatal("expected not uploaded error")
	}
}

func TestBinaryObjectKeyFormat(t *testing.T) {
	userID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	entryID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	key := binaryObjectKey(userID, entryID)
	if !strings.Contains(key, userID.String()) || !strings.Contains(key, entryID.String()) {
		t.Fatalf("unexpected key: %s", key)
	}
}

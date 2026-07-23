package service

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

type mockEntryRepo struct {
	entries map[uuid.UUID]models.Entry
}

func newMockEntryRepo() *mockEntryRepo {
	return &mockEntryRepo{entries: make(map[uuid.UUID]models.Entry)}
}

func (m *mockEntryRepo) Create(_ context.Context, entry models.Entry) error {
	m.entries[entry.ID] = entry
	return nil
}

func (m *mockEntryRepo) Update(_ context.Context, entry models.Entry, expectedVersion int64) (models.Entry, error) {
	current, ok := m.entries[entry.ID]
	if !ok {
		return models.Entry{}, domain.ErrEntryNotFound
	}
	if current.Version != expectedVersion {
		return models.Entry{}, domain.ErrVersionConflict
	}
	entry.Version = current.Version + 1
	entry.UpdatedAt = time.Now().UTC()
	m.entries[entry.ID] = entry
	return entry, nil
}

func (m *mockEntryRepo) GetByID(_ context.Context, userID, entryID uuid.UUID) (models.Entry, error) {
	entry, ok := m.entries[entryID]
	if !ok || entry.UserID != userID {
		return models.Entry{}, domain.ErrEntryNotFound
	}
	return entry, nil
}

func (m *mockEntryRepo) ListChangedSince(_ context.Context, userID uuid.UUID, since time.Time) ([]models.Entry, error) {
	var result []models.Entry
	for _, entry := range m.entries {
		if entry.UserID == userID && entry.UpdatedAt.After(since) {
			result = append(result, entry)
		}
	}
	return result, nil
}

func (m *mockEntryRepo) SoftDelete(_ context.Context, userID, entryID uuid.UUID) error {
	entry, err := m.GetByID(context.Background(), userID, entryID)
	if err != nil {
		return err
	}
	entry.Deleted = true
	entry.Version++
	m.entries[entryID] = entry
	return nil
}

func (m *mockEntryRepo) SoftDeleteWithVersion(_ context.Context, userID, entryID uuid.UUID, expectedVersion int64) (models.Entry, error) {
	entry, err := m.GetByID(context.Background(), userID, entryID)
	if err != nil {
		return models.Entry{}, err
	}
	if entry.Version != expectedVersion {
		return models.Entry{}, domain.ErrVersionConflict
	}
	entry.Deleted = true
	entry.Version++
	m.entries[entryID] = entry
	return entry, nil
}

func (m *mockEntryRepo) SetBinaryObjectKey(_ context.Context, userID, entryID uuid.UUID, key string, expectedVersion int64) (models.Entry, error) {
	entry, err := m.GetByID(context.Background(), userID, entryID)
	if err != nil {
		return models.Entry{}, err
	}
	if entry.Version != expectedVersion {
		return models.Entry{}, domain.ErrVersionConflict
	}
	entry.BinaryObjectKey = key
	entry.Version++
	m.entries[entryID] = entry
	return entry, nil
}

type mockBlobStorage struct{}

func (mockBlobStorage) Put(context.Context, string, io.Reader, int64) error { return nil }
func (mockBlobStorage) Get(context.Context, string) (io.ReadCloser, error)  { return nil, nil }
func (mockBlobStorage) Delete(context.Context, string) error                { return nil }

func TestSyncApplyCreate(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, mockBlobStorage{})
	userID := uuid.New()
	entryID := uuid.New()

	result, err := svc.Sync(context.Background(), userID, time.Time{}, []models.SyncChange{{
		ID:      entryID,
		Type:    models.EntryTypeText,
		Payload: []byte("secret"),
		Version: 0,
	}})
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(result.Applied) != 1 {
		t.Fatalf("expected 1 applied, got %d", len(result.Applied))
	}
	if result.Applied[0].Version != 1 {
		t.Fatalf("expected version 1, got %d", result.Applied[0].Version)
	}
}

func TestSyncReconcileDuplicateCreate(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, mockBlobStorage{})
	userID := uuid.New()
	entryID := uuid.New()
	payload := []byte("same")

	existing := models.Entry{
		ID:        entryID,
		UserID:    userID,
		Type:      models.EntryTypeText,
		Payload:   payload,
		Version:   1,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	repo.entries[entryID] = existing

	result, err := svc.Sync(context.Background(), userID, time.Time{}, []models.SyncChange{{
		ID:      entryID,
		Type:    models.EntryTypeText,
		Payload: payload,
		Version: 0,
	}})
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(result.Reconciled) != 1 {
		t.Fatalf("expected 1 reconciled, got applied=%d reconciled=%d conflicts=%d",
			len(result.Applied), len(result.Reconciled), len(result.Conflicts))
	}
}

func TestSyncUpdateConflict(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, mockBlobStorage{})
	userID := uuid.New()
	entryID := uuid.New()

	repo.entries[entryID] = models.Entry{
		ID:        entryID,
		UserID:    userID,
		Type:      models.EntryTypeText,
		Payload:   []byte("server"),
		Version:   2,
		UpdatedAt: time.Now().UTC(),
	}

	result, err := svc.Sync(context.Background(), userID, time.Time{}, []models.SyncChange{{
		ID:      entryID,
		Type:    models.EntryTypeText,
		Payload: []byte("client"),
		Version: 1,
	}})
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(result.Conflicts) != 1 {
		t.Fatalf("expected conflict, got applied=%d conflicts=%d", len(result.Applied), len(result.Conflicts))
	}
}

func TestSyncApplyUpdate(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, mockBlobStorage{})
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

	result, err := svc.Sync(context.Background(), userID, time.Time{}, []models.SyncChange{{
		ID:      entryID,
		Type:    models.EntryTypeText,
		Payload: []byte("new"),
		Version: 1,
	}})
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(result.Applied) != 1 || result.Applied[0].Version != 2 {
		t.Fatalf("unexpected apply result: %+v", result.Applied)
	}
}

func TestSyncInvalidChange(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, mockBlobStorage{})

	_, err := svc.Sync(context.Background(), uuid.New(), time.Time{}, []models.SyncChange{{
		ID: uuid.Nil,
	}})
	if err == nil {
		t.Fatal("expected error for nil id")
	}
}

func TestSyncApplyDelete(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, mockBlobStorage{})
	userID := uuid.New()
	entryID := uuid.New()

	repo.entries[entryID] = models.Entry{
		ID:        entryID,
		UserID:    userID,
		Type:      models.EntryTypeText,
		Payload:   []byte("data"),
		Version:   1,
		UpdatedAt: time.Now().UTC(),
	}

	result, err := svc.Sync(context.Background(), userID, time.Time{}, []models.SyncChange{{
		ID:      entryID,
		Deleted: true,
		Version: 1,
	}})
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(result.Applied) != 1 || !result.Applied[0].Deleted {
		t.Fatalf("expected deleted apply, got %+v", result.Applied)
	}
}

func TestSyncDeleteConflict(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, mockBlobStorage{})
	userID := uuid.New()
	entryID := uuid.New()

	repo.entries[entryID] = models.Entry{
		ID:        entryID,
		UserID:    userID,
		Type:      models.EntryTypeText,
		Version:   2,
		UpdatedAt: time.Now().UTC(),
	}

	result, err := svc.Sync(context.Background(), userID, time.Time{}, []models.SyncChange{{
		ID:      entryID,
		Deleted: true,
		Version: 1,
	}})
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(result.Conflicts) != 1 {
		t.Fatalf("expected conflict, got %+v", result.Conflicts)
	}
}

func TestSyncSkipDeleteOnAlreadyDeleted(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, mockBlobStorage{})
	userID := uuid.New()
	entryID := uuid.New()

	repo.entries[entryID] = models.Entry{
		ID:      entryID,
		UserID:  userID,
		Type:    models.EntryTypeText,
		Version: 2,
		Deleted: true,
	}

	result, err := svc.Sync(context.Background(), userID, time.Time{}, []models.SyncChange{{
		ID:      entryID,
		Deleted: true,
		Version: 2,
	}})
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(result.Applied) != 0 && len(result.Conflicts) != 0 {
		t.Fatalf("expected skipped delete, got %+v", result)
	}
}

func TestSyncSkipCreateDeleted(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, mockBlobStorage{})

	result, err := svc.Sync(context.Background(), uuid.New(), time.Time{}, []models.SyncChange{{
		ID:      uuid.New(),
		Deleted: true,
	}})
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(result.Applied) != 0 {
		t.Fatalf("expected skipped create-delete")
	}
}

func TestSyncPullRemoteChanges(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, mockBlobStorage{})
	userID := uuid.New()
	entryID := uuid.New()
	now := time.Now().UTC()

	repo.entries[entryID] = models.Entry{
		ID:        entryID,
		UserID:    userID,
		Type:      models.EntryTypeText,
		Payload:   []byte("remote"),
		Version:   1,
		UpdatedAt: now,
	}

	result, err := svc.Sync(context.Background(), userID, now.Add(-time.Hour), nil)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(result.RemoteChanges) != 1 {
		t.Fatalf("expected remote changes, got %d", len(result.RemoteChanges))
	}
}

func TestSyncConflictWhenServerDeleted(t *testing.T) {
	repo := newMockEntryRepo()
	svc := NewEntryService(slog.Default(), repo, mockBlobStorage{})
	userID := uuid.New()
	entryID := uuid.New()

	repo.entries[entryID] = models.Entry{
		ID:      entryID,
		UserID:  userID,
		Type:    models.EntryTypeText,
		Version: 2,
		Deleted: true,
	}

	result, err := svc.Sync(context.Background(), userID, time.Time{}, []models.SyncChange{{
		ID:      entryID,
		Type:    models.EntryTypeText,
		Payload: []byte("local"),
		Version: 2,
	}})
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(result.Conflicts) != 1 {
		t.Fatalf("expected conflict, got %+v", result.Conflicts)
	}
}

func TestSameEntryContent(t *testing.T) {
	payload := []byte("data")
	change := models.SyncChange{Payload: payload, Metadata: []byte("m"), BinaryObjectKey: "k"}
	server := models.Entry{Payload: payload, Metadata: []byte("m"), BinaryObjectKey: "k"}
	if !sameEntryContent(change, server) {
		t.Fatal("expected same content")
	}
}

package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

func openTestStorage(t *testing.T) *Storage {
	t.Helper()
	dir := t.TempDir()
	storage, err := Open(filepath.Join(dir, "test.db"), filepath.Join(dir, "files"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	t.Cleanup(func() { _ = storage.Close() })
	return storage
}

func TestTokensAndSession(t *testing.T) {
	ctx := context.Background()
	s := openTestStorage(t)

	if s.HasTokens(ctx) {
		t.Fatal("expected no tokens initially")
	}

	now := time.Now().UTC()
	if err := s.SaveTokens(ctx, Tokens{
		AccessToken:  "access",
		RefreshToken: "refresh",
		UpdatedAt:    now,
	}); err != nil {
		t.Fatalf("save tokens: %v", err)
	}
	if !s.HasTokens(ctx) {
		t.Fatal("expected tokens")
	}

	tokens, err := s.GetTokens(ctx)
	if err != nil {
		t.Fatalf("get tokens: %v", err)
	}
	if tokens.AccessToken != "access" || tokens.RefreshToken != "refresh" {
		t.Fatalf("unexpected tokens: %+v", tokens)
	}

	if err := s.SaveLastLogin(ctx, "alice"); err != nil {
		t.Fatalf("save last login: %v", err)
	}
	login, err := s.GetLastLogin(ctx)
	if err != nil || login != "alice" {
		t.Fatalf("last login = %q err = %v", login, err)
	}

	if err := s.ClearTokens(ctx); err != nil {
		t.Fatalf("clear tokens: %v", err)
	}
	if s.HasTokens(ctx) {
		t.Fatal("expected tokens cleared")
	}
}

func TestSyncState(t *testing.T) {
	ctx := context.Background()
	s := openTestStorage(t)

	last, err := s.GetLastSync(ctx)
	if err != nil || !last.IsZero() {
		t.Fatalf("expected zero last sync, got %v err=%v", last, err)
	}

	ts := time.Now().UTC().Truncate(time.Second)
	if err := s.SetLastSync(ctx, ts); err != nil {
		t.Fatalf("set last sync: %v", err)
	}
	last, err = s.GetLastSync(ctx)
	if err != nil {
		t.Fatalf("get last sync: %v", err)
	}
	if !last.Equal(ts) {
		t.Fatalf("last sync mismatch: %v vs %v", last, ts)
	}
}

func TestEntryCRUD(t *testing.T) {
	ctx := context.Background()
	s := openTestStorage(t)
	id := uuid.New()
	now := time.Now().UTC()

	entry := LocalEntry{
		Entry: models.Entry{
			ID:        id,
			Type:      models.EntryTypeText,
			Payload:   []byte("payload"),
			Metadata:  []byte("meta"),
			Version:   1,
			CreatedAt: now,
			UpdatedAt: now,
		},
		Dirty: true,
	}
	if err := s.SaveEntry(ctx, entry); err != nil {
		t.Fatalf("save entry: %v", err)
	}

	got, err := s.GetEntry(ctx, id)
	if err != nil {
		t.Fatalf("get entry: %v", err)
	}
	if !got.Dirty || string(got.Payload) != "payload" {
		t.Fatalf("unexpected entry: %+v", got)
	}

	entries, err := s.ListEntries(ctx, models.EntryTypeText, false)
	if err != nil || len(entries) != 1 {
		t.Fatalf("list entries: len=%d err=%v", len(entries), err)
	}

	dirty, err := s.ListDirty(ctx)
	if err != nil || len(dirty) != 1 {
		t.Fatalf("expected dirty entry, got %d err=%v", len(dirty), err)
	}

	entry.Dirty = false
	if err := s.SaveEntry(ctx, entry); err != nil {
		t.Fatalf("save clean: %v", err)
	}
	dirty, err = s.ListDirty(ctx)
	if err != nil || len(dirty) != 0 {
		t.Fatalf("expected no dirty entries, got %d", len(dirty))
	}

	entry.Dirty = true
	if err := s.SaveEntry(ctx, entry); err != nil {
		t.Fatalf("save dirty again: %v", err)
	}
	dirty, err = s.ListDirty(ctx)
	if err != nil || len(dirty) != 1 {
		t.Fatalf("expected dirty entry again, got %d", len(dirty))
	}

	if err := s.MarkClean(ctx, id, 2, "obj/key"); err != nil {
		t.Fatalf("mark clean: %v", err)
	}
	got, err = s.GetEntry(ctx, id)
	if err != nil {
		t.Fatalf("get after mark clean: %v", err)
	}
	if got.Dirty || got.Version != 2 || got.BinaryObjectKey != "obj/key" {
		t.Fatalf("unexpected cleaned entry: %+v", got)
	}

	if err := s.DeleteEntryLocal(ctx, id); err != nil {
		t.Fatalf("delete local: %v", err)
	}
	got, err = s.GetEntry(ctx, id)
	if err != nil || !got.Deleted || !got.Dirty {
		t.Fatalf("expected deleted dirty entry, got %+v err=%v", got, err)
	}

	entries, err = s.ListEntries(ctx, "", false)
	if err != nil || len(entries) != 0 {
		t.Fatalf("deleted entry should be hidden, len=%d", len(entries))
	}

	if err := s.DeleteEntryLocal(ctx, id); err == nil {
		t.Fatal("expected error deleting missing entry")
	}
}

func TestGetEntryNotFound(t *testing.T) {
	s := openTestStorage(t)
	_, err := s.GetEntry(context.Background(), uuid.New())
	if err == nil {
		t.Fatal("expected not found")
	}
}

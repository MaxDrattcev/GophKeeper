package clientapp

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/MaxDrattcev/GophKeeper/internal/client/storage/sqlite"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
)

func TestAddBinary(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	src := filepath.Join(t.TempDir(), "file.bin")
	if err := os.WriteFile(src, []byte("binary"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}

	id, err := app.AddBinary(context.Background(), src, "docs")
	if err != nil {
		t.Fatalf("add binary: %v", err)
	}

	entry, err := app.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if entry.BinaryLocalPath == "" {
		t.Fatal("expected local binary path")
	}
	data, err := os.ReadFile(entry.BinaryLocalPath)
	if err != nil || string(data) != "binary" {
		t.Fatalf("binary content mismatch: %v", err)
	}
}

func TestAddBinaryDirectoryRejected(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	dir := t.TempDir()
	if _, err := app.AddBinary(context.Background(), dir, ""); err == nil {
		t.Fatal("expected error for directory")
	}
}

func TestListByType(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()
	ctx := context.Background()

	_, _ = app.AddText(ctx, "note", "")
	_, _ = app.AddCredentials(ctx, "l", "p", "")

	texts, err := app.List(ctx, models.EntryTypeText)
	if err != nil || len(texts) != 1 {
		t.Fatalf("list text: len=%d err=%v", len(texts), err)
	}
}

func TestHasStoredSession(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()
	ctx := context.Background()

	if app.HasStoredSession(ctx) {
		t.Fatal("expected no session")
	}
	_ = app.storage.SaveTokens(ctx, sqlite.Tokens{AccessToken: "a", RefreshToken: "r"})
	if !app.HasStoredSession(ctx) {
		t.Fatal("expected stored session")
	}
}

func TestDecryptEmptyMetadata(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	id, _ := app.AddText(context.Background(), "x", "")
	entry, _ := app.Get(context.Background(), id)
	meta, err := app.DecryptMetadata(entry)
	if err != nil || meta != "" {
		t.Fatalf("meta=%q err=%v", meta, err)
	}
}

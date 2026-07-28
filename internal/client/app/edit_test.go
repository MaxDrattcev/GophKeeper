package clientapp

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/MaxDrattcev/GophKeeper/internal/client/crypto"
	"github.com/MaxDrattcev/GophKeeper/internal/client/payload"
	"github.com/MaxDrattcev/GophKeeper/internal/client/storage/sqlite"
	"github.com/MaxDrattcev/GophKeeper/internal/config"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/MaxDrattcev/GophKeeper/internal/logger"
	"github.com/google/uuid"
)

func setupTestApp(t *testing.T) (*App, func()) {
	t.Helper()
	dir := t.TempDir()
	cfg := &config.ClientConfig{
		Server: config.ClientServerConfig{Address: "localhost:8082"},
		Storage: config.ClientStorageConfig{
			DBPath:     filepath.Join(dir, "test.db"),
			FilesDir:   filepath.Join(dir, "files"),
			CryptoSalt: "test-salt",
		},
		Logger: config.LoggerConfig{Level: "error", Format: "text"},
	}
	app, err := New(cfg, logger.New("error", "text"))
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	key, err := crypto.DeriveKey("pass123", cfg.Storage.CryptoSalt)
	if err != nil {
		t.Fatalf("derive key: %v", err)
	}
	app.cryptoKey = key
	return app, func() { _ = app.Close() }
}

func saveTextEntry(t *testing.T, app *App, id uuid.UUID, text, metadata string) {
	t.Helper()
	raw, err := payload.EncodeText(payload.Text{Data: text})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	encPayload, err := crypto.EncryptJSON(app.cryptoKey, raw)
	if err != nil {
		t.Fatalf("encrypt payload: %v", err)
	}
	metaBytes, err := payload.EncodeMetadata(metadata)
	if err != nil {
		t.Fatalf("encode metadata: %v", err)
	}
	encMeta, err := crypto.EncryptJSON(app.cryptoKey, metaBytes)
	if err != nil {
		t.Fatalf("encrypt metadata: %v", err)
	}
	now := time.Now().UTC()
	err = app.storage.SaveEntry(context.Background(), sqlite.LocalEntry{
		Entry: models.Entry{
			ID:        id,
			Type:      models.EntryTypeText,
			Payload:   encPayload,
			Metadata:  encMeta,
			Version:   1,
			CreatedAt: now,
			UpdatedAt: now,
		},
		Dirty: false,
	})
	if err != nil {
		t.Fatalf("save entry: %v", err)
	}
}

func TestEditEntryUpdatesText(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	id := uuid.New()
	saveTextEntry(t, app, id, "old text", "label")

	newText := "new text"
	err := app.EditEntry(context.Background(), id, EditInput{TextData: &newText})
	if err != nil {
		t.Fatalf("edit: %v", err)
	}

	entry, err := app.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !entry.Dirty {
		t.Fatal("entry should be dirty")
	}

	raw, err := app.DecryptPayload(entry)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	decoded, err := payload.DecodeText(raw)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if decoded.Data != "new text" {
		t.Fatalf("expected updated text, got %q", decoded.Data)
	}
}

func TestEditEntryNoFields(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	id := uuid.New()
	saveTextEntry(t, app, id, "text", "")

	if err := app.EditEntry(context.Background(), id, EditInput{}); err == nil {
		t.Fatal("expected error for empty edit")
	}
}

func TestEditEntryMetadata(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	id := uuid.New()
	saveTextEntry(t, app, id, "text", "old-meta")

	newMeta := "new-meta"
	if err := app.EditEntry(context.Background(), id, EditInput{Metadata: &newMeta}); err != nil {
		t.Fatalf("edit metadata: %v", err)
	}

	entry, err := app.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	meta, err := app.DecryptMetadata(entry)
	if err != nil || meta != "new-meta" {
		t.Fatalf("metadata = %q, err = %v", meta, err)
	}
}

func TestEditEntryBinaryFile(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	id := uuid.New()
	raw, _ := payload.EncodeBinary(payload.Binary{FileName: "old.bin"})
	enc, _ := crypto.EncryptJSON(app.cryptoKey, raw)
	now := time.Now().UTC()
	_ = app.storage.SaveEntry(context.Background(), sqlite.LocalEntry{
		Entry: models.Entry{
			ID:              id,
			Type:            models.EntryTypeBinary,
			Payload:         enc,
			BinaryObjectKey: "server/key",
			Version:         1,
			CreatedAt:       now,
			UpdatedAt:       now,
		},
	})

	src := filepath.Join(t.TempDir(), "new.bin")
	if err := os.WriteFile(src, []byte("binary-content"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}

	if err := app.EditEntry(context.Background(), id, EditInput{BinaryFile: &src}); err != nil {
		t.Fatalf("edit binary: %v", err)
	}

	entry, err := app.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if entry.BinaryObjectKey != "" {
		t.Fatal("binary object key should be cleared for re-upload")
	}
	data, err := os.ReadFile(entry.BinaryLocalPath)
	if err != nil || string(data) != "binary-content" {
		t.Fatalf("local binary mismatch: %v", err)
	}
}

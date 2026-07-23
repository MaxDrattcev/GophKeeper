package clientapp

import (
	"context"
	"testing"

	"github.com/MaxDrattcev/GophKeeper/internal/client/payload"
	"github.com/MaxDrattcev/GophKeeper/internal/client/storage/sqlite"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

func TestAddAndListText(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	id, err := app.AddText(context.Background(), "hello", "note")
	if err != nil {
		t.Fatalf("add text: %v", err)
	}

	entries, err := app.List(context.Background(), "")
	if err != nil || len(entries) != 1 {
		t.Fatalf("list: len=%d err=%v", len(entries), err)
	}

	entry, err := app.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	raw, err := app.DecryptPayload(entry)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	text, err := payload.DecodeText(raw)
	if err != nil || text.Data != "hello" {
		t.Fatalf("text = %+v err=%v", text, err)
	}
}

func TestAddCredentialsAndCard(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	credID, err := app.AddCredentials(context.Background(), "site", "secret", "meta")
	if err != nil {
		t.Fatalf("add credentials: %v", err)
	}

	cardID, err := app.AddCard(context.Background(), "4111", "IVAN", "12/30", "123", "")
	if err != nil {
		t.Fatalf("add card: %v", err)
	}

	cred, err := app.Get(context.Background(), credID)
	if err != nil || cred.Type != models.EntryTypeCredentials {
		t.Fatalf("credentials entry: %+v err=%v", cred, err)
	}

	card, err := app.Get(context.Background(), cardID)
	if err != nil || card.Type != models.EntryTypeCard {
		t.Fatalf("card entry: %+v err=%v", card, err)
	}
}

func TestDeleteEntry(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	id, err := app.AddText(context.Background(), "x", "")
	if err != nil {
		t.Fatalf("add: %v", err)
	}

	if err := app.Delete(context.Background(), id); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := app.Get(context.Background(), id); err == nil {
		t.Fatal("expected not found after delete")
	}
}

func TestEnsureSessionUnlock(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()
	ctx := context.Background()

	if err := app.storage.SaveTokens(ctx, sqlite.Tokens{
		AccessToken:  "a",
		RefreshToken: "r",
	}); err != nil {
		t.Fatalf("save tokens: %v", err)
	}
	if err := app.storage.SaveLastLogin(ctx, "user1"); err != nil {
		t.Fatalf("save login: %v", err)
	}

	if err := app.EnsureSession(ctx, "", "pass123"); err != nil {
		t.Fatalf("ensure session: %v", err)
	}
	if !app.IsLoggedIn() {
		t.Fatal("expected logged in after ensure session")
	}

	if err := app.Logout(ctx); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if app.IsLoggedIn() {
		t.Fatal("expected logged out")
	}
}

func TestUnlockWithStoredTokens(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()
	ctx := context.Background()

	_ = app.storage.SaveTokens(ctx, sqlite.Tokens{AccessToken: "a", RefreshToken: "r"})
	if err := app.Unlock(ctx, "pass123"); err != nil {
		t.Fatalf("unlock: %v", err)
	}
}

func TestGetDeletedEntryNotFound(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()
	ctx := context.Background()

	id := uuid.New()
	if err := app.storage.SaveEntry(ctx, sqlite.LocalEntry{
		Entry: models.Entry{ID: id, Type: models.EntryTypeText, Payload: []byte("x"), Deleted: true},
	}); err != nil {
		t.Fatalf("save: %v", err)
	}
	if _, err := app.Get(ctx, id); err == nil {
		t.Fatal("expected not found for deleted entry")
	}
}

func TestEditCredentials(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	id, err := app.AddCredentials(context.Background(), "old", "pass", "")
	if err != nil {
		t.Fatalf("add: %v", err)
	}

	newLogin := "new"
	if err := app.EditEntry(context.Background(), id, EditInput{CredLogin: &newLogin}); err != nil {
		t.Fatalf("edit: %v", err)
	}

	entry, err := app.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	raw, _ := app.DecryptPayload(entry)
	cred, _ := payload.DecodeCredentials(raw)
	if cred.Login != "new" || cred.Password != "pass" {
		t.Fatalf("unexpected cred: %+v", cred)
	}
}

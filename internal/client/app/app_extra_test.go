package clientapp

import (
	"context"
	"testing"
)

func TestNewAndClose(t *testing.T) {
	app, cleanup := setupTestApp(t)
	if err := app.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	cleanup()
}

func TestEnsureSessionRequiresPassword(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	if err := app.EnsureSession(context.Background(), "", ""); err != ErrNotLoggedIn {
		t.Fatalf("expected not logged in, got %v", err)
	}
}

func TestEditCardFields(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()

	id, err := app.AddCard(context.Background(), "4111", "IVAN", "12/30", "123", "")
	if err != nil {
		t.Fatalf("add card: %v", err)
	}

	number := "5555"
	holder := "PETR"
	if err := app.EditEntry(context.Background(), id, EditInput{
		CardNumber: &number,
		CardHolder: &holder,
	}); err != nil {
		t.Fatalf("edit card: %v", err)
	}
}

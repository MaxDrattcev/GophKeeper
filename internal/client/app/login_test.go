package clientapp

import (
	"context"
	"errors"
	"testing"

	"github.com/MaxDrattcev/GophKeeper/internal/client/storage/sqlite"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

func TestOperationsRequireLogin(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()
	app.cryptoKey = nil
	ctx := context.Background()

	tests := []struct {
		name string
		run  func() error
	}{
		{"list", func() error { _, err := app.List(ctx, ""); return err }},
		{"get", func() error { _, err := app.Get(ctx, uuid.New()); return err }},
		{"delete", func() error { return app.Delete(ctx, uuid.New()) }},
		{"add text", func() error { _, err := app.AddText(ctx, "x", ""); return err }},
		{"sync", func() error { _, err := app.Sync(ctx); return err }},
		{"decrypt", func() error { _, err := app.DecryptPayload(sqliteEntry()); return err }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(); !errors.Is(err, ErrNotLoggedIn) {
				t.Fatalf("expected ErrNotLoggedIn, got %v", err)
			}
		})
	}
}

func sqliteEntry() sqlite.LocalEntry {
	return sqlite.LocalEntry{Entry: models.Entry{Payload: []byte("x")}}
}

package clientapp

import (
	"testing"

	"github.com/MaxDrattcev/GophKeeper/internal/client/storage/sqlite"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

func TestConflictReason(t *testing.T) {
	id := uuid.New()
	tests := []struct {
		name   string
		local  sqlite.LocalEntry
		server models.Entry
		want   string
	}{
		{
			name:   "local delete vs active server",
			local:  sqlite.LocalEntry{Entry: models.Entry{ID: id, Deleted: true}},
			server: models.Entry{ID: id, Deleted: false},
			want:   "local delete conflicts with active server entry",
		},
		{
			name:   "local edit vs deleted server",
			local:  sqlite.LocalEntry{Entry: models.Entry{ID: id, Deleted: false}},
			server: models.Entry{ID: id, Deleted: true},
			want:   "local changes conflict with deleted server entry",
		},
		{
			name:   "unsynced duplicate",
			local:  sqlite.LocalEntry{Entry: models.Entry{ID: id, Version: 0}},
			server: models.Entry{ID: id, Version: 2, Deleted: false},
			want:   "local unsynced copy differs from server entry",
		},
		{
			name:   "concurrent edits",
			local:  sqlite.LocalEntry{Entry: models.Entry{ID: id, Version: 2}},
			server: models.Entry{ID: id, Version: 3, Deleted: false},
			want:   "concurrent edits detected",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := conflictReason(tc.local, tc.server); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRequireLogin(t *testing.T) {
	app, cleanup := setupTestApp(t)
	defer cleanup()
	app.cryptoKey = nil
	if err := app.requireLogin(); err != ErrNotLoggedIn {
		t.Fatalf("expected not logged in, got %v", err)
	}
}

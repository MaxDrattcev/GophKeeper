package clientapp

import (
	"strings"
	"testing"

	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

func TestSyncReportString(t *testing.T) {
	report := SyncReport{
		Applied:    2,
		Reconciled: 1,
		Remote:     3,
		Conflicts: []ConflictDetail{{
			EntryID:       uuid.New(),
			Type:          models.EntryTypeText,
			LocalVersion:  0,
			ServerVersion: 2,
			Reason:        "concurrent edits detected",
		}},
	}

	text := report.String()
	if !strings.Contains(text, "applied=2") || !strings.Contains(text, "conflicts=1") {
		t.Fatalf("unexpected report: %s", text)
	}
	if !report.HasConflicts() {
		t.Fatal("expected conflicts")
	}
}

func TestSyncReportNoConflicts(t *testing.T) {
	report := SyncReport{Applied: 1}
	if report.HasConflicts() {
		t.Fatal("expected no conflicts")
	}
}

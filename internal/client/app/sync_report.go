package clientapp

import (
	"fmt"

	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

// SyncReport summarizes a client sync round for CLI output.
type SyncReport struct {
	Applied    int
	Reconciled int
	Remote     int
	Conflicts  []ConflictDetail
}

// ConflictDetail describes an unresolved sync conflict.
type ConflictDetail struct {
	EntryID       uuid.UUID
	Type          models.EntryType
	LocalVersion  int64
	ServerVersion int64
	Reason        string
}

func (r SyncReport) HasConflicts() bool {
	return len(r.Conflicts) > 0
}

func (r SyncReport) String() string {
	result := fmt.Sprintf(
		"sync completed: applied=%d reconciled=%d remote=%d conflicts=%d",
		r.Applied,
		r.Reconciled,
		r.Remote,
		len(r.Conflicts),
	)
	for _, conflict := range r.Conflicts {
		result += fmt.Sprintf(
			"\n  conflict %s (%s): local v%d vs server v%d — %s",
			conflict.EntryID,
			conflict.Type,
			conflict.LocalVersion,
			conflict.ServerVersion,
			conflict.Reason,
		)
	}
	if r.HasConflicts() {
		result += "\n  server version kept; inspect with 'gophkeeper get <id>' and edit if needed"
	}
	return result
}

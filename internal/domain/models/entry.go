package models

import (
	"time"

	"github.com/google/uuid"
)

// EntryType describes the kind of stored private data.
type EntryType string

const (
	EntryTypeCredentials EntryType = "credentials"
	EntryTypeText        EntryType = "text"
	EntryTypeBinary      EntryType = "binary"
	EntryTypeCard        EntryType = "card"
)

// Entry represents a user's private data record.
type Entry struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	Type            EntryType
	Payload         []byte
	Metadata        []byte
	BinaryObjectKey string
	Version         int64
	Deleted         bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// CreateEntryInput holds data required to create a new entry.
type CreateEntryInput struct {
	Type     EntryType
	Payload  []byte
	Metadata []byte
}

// UpdateEntryInput holds data required to update an existing entry.
type UpdateEntryInput struct {
	ID              uuid.UUID
	Payload         []byte
	Metadata        []byte
	ExpectedVersion int64
}

// SyncChange describes a local change that a client pushes during sync.
// Version is the server revision the client based its edit on (expected_version).
type SyncChange struct {
	ID              uuid.UUID
	Type            EntryType
	Payload         []byte
	Metadata        []byte
	BinaryObjectKey string
	Version         int64
	Deleted         bool
}

// SyncResult contains the outcome of a bidirectional sync round.
type SyncResult struct {
	RemoteChanges []Entry
	Conflicts     []Entry
	Applied       []Entry
	Reconciled    []Entry
	ServerTime    time.Time
}

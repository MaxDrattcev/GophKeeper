//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"github.com/google/uuid"
)

func TestKeeperCreateGetAndSync(t *testing.T) {
	ctx := context.Background()
	login := uniqueLogin("keeper_user")
	password := "pass123"
	access, _ := registerAndLogin(t, login, password)
	authCtx := authContext(ctx, access)

	payload := []byte(`{"data":"integration note"}`)
	meta := []byte("work")

	createResp, err := env.KeeperClient.CreateEntry(authCtx, gophkeeper.CreateEntryRequest_builder{
		Type:     gophkeeper.EntryType_ENTRY_TYPE_TEXT,
		Payload:  payload,
		Metadata: meta,
	}.Build())
	if err != nil {
		t.Fatalf("create entry: %v", err)
	}
	entry := createResp.GetEntry()
	if entry.GetId() == "" || entry.GetVersion() != 1 {
		t.Fatalf("unexpected created entry: %+v", entry)
	}

	getResp, err := env.KeeperClient.GetEntry(authCtx, gophkeeper.GetEntryRequest_builder{
		Id: entry.GetId(),
	}.Build())
	if err != nil {
		t.Fatalf("get entry: %v", err)
	}
	if string(getResp.GetEntry().GetPayload()) != string(payload) {
		t.Fatalf("payload mismatch: got %q", getResp.GetEntry().GetPayload())
	}

	// Simulate client push of a new local entry via Sync.
	localID := uuid.New().String()
	localPayload := []byte(`{"data":"synced from client"}`)
	syncResp, err := env.KeeperClient.Sync(authCtx, gophkeeper.SyncRequest_builder{
		LocalChanges: []*gophkeeper.Entry{
			gophkeeper.Entry_builder{
				Id:      localID,
				Type:    gophkeeper.EntryType_ENTRY_TYPE_TEXT,
				Payload: localPayload,
				Version: 0,
			}.Build(),
		},
	}.Build())
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if len(syncResp.GetApplied()) != 1 {
		t.Fatalf("expected 1 applied change, got applied=%d reconciled=%d conflicts=%d",
			len(syncResp.GetApplied()), len(syncResp.GetReconciled()), len(syncResp.GetConflicts()))
	}

	syncedGet, err := env.KeeperClient.GetEntry(authCtx, gophkeeper.GetEntryRequest_builder{Id: localID}.Build())
	if err != nil {
		t.Fatalf("get synced entry: %v", err)
	}
	if string(syncedGet.GetEntry().GetPayload()) != string(localPayload) {
		t.Fatalf("synced payload mismatch")
	}
	if syncedGet.GetEntry().GetVersion() != 1 {
		t.Fatalf("expected version 1 after sync apply, got %d", syncedGet.GetEntry().GetVersion())
	}
}

func TestKeeperUpdateEntry(t *testing.T) {
	ctx := context.Background()
	login := uniqueLogin("update_user")
	access, _ := registerAndLogin(t, login, "pass123")
	authCtx := authContext(ctx, access)

	createResp, err := env.KeeperClient.CreateEntry(authCtx, gophkeeper.CreateEntryRequest_builder{
		Type:    gophkeeper.EntryType_ENTRY_TYPE_TEXT,
		Payload: []byte("v1"),
	}.Build())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	entry := createResp.GetEntry()

	updatedPayload := []byte("v2")
	updateResp, err := env.KeeperClient.UpdateEntry(authCtx, gophkeeper.UpdateEntryRequest_builder{
		Id:              entry.GetId(),
		Payload:         updatedPayload,
		ExpectedVersion: entry.GetVersion(),
	}.Build())
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updateResp.GetEntry().GetVersion() != 2 {
		t.Fatalf("expected version 2, got %d", updateResp.GetEntry().GetVersion())
	}

	getResp, err := env.KeeperClient.GetEntry(authCtx, gophkeeper.GetEntryRequest_builder{Id: entry.GetId()}.Build())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if string(getResp.GetEntry().GetPayload()) != string(updatedPayload) {
		t.Fatalf("updated payload mismatch")
	}
}

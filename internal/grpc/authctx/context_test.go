package authctx

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestUserContext(t *testing.T) {
	id := uuid.New()
	user := User{ID: id, Login: "alice"}

	ctx := WithUser(context.Background(), user)
	got, ok := UserFromContext(ctx)
	if !ok || got.ID != id || got.Login != "alice" {
		t.Fatalf("unexpected user: %+v ok=%v", got, ok)
	}

	userID, err := UserID(ctx)
	if err != nil || userID != id {
		t.Fatalf("user id = %v err=%v", userID, err)
	}

	_, err = UserID(context.Background())
	if err == nil {
		t.Fatal("expected error without user in context")
	}
}

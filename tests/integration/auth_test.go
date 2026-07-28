//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestAuthRegisterLoginRefresh(t *testing.T) {
	ctx := context.Background()
	login := uniqueLogin("auth_user")
	password := "secret123"

	_, err := env.AuthClient.Register(ctx, gophkeeper.RegisterRequest_builder{
		Login:    login,
		Password: password,
	}.Build())
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	_, err = env.AuthClient.Register(ctx, gophkeeper.RegisterRequest_builder{
		Login:    login,
		Password: password,
	}.Build())
	if status.Code(err) != codes.AlreadyExists {
		t.Fatalf("duplicate register: code=%v err=%v", status.Code(err), err)
	}

	loginResp, err := env.AuthClient.Login(ctx, gophkeeper.LoginRequest_builder{
		Login:    login,
		Password: password,
	}.Build())
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	refreshResp, err := env.AuthClient.Refresh(ctx, gophkeeper.RefreshRequest_builder{
		RefreshToken: loginResp.GetRefreshToken(),
	}.Build())
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if refreshResp.GetAccessToken() == "" || refreshResp.GetRefreshToken() == "" {
		t.Fatal("expected refreshed tokens")
	}
	if refreshResp.GetRefreshToken() == loginResp.GetRefreshToken() {
		t.Fatal("refresh token should rotate")
	}
}

func TestAuthInvalidCredentials(t *testing.T) {
	ctx := context.Background()
	login := uniqueLogin("bad_pass")
	password := "correct"

	_, err := env.AuthClient.Register(ctx, gophkeeper.RegisterRequest_builder{
		Login:    login,
		Password: password,
	}.Build())
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	_, err = env.AuthClient.Login(ctx, gophkeeper.LoginRequest_builder{
		Login:    login,
		Password: "wrong",
	}.Build())
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected unauthenticated, got %v", status.Code(err))
	}
	wrongPasswordMsg := status.Convert(err).Message()

	_, err = env.AuthClient.Login(ctx, gophkeeper.LoginRequest_builder{
		Login:    uniqueLogin("unknown_user"),
		Password: "any",
	}.Build())
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected unauthenticated for unknown user, got %v", status.Code(err))
	}
	if status.Convert(err).Message() != wrongPasswordMsg {
		t.Fatalf("login errors should use the same message: wrong=%q unknown=%q", wrongPasswordMsg, status.Convert(err).Message())
	}
}

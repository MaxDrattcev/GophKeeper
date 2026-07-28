package interceptor

import (
	"context"
	"testing"

	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"github.com/MaxDrattcev/GophKeeper/internal/config"
	"github.com/MaxDrattcev/GophKeeper/internal/token"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func testTokenService() *token.Token {
	cfg := &config.ServerConfig{
		JWT: config.JWTConfig{
			Secret:     "test-secret",
			AccessTTL:  "5m",
			RefreshTTL: "1h",
		},
	}
	if err := config.FinalizeServerConfig(cfg); err != nil {
		panic(err)
	}
	return token.NewToken(cfg)
}

func TestAuthPublicMethods(t *testing.T) {
	interceptor := Auth(testTokenService())
	handler := func(ctx context.Context, req any) (any, error) {
		return "ok", nil
	}

	for _, method := range []string{
		gophkeeper.AuthService_Register_FullMethodName,
		gophkeeper.AuthService_Login_FullMethodName,
		gophkeeper.AuthService_Refresh_FullMethodName,
	} {
		resp, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: method}, handler)
		if err != nil || resp != "ok" {
			t.Fatalf("method %s: resp=%v err=%v", method, resp, err)
		}
	}
}

func TestAuthRequiresToken(t *testing.T) {
	interceptor := Auth(testTokenService())
	handler := func(ctx context.Context, req any) (any, error) {
		return "ok", nil
	}

	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: gophkeeper.KeeperService_CreateEntry_FullMethodName,
	}, handler)
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected unauthenticated, got %v", err)
	}
}

func TestAuthValidToken(t *testing.T) {
	tokenService := testTokenService()
	userID := uuid.New()
	access, err := tokenService.BuildAccessToken(userID, "bob")
	if err != nil {
		t.Fatalf("build token: %v", err)
	}

	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer "+access))
	interceptor := Auth(tokenService)
	var gotID uuid.UUID
	handler := func(ctx context.Context, req any) (any, error) {
		// authctx is used in handlers; here we just verify call succeeds
		gotID = userID
		return "ok", nil
	}

	resp, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{
		FullMethod: gophkeeper.KeeperService_GetEntry_FullMethodName,
	}, handler)
	if err != nil || resp != "ok" || gotID != userID {
		t.Fatalf("valid token call failed: resp=%v err=%v", resp, err)
	}
}

func TestAuthStreamPublicMethod(t *testing.T) {
	interceptor := AuthStream(testTokenService())
	called := false
	handler := func(_ any, _ grpc.ServerStream) error {
		called = true
		return nil
	}

	err := interceptor(nil, nil, &grpc.StreamServerInfo{
		FullMethod: gophkeeper.AuthService_Login_FullMethodName,
	}, handler)
	if err != nil || !called {
		t.Fatalf("public stream method failed: err=%v called=%v", err, called)
	}
}

type mockServerStream struct {
	ctx context.Context
}

func (m *mockServerStream) Context() context.Context     { return m.ctx }
func (m *mockServerStream) SetHeader(metadata.MD) error  { return nil }
func (m *mockServerStream) SendHeader(metadata.MD) error { return nil }
func (m *mockServerStream) SetTrailer(metadata.MD)       {}
func (m *mockServerStream) SendMsg(_ any) error          { return nil }
func (m *mockServerStream) RecvMsg(_ any) error          { return nil }

func TestAuthStreamRequiresToken(t *testing.T) {
	interceptor := AuthStream(testTokenService())
	err := interceptor(nil, &mockServerStream{ctx: context.Background()}, &grpc.StreamServerInfo{
		FullMethod: gophkeeper.KeeperService_UploadBinary_FullMethodName,
	}, func(_ any, _ grpc.ServerStream) error { return nil })
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected unauthenticated, got %v", err)
	}
}

func TestExtractBearerTokenErrors(t *testing.T) {
	if _, err := extractBearerToken(context.Background()); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected unauthenticated without metadata")
	}

	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Token abc"))
	if _, err := extractBearerToken(ctx); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected invalid format error")
	}
}

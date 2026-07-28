package interceptor

import (
	"context"
	"strings"

	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"github.com/MaxDrattcev/GophKeeper/internal/grpc/authctx"
	"github.com/MaxDrattcev/GophKeeper/internal/token"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var publicMethods = map[string]struct{}{
	gophkeeper.AuthService_Register_FullMethodName: {},
	gophkeeper.AuthService_Login_FullMethodName:    {},
	gophkeeper.AuthService_Refresh_FullMethodName:  {},
}

// Auth validates JWT access tokens for unary RPC calls.
func Auth(tokenService *token.Token) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if _, ok := publicMethods[info.FullMethod]; ok {
			return handler(ctx, req)
		}

		ctx, err := authenticate(ctx, tokenService)
		if err != nil {
			return nil, err
		}
		return handler(ctx, req)
	}
}

// AuthStream validates JWT access tokens for streaming RPC calls.
func AuthStream(tokenService *token.Token) grpc.StreamServerInterceptor {
	return func(
		srv any,
		stream grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		if _, ok := publicMethods[info.FullMethod]; ok {
			return handler(srv, stream)
		}

		ctx, err := authenticate(stream.Context(), tokenService)
		if err != nil {
			return err
		}
		return handler(srv, &authenticatedStream{
			ServerStream: stream,
			ctx:          ctx,
		})
	}
}

type authenticatedStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s *authenticatedStream) Context() context.Context {
	return s.ctx
}

func authenticate(ctx context.Context, tokenService *token.Token) (context.Context, error) {
	accessToken, err := extractBearerToken(ctx)
	if err != nil {
		return nil, err
	}
	claims, err := tokenService.ParseAccessToken(accessToken)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid access token")
	}
	return authctx.WithUser(ctx, authctx.User{
		ID:    claims.UserID,
		Login: claims.Login,
	}), nil
}

func extractBearerToken(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", status.Error(codes.Unauthenticated, "metadata not found")
	}
	values := md.Get("authorization")
	if len(values) == 0 {
		return "", status.Error(codes.Unauthenticated, "authorization header required")
	}
	authHeader := strings.TrimSpace(values[0])
	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		return "", status.Error(codes.Unauthenticated, "invalid authorization format")
	}
	tokenValue := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
	if tokenValue == "" {
		return "", status.Error(codes.Unauthenticated, "access token is empty")
	}
	return tokenValue, nil
}

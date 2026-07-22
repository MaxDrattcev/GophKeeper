package interceptor

import (
	"context"
	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"github.com/MaxDrattcev/GophKeeper/internal/grpc/authctx"
	"github.com/MaxDrattcev/GophKeeper/internal/token"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"strings"
)

var publicMethods = map[string]struct{}{
	gophkeeper.AuthService_Register_FullMethodName: {},
	gophkeeper.AuthService_Login_FullMethodName:    {},
	gophkeeper.AuthService_Refresh_FullMethodName:  {},
}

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
		if _, ok := publicMethods[info.FullMethod]; ok {
			return handler(ctx, req)
		}
		accessToken, err := extractBearerToken(ctx)
		if err != nil {
			return nil, err
		}
		claims, err := tokenService.ParseAccessToken(accessToken)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid access token")
		}
		ctx = authctx.WithUser(ctx, authctx.User{
			ID:    claims.UserID,
			Login: claims.Login,
		})
		return handler(ctx, req)
	}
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
	token := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
	if token == "" {
		return "", status.Error(codes.Unauthenticated, "access token is empty")
	}
	return token, nil
}

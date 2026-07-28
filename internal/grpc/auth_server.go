package grpc

import (
	"context"
	"errors"

	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"strings"
)

type AuthServer struct {
	gophkeeper.UnimplementedAuthServiceServer
	userService domain.UserService
}

func NewAuthServer(userService domain.UserService) *AuthServer {
	return &AuthServer{
		userService: userService,
	}
}

func (a *AuthServer) Register(ctx context.Context, req *gophkeeper.RegisterRequest) (*gophkeeper.RegisterResponse, error) {
	if err := validateAuth(req.GetLogin(), req.GetPassword()); err != nil {
		return nil, err
	}

	err := a.userService.Register(ctx, models.AuthInput{
		Login:    req.GetLogin(),
		Password: req.GetPassword(),
	})
	if err != nil {
		return nil, mapError(err)
	}

	return gophkeeper.RegisterResponse_builder{}.Build(), nil
}

func (a *AuthServer) Login(ctx context.Context, req *gophkeeper.LoginRequest) (*gophkeeper.LoginResponse, error) {
	if err := validateAuth(req.GetLogin(), req.GetPassword()); err != nil {
		return nil, err
	}
	tokens, err := a.userService.Login(ctx, models.AuthInput{
		Login:    req.GetLogin(),
		Password: req.GetPassword(),
	})
	if err != nil {
		return nil, mapLoginError(err)
	}
	return gophkeeper.LoginResponse_builder{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}.Build(), nil
}

func (a *AuthServer) Refresh(ctx context.Context, req *gophkeeper.RefreshRequest) (*gophkeeper.RefreshResponse, error) {
	raw := strings.TrimSpace(req.GetRefreshToken())
	if raw == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh_token is required")
	}
	tokens, err := a.userService.RefreshTokens(ctx, raw)
	if err != nil {
		return nil, mapError(err)
	}
	return gophkeeper.RefreshResponse_builder{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}.Build(), nil
}

func validateAuth(login, password string) error {
	if strings.TrimSpace(login) == "" {
		return status.Error(codes.InvalidArgument, "login is required")
	}
	if strings.TrimSpace(password) == "" {
		return status.Error(codes.InvalidArgument, "password is required")
	}
	return nil
}

const invalidLoginOrPasswordMsg = "invalid login or password"

func mapLoginError(err error) error {
	if errors.Is(err, domain.ErrInvalidCredentials) || errors.Is(err, domain.ErrUserNotFound) {
		return status.Error(codes.Unauthenticated, invalidLoginOrPasswordMsg)
	}
	return mapError(err)
}

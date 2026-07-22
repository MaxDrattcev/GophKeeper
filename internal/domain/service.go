package domain

import (
	"context"
	"github.com/MaxDrattcev/GophKeeper/internal/grpc/dto"
)

type UserService interface {
	Register(ctx context.Context, auth dto.AuthInput) error

	Login(ctx context.Context, auth dto.AuthInput) (dto.JWT, error)

	RefreshTokens(ctx context.Context, rawRefresh string) (dto.JWT, error)
}

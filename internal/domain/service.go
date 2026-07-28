package domain

import (
	"context"

	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
)

type UserService interface {
	Register(ctx context.Context, auth models.AuthInput) error

	Login(ctx context.Context, auth models.AuthInput) (models.TokenPair, error)

	RefreshTokens(ctx context.Context, rawRefresh string) (models.TokenPair, error)
}

package domain

import (
	"context"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

type UserRepository interface {
	Create(ctx context.Context, user models.User) error

	GetByID(ctx context.Context, id uuid.UUID) (models.User, error)

	GetByLogin(ctx context.Context, login string) (models.User, error)
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, refresh models.RefreshToken) error

	GetByTokenHash(ctx context.Context, tokenHash string) (models.RefreshToken, error)

	Replace(ctx context.Context, oldTokenID uuid.UUID, userID uuid.UUID, newToken models.RefreshToken) error
}

package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/MaxDrattcev/GophKeeper/internal/config"
	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/MaxDrattcev/GophKeeper/internal/token"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"log/slog"
	"time"
)

type UserService struct {
	cfg         *config.ServerConfig
	log         *slog.Logger
	userRepo    domain.UserRepository
	refreshRepo domain.RefreshTokenRepository
	token       token.Token
}

func NewUserService(cfg *config.ServerConfig, log *slog.Logger, userRepo domain.UserRepository,
	refreshRepo domain.RefreshTokenRepository, token token.Token) domain.UserService {
	return &UserService{
		cfg:         cfg,
		log:         log,
		userRepo:    userRepo,
		refreshRepo: refreshRepo,
		token:       token,
	}
}

func (u *UserService) Register(ctx context.Context, auth models.AuthInput) error {
	hash, err := u.hashPassword(auth.Password)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	user := models.User{
		ID:           uuid.New(),
		Login:        auth.Login,
		PasswordHash: hash,
	}
	err = u.userRepo.Create(ctx, user)
	if err != nil {
		return err
	}
	return nil
}

func (u *UserService) hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (u *UserService) Login(ctx context.Context, auth models.AuthInput) (models.TokenPair, error) {
	user, err := u.userRepo.GetByLogin(ctx, auth.Login)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return models.TokenPair{}, domain.ErrInvalidCredentials
		}
		return models.TokenPair{}, err
	}
	err = u.checkPassword(user.PasswordHash, auth.Password)
	if err != nil {
		return models.TokenPair{}, domain.ErrInvalidCredentials
	}
	access, err := u.token.BuildAccessToken(user.ID, user.Login)
	if err != nil {
		return models.TokenPair{}, err
	}
	pair, err := u.token.IssueRefreshToken(user.ID)
	if err != nil {
		return models.TokenPair{}, err
	}

	err = u.refreshRepo.Create(ctx, pair.Token)
	if err != nil {
		return models.TokenPair{}, err
	}

	return models.TokenPair{
		AccessToken:  access,
		RefreshToken: pair.Raw,
	}, nil

}

func (u *UserService) checkPassword(hashPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(password))
}

func (u *UserService) RefreshTokens(ctx context.Context, rawRefresh string) (models.TokenPair, error) {
	hashRefresh := u.token.HashRefreshToken(rawRefresh)

	stored, err := u.refreshRepo.GetByTokenHash(ctx, hashRefresh)
	if err != nil {
		return models.TokenPair{}, err
	}

	if time.Now().UTC().After(stored.ExpiresAt) {
		return models.TokenPair{}, domain.ErrRefreshTokenExpired
	}

	user, err := u.userRepo.GetByID(ctx, stored.UserID)
	if err != nil {
		return models.TokenPair{}, err
	}

	access, err := u.token.BuildAccessToken(user.ID, user.Login)
	if err != nil {
		return models.TokenPair{}, err
	}

	pair, err := u.token.IssueRefreshToken(user.ID)
	if err != nil {
		return models.TokenPair{}, err
	}

	if err = u.refreshRepo.Replace(ctx, stored.ID, user.ID, pair.Token); err != nil {
		return models.TokenPair{}, err
	}

	return models.TokenPair{
		AccessToken:  access,
		RefreshToken: pair.Raw,
	}, nil
}

package service

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/MaxDrattcev/GophKeeper/internal/config"
	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/MaxDrattcev/GophKeeper/internal/token"
	"github.com/google/uuid"
)

type mockUserRepo struct {
	users map[string]models.User
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[string]models.User)}
}

func (m *mockUserRepo) Create(_ context.Context, user models.User) error {
	if _, exists := m.users[user.Login]; exists {
		return domain.ErrUserExists
	}
	m.users[user.Login] = user
	return nil
}

func (m *mockUserRepo) GetByID(_ context.Context, id uuid.UUID) (models.User, error) {
	for _, user := range m.users {
		if user.ID == id {
			return user, nil
		}
	}
	return models.User{}, domain.ErrUserNotFound
}

func (m *mockUserRepo) GetByLogin(_ context.Context, login string) (models.User, error) {
	user, ok := m.users[login]
	if !ok {
		return models.User{}, domain.ErrUserNotFound
	}
	return user, nil
}

type mockRefreshRepo struct {
	tokens map[string]models.RefreshToken
}

func newMockRefreshRepo() *mockRefreshRepo {
	return &mockRefreshRepo{tokens: make(map[string]models.RefreshToken)}
}

func (m *mockRefreshRepo) Create(_ context.Context, refresh models.RefreshToken) error {
	m.tokens[refresh.TokenHash] = refresh
	return nil
}

func (m *mockRefreshRepo) GetByTokenHash(_ context.Context, tokenHash string) (models.RefreshToken, error) {
	token, ok := m.tokens[tokenHash]
	if !ok {
		return models.RefreshToken{}, domain.ErrTokenHashNotFound
	}
	return token, nil
}

func (m *mockRefreshRepo) Replace(_ context.Context, oldTokenID, userID uuid.UUID, newToken models.RefreshToken) error {
	for hash, stored := range m.tokens {
		if stored.ID == oldTokenID {
			delete(m.tokens, hash)
			break
		}
	}
	newToken.UserID = userID
	m.tokens[newToken.TokenHash] = newToken
	return nil
}

func testServerConfig() *config.ServerConfig {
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
	return cfg
}

func TestUserServiceRegisterAndLogin(t *testing.T) {
	cfg := testServerConfig()
	userRepo := newMockUserRepo()
	refreshRepo := newMockRefreshRepo()
	svc := NewUserService(cfg, slog.Default(), userRepo, refreshRepo, *token.NewToken(cfg))

	if err := svc.Register(context.Background(), models.AuthInput{
		Login:    "alice",
		Password: "secret123",
	}); err != nil {
		t.Fatalf("register: %v", err)
	}

	jwt, err := svc.Login(context.Background(), models.AuthInput{
		Login:    "alice",
		Password: "secret123",
	})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if jwt.AccessToken == "" || jwt.RefreshToken == "" {
		t.Fatal("expected tokens")
	}
}

func TestUserServiceLoginWrongPassword(t *testing.T) {
	cfg := testServerConfig()
	userRepo := newMockUserRepo()
	refreshRepo := newMockRefreshRepo()
	svc := NewUserService(cfg, slog.Default(), userRepo, refreshRepo, *token.NewToken(cfg))

	_ = svc.Register(context.Background(), models.AuthInput{Login: "bob", Password: "pass"})

	_, err := svc.Login(context.Background(), models.AuthInput{Login: "bob", Password: "wrong"})
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials, got %v", err)
	}
}

func TestUserServiceLoginUserNotFound(t *testing.T) {
	cfg := testServerConfig()
	svc := NewUserService(cfg, slog.Default(), newMockUserRepo(), newMockRefreshRepo(), *token.NewToken(cfg))

	_, err := svc.Login(context.Background(), models.AuthInput{Login: "unknown", Password: "pass"})
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials, got %v", err)
	}
}

func TestUserServiceRefreshTokens(t *testing.T) {
	cfg := testServerConfig()
	userRepo := newMockUserRepo()
	refreshRepo := newMockRefreshRepo()
	tok := token.NewToken(cfg)
	svc := NewUserService(cfg, slog.Default(), userRepo, refreshRepo, *tok)

	_ = svc.Register(context.Background(), models.AuthInput{Login: "carol", Password: "pass"})
	first, err := svc.Login(context.Background(), models.AuthInput{Login: "carol", Password: "pass"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	second, err := svc.RefreshTokens(context.Background(), first.RefreshToken)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if second.AccessToken == "" || second.RefreshToken == "" {
		t.Fatal("expected refreshed tokens")
	}
	if second.RefreshToken == first.RefreshToken {
		t.Fatal("refresh token should rotate")
	}
}

func TestUserServiceRefreshExpired(t *testing.T) {
	cfg := testServerConfig()
	userRepo := newMockUserRepo()
	refreshRepo := newMockRefreshRepo()
	tok := token.NewToken(cfg)
	svc := NewUserService(cfg, slog.Default(), userRepo, refreshRepo, *tok)

	user := models.User{ID: uuid.New(), Login: "dave", PasswordHash: "x"}
	userRepo.users["dave"] = user

	raw := "expired-token"
	refreshRepo.tokens[tok.HashRefreshToken(raw)] = models.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: tok.HashRefreshToken(raw),
		ExpiresAt: time.Now().UTC().Add(-time.Hour),
	}

	_, err := svc.RefreshTokens(context.Background(), raw)
	if !errors.Is(err, domain.ErrRefreshTokenExpired) {
		t.Fatalf("expected expired error, got %v", err)
	}
}

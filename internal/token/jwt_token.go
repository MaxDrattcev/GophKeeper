// Package token issues and validates JWT access tokens and refresh tokens.
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/MaxDrattcev/GophKeeper/internal/config"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"time"
)

type Token struct {
	cfg *config.ServerConfig
}

func NewToken(cfg *config.ServerConfig) *Token {
	return &Token{
		cfg: cfg,
	}
}

type Claims struct {
	jwt.RegisteredClaims
	UserID uuid.UUID
	Login  string
}

type RefreshTokenPair struct {
	Raw   string
	Token models.RefreshToken
}

func (t *Token) BuildAccessToken(userID uuid.UUID, login string) (string, error) {
	now := time.Now().UTC()

	claims := &Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(t.cfg.GetAccessTTL())),
		},
		UserID: userID,
		Login:  login,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(t.cfg.JWT.Secret))
	if err != nil {
		return "", fmt.Errorf("create access token: %w", err)
	}
	return tokenString, nil
}

func (t *Token) ParseAccessToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	parsed, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(t.cfg.JWT.Secret), nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse access token: %w", err)
	}
	if !parsed.Valid {
		return nil, fmt.Errorf("invalid access token")
	}
	return claims, nil
}

func (t *Token) IssueRefreshToken(userID uuid.UUID) (RefreshTokenPair, error) {
	raw, err := generateRefreshToken()
	if err != nil {
		return RefreshTokenPair{}, fmt.Errorf("generate refresh token: %w", err)
	}
	now := time.Now().UTC()
	return RefreshTokenPair{
		Raw: raw,
		Token: models.RefreshToken{
			ID:        uuid.New(),
			UserID:    userID,
			TokenHash: t.HashRefreshToken(raw),
			ExpiresAt: now.Add(t.cfg.GetRefreshTTL()),
			CreatedAt: now,
		},
	}, nil
}
func generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
func (t *Token) HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
func (t *Token) ValidateRefreshToken(raw string, stored models.RefreshToken) error {
	if t.HashRefreshToken(raw) != stored.TokenHash {
		return fmt.Errorf("invalid refresh token")
	}
	if time.Now().UTC().After(stored.ExpiresAt) {
		return fmt.Errorf("refresh token expired")
	}
	return nil
}

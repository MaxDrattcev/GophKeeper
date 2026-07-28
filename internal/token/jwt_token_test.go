package token

import (
	"testing"
	"time"

	"github.com/MaxDrattcev/GophKeeper/internal/config"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/google/uuid"
)

func testToken() *Token {
	cfg := &config.ServerConfig{
		JWT: config.JWTConfig{
			Secret:     "unit-test-secret",
			AccessTTL:  "10m",
			RefreshTTL: "24h",
		},
	}
	if err := config.FinalizeServerConfig(cfg); err != nil {
		panic(err)
	}
	return NewToken(cfg)
}

func TestBuildAndParseAccessToken(t *testing.T) {
	tok := testToken()
	userID := uuid.New()

	access, err := tok.BuildAccessToken(userID, "testuser")
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	claims, err := tok.ParseAccessToken(access)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.UserID != userID || claims.Login != "testuser" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestParseAccessTokenInvalid(t *testing.T) {
	tok := testToken()
	if _, err := tok.ParseAccessToken("not-a-jwt"); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestIssueRefreshToken(t *testing.T) {
	tok := testToken()
	userID := uuid.New()

	pair, err := tok.IssueRefreshToken(userID)
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if pair.Raw == "" || pair.Token.UserID != userID {
		t.Fatalf("unexpected pair: %+v", pair)
	}
	if tok.HashRefreshToken(pair.Raw) != pair.Token.TokenHash {
		t.Fatal("hash mismatch")
	}
}

func TestValidateRefreshToken(t *testing.T) {
	tok := testToken()
	raw := "refresh-raw"
	stored := models.RefreshToken{
		TokenHash: tok.HashRefreshToken(raw),
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	if err := tok.ValidateRefreshToken(raw, stored); err != nil {
		t.Fatalf("validate: %v", err)
	}

	stored.TokenHash = "wrong"
	if err := tok.ValidateRefreshToken(raw, stored); err == nil {
		t.Fatal("expected invalid token error")
	}
}

func TestHashRefreshTokenStable(t *testing.T) {
	tok := testToken()
	raw := "same-value"
	if tok.HashRefreshToken(raw) != tok.HashRefreshToken(raw) {
		t.Fatal("hash should be stable")
	}
}

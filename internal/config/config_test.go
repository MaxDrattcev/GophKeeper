package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadClientConfigDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "client.yaml")
	content := `
server:
  address: "localhost:9090"
storage:
  crypto_salt: "custom-salt"
logger:
  level: "debug"
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := LoadClientConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Server.Address != "localhost:9090" {
		t.Fatalf("address = %q", cfg.Server.Address)
	}
	if cfg.Storage.CryptoSalt != "custom-salt" {
		t.Fatalf("salt = %q", cfg.Storage.CryptoSalt)
	}
	if cfg.Storage.DBPath == "" || cfg.Storage.FilesDir == "" {
		t.Fatal("expected default storage paths")
	}
}

func TestLoadServerConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "server.yaml")
	content := `
grpc_address: "localhost:8082"
database:
  host: "db"
  port: "5432"
  user: "u"
  password: "p"
  db_name: "gk"
jwt:
  secret: "secret"
  access_ttl: 5m
  refresh_ttl: 1h
minio:
  endpoint: "localhost:9000"
  bucket: "test"
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := LoadServerConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Postgres.DSN == "" {
		t.Fatal("expected DSN")
	}
	if cfg.GetAccessTTL().Minutes() != 5 {
		t.Fatalf("access ttl = %v", cfg.GetAccessTTL())
	}
}

func TestLoadServerConfigInvalidJWT(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "server.yaml")
	content := `
grpc_address: "localhost:8082"
database:
  host: "db"
  port: "5432"
  user: "u"
  password: "p"
  db_name: "gk"
jwt:
  secret: "secret"
  access_ttl: invalid
  refresh_ttl: 1h
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	if _, err := LoadServerConfig(path); err == nil {
		t.Fatal("expected error for invalid access_ttl")
	}
}

func TestClientConfigGetTimeout(t *testing.T) {
	cfg := &ClientConfig{Server: ClientServerConfig{Timeout: "250ms"}}
	if cfg.GetTimeout() != 250*time.Millisecond {
		t.Fatalf("timeout = %v", cfg.GetTimeout())
	}
	cfg.Server.Timeout = ""
	if cfg.GetTimeout().Seconds() != 10 {
		t.Fatalf("default timeout = %v", cfg.GetTimeout())
	}
}

func TestLoadClientConfigMissingFile(t *testing.T) {
	if _, err := LoadClientConfig("/nonexistent/client.yaml"); err == nil {
		t.Fatal("expected error")
	}
}

package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadClientConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "client.yaml")
	content := `
server:
  address: "localhost:9090"
  timeout: 250ms
storage:
  db_path: "/tmp/test.db"
  files_dir: "/tmp/files"
  crypto_salt: "salt"
logger:
  level: "debug"
  format: "json"
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	cfg, err := LoadClientConfig(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Server.Address != "localhost:9090" || cfg.GetTimeout() != 250*time.Millisecond {
		t.Fatalf("server config mismatch: addr=%s timeout=%v", cfg.Server.Address, cfg.GetTimeout())
	}
	if cfg.Storage.DBPath != "/tmp/test.db" || cfg.Logger.Format != "json" {
		t.Fatalf("storage/logger mismatch: %+v", cfg)
	}
}

func TestClientConfigDefaultTimeout(t *testing.T) {
	cfg := &ClientConfig{}
	if cfg.GetTimeout().Seconds() != 10 {
		t.Fatalf("default timeout = %v", cfg.GetTimeout())
	}
}

func TestLoadClientConfigMissingCryptoSalt(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "client.yaml")
	content := `
server:
  address: "localhost:9090"
storage:
  db_path: "/tmp/test.db"
  files_dir: "/tmp/files"
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	if _, err := LoadClientConfig(path); err == nil {
		t.Fatal("expected error when crypto_salt is missing")
	}
}

package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

// ClientConfig contains CLI client settings.
type ClientConfig struct {
	Server  ClientServerConfig  `yaml:"server"`
	Storage ClientStorageConfig `yaml:"storage"`
	Logger  LoggerConfig        `yaml:"logger"`
}

// ClientServerConfig contains remote gRPC server settings.
type ClientServerConfig struct {
	Address string    `yaml:"address"`
	Timeout string    `yaml:"timeout"`
	TLS     TLSConfig `yaml:"tls"`
}

// ClientStorageConfig contains local SQLite storage settings.
type ClientStorageConfig struct {
	DBPath     string `yaml:"db_path"`
	FilesDir   string `yaml:"files_dir"`
	CryptoSalt string `yaml:"crypto_salt"`
}

func (c *ClientConfig) GetTimeout() time.Duration {
	if c.Server.Timeout == "" {
		return 10 * time.Second
	}
	timeout, err := time.ParseDuration(c.Server.Timeout)
	if err != nil {
		return 10 * time.Second
	}
	return timeout
}

// LoadClientConfig loads client configuration from YAML and applies defaults.
func LoadClientConfig(configPath string) (*ClientConfig, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("read client config: %w", err)
	}

	var cfg ClientConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse client config: %w", err)
	}

	if err := cfg.applyDefaults(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *ClientConfig) applyDefaults() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("resolve home dir: %w", err)
	}

	defaultDir := filepath.Join(home, ".gophkeeper")
	if c.Storage.DBPath == "" {
		c.Storage.DBPath = filepath.Join(defaultDir, "gophkeeper.db")
	}
	if c.Storage.FilesDir == "" {
		c.Storage.FilesDir = filepath.Join(defaultDir, "files")
	}
	if c.Server.Address == "" {
		c.Server.Address = "localhost:8082"
	}
	if c.Logger.Level == "" {
		c.Logger.Level = "info"
	}
	if c.Logger.Format == "" {
		c.Logger.Format = "text"
	}
	if c.Storage.CryptoSalt == "" {
		return fmt.Errorf("storage.crypto_salt is required")
	}
	return nil
}

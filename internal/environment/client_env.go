package environment

import (
	"fmt"

	"github.com/caarlos0/env/v6"
)

// EnvVarClient contains environment variables for CLI client.
type EnvVarClient struct {
	ConfigPath    string `env:"CLIENT_CONFIG_PATH"`
	ServerAddress string `env:"CLIENT_SERVER_ADDRESS"`
	DBPath        string `env:"CLIENT_DB_PATH"`
	FilesDir      string `env:"CLIENT_FILES_DIR"`
	LogLevel      string `env:"CLIENT_LOG_LEVEL"`
	LogFormat     string `env:"CLIENT_LOG_FORMAT"`
	TLSEnabled    string `env:"CLIENT_TLS_ENABLED"`
	TLSCAFile     string `env:"CLIENT_TLS_CA_FILE"`
	TLSServerName string `env:"CLIENT_TLS_SERVER_NAME"`
}

// LoadEnvVarClient parses client environment variables.
func LoadEnvVarClient() (EnvVarClient, error) {
	var envVar EnvVarClient
	if err := env.Parse(&envVar); err != nil {
		return EnvVarClient{}, fmt.Errorf("parse client env vars: %w", err)
	}
	return envVar, nil
}

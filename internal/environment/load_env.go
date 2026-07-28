package environment

import (
	"fmt"
	"github.com/caarlos0/env/v6"
)

type EnvVarServer struct {
	ConfigPath     string `env:"SERVER_CONFIG_PATH"`
	GRPCAddress    string `env:"SERVER_GRPC_ADDRESS"`
	LogLevel       string `env:"SERVER_LOG_LEVEL"`
	LogFormat      string `env:"SERVER_LOG_FORMAT"`
	DSN            string `env:"SERVER_DSN"`
	MinIOEndpoint  string `env:"SERVER_MINIO_ENDPOINT"`
	MinIOAccessKey string `env:"SERVER_MINIO_ACCESS_KEY"`
	MinIOSecretKey string `env:"SERVER_MINIO_SECRET_KEY"`
	MinIOBucket    string `env:"SERVER_MINIO_BUCKET"`
	MinIOUseSSL    string `env:"SERVER_MINIO_USE_SSL"`
	TLSEnabled     string `env:"SERVER_TLS_ENABLED"`
	TLSCertFile    string `env:"SERVER_TLS_CERT_FILE"`
	TLSKeyFile     string `env:"SERVER_TLS_KEY_FILE"`
}

func LoadEnvVarServer() (EnvVarServer, error) {
	var envVar EnvVarServer
	err := env.Parse(&envVar)
	if err != nil {
		return EnvVarServer{}, fmt.Errorf("failed to parse env vars for server: %w", err)
	}
	return envVar, nil
}

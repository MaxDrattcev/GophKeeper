package environment

import (
	"fmt"
	"github.com/caarlos0/env/v6"
)

type EnvVarServer struct {
	ConfigPath  string `env:"SERVER_CONFIG_PATH"`
	GRPCAddress string `env:"SERVER_GRPC_ADDRESS"`
	LogLevel    string `env:"SERVER_LOG_LEVEL"`
	LogFormat   string `env:"SERVER_LOG_FORMAT"`
	DSN         string `env:"SERVER_DSN"`
}

func LoadEnvVarServer() (EnvVarServer, error) {
	var envVar EnvVarServer
	err := env.Parse(&envVar)
	if err != nil {
		return EnvVarServer{}, fmt.Errorf("failed to parse env vars for server: %w", err)
	}
	return envVar, nil
}

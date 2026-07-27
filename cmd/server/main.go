package main

import (
	"context"
	"github.com/MaxDrattcev/GophKeeper/internal/app"
	"github.com/MaxDrattcev/GophKeeper/internal/config"
	"github.com/MaxDrattcev/GophKeeper/internal/config/db"
	"github.com/MaxDrattcev/GophKeeper/internal/environment"
	"github.com/MaxDrattcev/GophKeeper/internal/logger"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	stdlog "log"
)

func main() {
	flags, err := parseServerFlags()
	if err != nil {
		stdlog.Fatal("failed to parse flags: ", err)
	}

	env, err := environment.LoadEnvVarServer()
	if err != nil {
		stdlog.Fatal("failed to load env vars: ", err)
	}

	cfg, err := initConfig(env, *flags)
	if err != nil {
		stdlog.Fatal("failed to initialize config: ", err)
	}

	log := logger.New(cfg.Logger.Level, cfg.Logger.Format)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := db.NewConDB(ctx, cfg)
	if err != nil {
		stdlog.Fatal("Error connecting to database: ", err)
	}
	defer pool.Close()

	application, err := app.NewApp(ctx, cfg, log, pool)
	if err != nil {
		stdlog.Fatal("failed to create app: ", err)
	}

	if err := application.Run(); err != nil {
		stdlog.Fatal("failed to run app: ", err)
	}

}

func initConfig(envVar environment.EnvVarServer, flags ServerFlags) (*config.ServerConfig, error) {
	configPath := envVar.ConfigPath
	if configPath == "" {
		configPath = "config/server_config.yaml"
	}
	if flags.ConfigPath != "" {
		configPath = flags.ConfigPath
	}

	// загрузка yaml конфигурации
	cfg, err := config.LoadServerConfig(configPath)
	if err != nil {
		return nil, err
	}

	// присвоение переменных окружения
	if envVar.GRPCAddress != "" {
		cfg.GRPCAddress = envVar.GRPCAddress
	}
	if envVar.LogLevel != "" {
		cfg.Logger.Level = envVar.LogLevel
	}
	if envVar.LogFormat != "" {
		cfg.Logger.Format = envVar.LogFormat
	}
	if envVar.DSN != "" {
		cfg.Postgres.DSN = envVar.DSN
	}
	if envVar.MinIOEndpoint != "" {
		cfg.MinIO.Endpoint = envVar.MinIOEndpoint
	}
	if envVar.MinIOAccessKey != "" {
		cfg.MinIO.AccessKey = envVar.MinIOAccessKey
	}
	if envVar.MinIOSecretKey != "" {
		cfg.MinIO.SecretKey = envVar.MinIOSecretKey
	}
	if envVar.MinIOBucket != "" {
		cfg.MinIO.Bucket = envVar.MinIOBucket
	}
	if envVar.MinIOUseSSL != "" {
		cfg.MinIO.UseSSL = envVar.MinIOUseSSL == "true" || envVar.MinIOUseSSL == "1"
	}
	environment.ApplyServerTLS(&cfg.TLS, envVar)

	// присвоение флагов
	if flags.Address != "" {
		cfg.GRPCAddress = flags.Address
	}
	if flags.LogLevel != "" {
		cfg.Logger.Level = flags.LogLevel
	}
	if flags.LogFormat != "" {
		cfg.Logger.Format = flags.LogFormat
	}
	if flags.DSN != "" {
		cfg.Postgres.DSN = flags.DSN
	}

	return cfg, nil
}

package config

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"log"
	"net"
	"net/url"
	"os"
	"time"
)

// ServerConfig contains server settings.
type ServerConfig struct {
	GRPCAddress string         `yaml:"grpc_address"`
	TLS         TLSConfig      `yaml:"tls"`
	Logger      LoggerConfig   `yaml:"logger"`
	Postgres    PostgresConfig `yaml:"database"`
	JWT         JWTConfig      `yaml:"jwt"`
	MinIO       MinIOConfig    `yaml:"minio"`
}

// MinIOConfig contains MinIO object storage settings.
type MinIOConfig struct {
	Endpoint  string `yaml:"endpoint"`
	AccessKey string `yaml:"access_key"`
	SecretKey string `yaml:"secret_key"`
	Bucket    string `yaml:"bucket"`
	UseSSL    bool   `yaml:"use_ssl"`
}

type LoggerConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

// PostgresConfig contains PostgreSQL connection and pool settings.
type PostgresConfig struct {
	Host            string `yaml:"host"`
	Port            string `yaml:"port"`
	User            string `yaml:"user"`
	Password        string `yaml:"password"`
	DBName          string `yaml:"db_name"`
	SSLMode         string `yaml:"ssl_mode"`
	DSN             string
	MaxConns        int32  `yaml:"max_conns"`
	MinConns        int32  `yaml:"min_conns"`
	MaxConnLifetime int32  `yaml:"max_conn_lifetime"`
	MaxConnIdleTime int32  `yaml:"max_conn_idle_time"`
	PathMigration   string `yaml:"path_migration"`
}

type JWTConfig struct {
	Secret     string `yaml:"secret"`
	AccessTTL  string `yaml:"access_ttl"`
	RefreshTTL string `yaml:"refresh_ttl"`
}

func (s *ServerConfig) GetAccessTTL() time.Duration {
	accessTTL, err := time.ParseDuration(s.JWT.AccessTTL)
	if err != nil {
		log.Printf("invalid access_ttl in config: %v, default: 5 minute", err)
		return time.Duration(5 * time.Minute)
	}
	return accessTTL
}

func (s *ServerConfig) GetRefreshTTL() time.Duration {
	refreshTTL, err := time.ParseDuration(s.JWT.RefreshTTL)
	if err != nil {
		log.Printf("invalid refresh_ttl in config: %v, default: 30 minute", err)
		return time.Duration(30 * time.Minute)
	}
	return refreshTTL
}

// LoadServerConfig loads configuration for server from YAML file and initializes derived fields (e.g. DSN)
func LoadServerConfig(configPath string) (*ServerConfig, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	var config ServerConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed parsing config file: %w", err)
	}
	config.Postgres.DSN = initDSN(config)
	return &config, nil
}

// initDSN builds PostgreSQL DSN string from PostgresConfig fields.
func initDSN(cfg ServerConfig) string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.Postgres.User, cfg.Postgres.Password),
		Host:   net.JoinHostPort(cfg.Postgres.Host, cfg.Postgres.Port),
		Path:   "/" + cfg.Postgres.DBName,
	}
	q := url.Values{}
	if cfg.Postgres.SSLMode != "" {
		q.Set("sslmode", cfg.Postgres.SSLMode)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

package config

import (
	"fmt"
	"gopkg.in/yaml.v3"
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
	accessTTL   time.Duration
	refreshTTL  time.Duration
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
	return s.accessTTL
}

func (s *ServerConfig) GetRefreshTTL() time.Duration {
	return s.refreshTTL
}

// FinalizeServerConfig validates derived server settings such as JWT TTL values.
// Call it when constructing ServerConfig manually outside LoadServerConfig.
func FinalizeServerConfig(cfg *ServerConfig) error {
	return cfg.finalize()
}

func (s *ServerConfig) finalize() error {
	accessTTL, err := time.ParseDuration(s.JWT.AccessTTL)
	if err != nil {
		return fmt.Errorf("invalid jwt.access_ttl %q: %w", s.JWT.AccessTTL, err)
	}
	if accessTTL <= 0 {
		return fmt.Errorf("jwt.access_ttl must be positive")
	}

	refreshTTL, err := time.ParseDuration(s.JWT.RefreshTTL)
	if err != nil {
		return fmt.Errorf("invalid jwt.refresh_ttl %q: %w", s.JWT.RefreshTTL, err)
	}
	if refreshTTL <= 0 {
		return fmt.Errorf("jwt.refresh_ttl must be positive")
	}

	s.accessTTL = accessTTL
	s.refreshTTL = refreshTTL
	return nil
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
	if err := config.finalize(); err != nil {
		return nil, err
	}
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

package environment

import (
	"os"
	"testing"
)

func TestLoadEnvVarServer(t *testing.T) {
	t.Setenv("SERVER_GRPC_ADDRESS", "localhost:9999")
	t.Setenv("SERVER_DSN", "postgres://u:p@localhost/db")
	t.Setenv("SERVER_MINIO_ENDPOINT", "localhost:9000")
	t.Setenv("SERVER_MINIO_ACCESS_KEY", "key")
	t.Setenv("SERVER_MINIO_SECRET_KEY", "secret")
	t.Setenv("SERVER_MINIO_BUCKET", "bucket")
	t.Setenv("SERVER_MINIO_USE_SSL", "true")

	env, err := LoadEnvVarServer()
	if err != nil {
		t.Fatalf("load server env: %v", err)
	}
	if env.GRPCAddress != "localhost:9999" || env.DSN == "" || env.MinIOUseSSL != "true" {
		t.Fatalf("unexpected env: %+v", env)
	}
}

func TestLoadEnvVarClient(t *testing.T) {
	t.Setenv("CLIENT_SERVER_ADDRESS", "localhost:8082")
	t.Setenv("CLIENT_DB_PATH", "/tmp/db")
	t.Setenv("CLIENT_LOG_LEVEL", "debug")

	env, err := LoadEnvVarClient()
	if err != nil {
		t.Fatalf("load client env: %v", err)
	}
	if env.ServerAddress != "localhost:8082" || env.DBPath != "/tmp/db" {
		t.Fatalf("unexpected client env: %+v", env)
	}
}

func TestLoadEnvVarServerEmpty(t *testing.T) {
	_ = os.Unsetenv("SERVER_GRPC_ADDRESS")
	env, err := LoadEnvVarServer()
	if err != nil {
		t.Fatalf("load empty env: %v", err)
	}
	if env.GRPCAddress != "" {
		t.Fatalf("expected empty defaults")
	}
}

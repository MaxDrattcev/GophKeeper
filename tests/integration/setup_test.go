//go:build integration

package integration

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"github.com/MaxDrattcev/GophKeeper/internal/config"
	"github.com/MaxDrattcev/GophKeeper/internal/config/db"
	grpcserver "github.com/MaxDrattcev/GophKeeper/internal/grpc"
	"github.com/MaxDrattcev/GophKeeper/internal/grpc/interceptor"
	"github.com/MaxDrattcev/GophKeeper/internal/repository/postgres"
	"github.com/MaxDrattcev/GophKeeper/internal/service"
	miniostorage "github.com/MaxDrattcev/GophKeeper/internal/storage/minio"
	"github.com/MaxDrattcev/GophKeeper/internal/token"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

const (
	testPostgresDSN   = "postgres://gophkeeper:gophkeeper@127.0.0.1:55432/goph_keeper?sslmode=disable"
	testMinIOEndpoint = "127.0.0.1:59000"
)

var env *testEnv

type testEnv struct {
	AuthClient   gophkeeper.AuthServiceClient
	KeeperClient gophkeeper.KeeperServiceClient
	Conn         *grpc.ClientConn
}

func TestMain(m *testing.M) {
	root, err := projectRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "project root: %v\n", err)
		os.Exit(1)
	}

	manageDocker := os.Getenv("INTEGRATION_SKIP_DOCKER") != "1"
	if manageDocker {
		if err := dockerCompose(root, "up", "-d", "--wait"); err != nil {
			fmt.Fprintf(os.Stderr, "docker compose up: %v\n", err)
			os.Exit(1)
		}
		defer func() { _ = dockerCompose(root, "down", "-v") }()
	}

	cleanup, address, err := setup(context.Background(), root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "integration setup failed: %v\n", err)
		os.Exit(1)
	}
	defer cleanup()

	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Fprintf(os.Stderr, "grpc client: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	env = &testEnv{
		AuthClient:   gophkeeper.NewAuthServiceClient(conn),
		KeeperClient: gophkeeper.NewKeeperServiceClient(conn),
		Conn:         conn,
	}

	os.Exit(m.Run())
}

func dockerCompose(root string, args ...string) error {
	cmdArgs := append([]string{"compose", "-p", "gophkeeper-test", "-f", "docker-compose.test.yml"}, args...)
	cmd := exec.Command("docker", cmdArgs...)
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func setup(ctx context.Context, root string) (cleanup func(), grpcAddr string, err error) {
	dsn := os.Getenv("INTEGRATION_POSTGRES_DSN")
	if dsn == "" {
		dsn = testPostgresDSN
	}
	minioEndpoint := os.Getenv("INTEGRATION_MINIO_ENDPOINT")
	if minioEndpoint == "" {
		minioEndpoint = testMinIOEndpoint
	}

	cfg := &config.ServerConfig{
		Logger: config.LoggerConfig{Level: "error", Format: "text"},
		Postgres: config.PostgresConfig{
			DSN:             dsn,
			PathMigration:   "file://" + filepath.Join(root, "migrations/postgres"),
			MaxConns:        5,
			MinConns:        1,
			MaxConnLifetime: 5,
			MaxConnIdleTime: 5,
		},
		JWT: config.JWTConfig{
			Secret:     "integration-test-secret",
			AccessTTL:  "5m",
			RefreshTTL: "1h",
		},
		MinIO: config.MinIOConfig{
			Endpoint:  minioEndpoint,
			AccessKey: "minioadmin",
			SecretKey: "minioadmin",
			Bucket:    "gophkeeper-binary-test",
			UseSSL:    false,
		},
	}
	if err := config.FinalizeServerConfig(cfg); err != nil {
		return nil, "", fmt.Errorf("finalize server config: %w", err)
	}

	pool, err := db.NewConDB(ctx, cfg)
	if err != nil {
		return nil, "", fmt.Errorf("db connect: %w", err)
	}

	addr, stopServer, err := startGRPCServer(ctx, cfg, pool, slog.Default())
	if err != nil {
		pool.Close()
		return nil, "", err
	}

	cleanup = func() {
		stopServer()
		pool.Close()
	}

	return cleanup, addr, nil
}

func startGRPCServer(ctx context.Context, cfg *config.ServerConfig, pool *pgxpool.Pool, log *slog.Logger) (string, func(), error) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}

	userRepo := postgres.NewUserRepository(pool)
	refreshRepo := postgres.NewRefreshTokenRepository(pool)
	entryRepo := postgres.NewEntryRepository(pool)

	tokenService := token.NewToken(cfg)
	userService := service.NewUserService(cfg, log, userRepo, refreshRepo, *tokenService)

	blobStorage, err := miniostorage.New(ctx, cfg.MinIO)
	if err != nil {
		_ = lis.Close()
		return "", nil, err
	}
	entryService := service.NewEntryService(log, entryRepo, blobStorage)

	grpcSrv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(interceptor.Auth(tokenService)),
		grpc.ChainStreamInterceptor(interceptor.AuthStream(tokenService)),
	)
	gophkeeper.RegisterAuthServiceServer(grpcSrv, grpcserver.NewAuthServer(userService))
	gophkeeper.RegisterKeeperServiceServer(grpcSrv, grpcserver.NewKeeperServer(entryService))

	go func() {
		_ = grpcSrv.Serve(lis)
	}()

	stop := func() {
		grpcSrv.GracefulStop()
		_ = lis.Close()
	}

	return lis.Addr().String(), stop, nil
}

func projectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found")
		}
		dir = parent
	}
}

func authContext(ctx context.Context, accessToken string) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+accessToken)
}

func uniqueLogin(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}

func registerAndLogin(t *testing.T, login, password string) (access, refresh string) {
	t.Helper()
	ctx := context.Background()

	_, err := env.AuthClient.Register(ctx, gophkeeper.RegisterRequest_builder{
		Login:    login,
		Password: password,
	}.Build())
	if err != nil {
		t.Fatalf("register: %v", err)
	}

	resp, err := env.AuthClient.Login(ctx, gophkeeper.LoginRequest_builder{
		Login:    login,
		Password: password,
	}.Build())
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if resp.GetAccessToken() == "" || resp.GetRefreshToken() == "" {
		t.Fatal("expected tokens")
	}
	return resp.GetAccessToken(), resp.GetRefreshToken()
}

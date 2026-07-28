package app

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"github.com/MaxDrattcev/GophKeeper/internal/config"
	grpcserver "github.com/MaxDrattcev/GophKeeper/internal/grpc"
	"github.com/MaxDrattcev/GophKeeper/internal/grpc/interceptor"
	"github.com/MaxDrattcev/GophKeeper/internal/grpctls"
	"github.com/MaxDrattcev/GophKeeper/internal/repository/postgres"
	"github.com/MaxDrattcev/GophKeeper/internal/service"
	miniostorage "github.com/MaxDrattcev/GophKeeper/internal/storage/minio"
	"github.com/MaxDrattcev/GophKeeper/internal/token"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

type App struct {
	cfg          *config.ServerConfig
	log          *slog.Logger
	grpcServer   *grpc.Server
	grpcListener net.Listener
}

func NewApp(ctx context.Context, cfg *config.ServerConfig, log *slog.Logger, pool *pgxpool.Pool) (*App, error) {
	if cfg.GRPCAddress == "" {
		return nil, errors.New("grpc address is empty")
	}
	lis, err := net.Listen("tcp", cfg.GRPCAddress)
	if err != nil {
		return nil, err
	}

	userRepo := postgres.NewUserRepository(pool)
	refreshRepo := postgres.NewRefreshTokenRepository(pool)
	entryRepo := postgres.NewEntryRepository(pool)

	tokenService := token.NewToken(cfg)
	userService := service.NewUserService(cfg, log, userRepo, refreshRepo, *tokenService)

	blobStorage, err := miniostorage.New(ctx, cfg.MinIO)
	if err != nil {
		return nil, err
	}
	entryService := service.NewEntryService(log, entryRepo, blobStorage)

	serverOpts := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(
			interceptor.Logging(log),
			interceptor.Auth(tokenService),
		),
		grpc.ChainStreamInterceptor(
			interceptor.LoggingStream(log),
			interceptor.AuthStream(tokenService),
		),
	}
	tlsCreds, err := grpctls.ServerCredentials(cfg.TLS)
	if err != nil {
		return nil, err
	}
	if tlsCreds != nil {
		serverOpts = append([]grpc.ServerOption{grpc.Creds(tlsCreds)}, serverOpts...)
		log.Info("gRPC TLS enabled", "cert", cfg.TLS.CertFile)
	}

	grpcSrv := grpc.NewServer(serverOpts...)
	gophkeeper.RegisterAuthServiceServer(grpcSrv, grpcserver.NewAuthServer(userService))
	gophkeeper.RegisterKeeperServiceServer(grpcSrv, grpcserver.NewKeeperServer(entryService))

	return &App{
		cfg:          cfg,
		log:          log,
		grpcServer:   grpcSrv,
		grpcListener: lis,
	}, nil
}

func (a *App) Run() error {
	if a.cfg.TLS.Enabled {
		a.log.Info("gRPC server starting with TLS", "address", a.cfg.GRPCAddress)
	} else {
		a.log.Info("gRPC server starting", "address", a.cfg.GRPCAddress)
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- a.grpcServer.Serve(a.grpcListener)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	select {
	case err := <-errCh:
		return normalizeServeError(err)
	case sig := <-sigCh:
		a.log.Info("shutdown signal received", "signal", sig.String())
		a.grpcServer.GracefulStop()
		a.log.Info("gRPC server stopped")
		return normalizeServeError(<-errCh)
	}
}

func normalizeServeError(err error) error {
	if err == nil || errors.Is(err, grpc.ErrServerStopped) {
		return nil
	}
	return err
}

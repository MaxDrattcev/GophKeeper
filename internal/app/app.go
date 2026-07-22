package app

import (
	"errors"
	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	"github.com/MaxDrattcev/GophKeeper/internal/config"
	grpcserver "github.com/MaxDrattcev/GophKeeper/internal/grpc"
	"github.com/MaxDrattcev/GophKeeper/internal/grpc/interceptor"
	"github.com/MaxDrattcev/GophKeeper/internal/repository/postgres"
	"github.com/MaxDrattcev/GophKeeper/internal/service"
	"github.com/MaxDrattcev/GophKeeper/internal/token"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"log/slog"
	"net"
)

type App struct {
	cfg          *config.ServerConfig
	log          *slog.Logger
	grpcServer   *grpc.Server
	grpcListener net.Listener
}

func NewApp(cfg *config.ServerConfig, log *slog.Logger, pool *pgxpool.Pool) (*App, error) {
	if cfg.GRPCAddress == "" {
		return nil, errors.New("grpc address is empty")
	}
	lis, err := net.Listen("tcp", cfg.GRPCAddress)
	if err != nil {
		return nil, err
	}
	userRepo := postgres.NewUserRepository(pool)
	refreshRepo := postgres.NewRefreshTokenRepository(pool)
	tokenService := token.NewToken(cfg)
	userService := service.NewUserService(cfg, log, userRepo, refreshRepo, *tokenService)

	grpcSrv := grpc.NewServer(
		grpc.UnaryInterceptor(interceptor.Auth(tokenService)),
	)
	gophkeeper.RegisterAuthServiceServer(grpcSrv, grpcserver.NewAuthServer(userService))

	return &App{
		cfg:          cfg,
		log:          log,
		grpcServer:   grpcSrv,
		grpcListener: lis,
	}, nil
}

func (a *App) Run() error {
	a.log.Info("gRPC server starting", "address", a.cfg.GRPCAddress)
	return a.grpcServer.Serve(a.grpcListener)
}

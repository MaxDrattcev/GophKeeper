package interceptor

import (
	"context"
	"errors"
	"log/slog"

	grpcpkg "github.com/MaxDrattcev/GophKeeper/internal/grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Logging logs unary RPC calls that finish with server-side gRPC error codes.
func Logging(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		resp, err := handler(ctx, req)
		logServerError(log, info.FullMethod, err)
		return resp, err
	}
}

// LoggingStream logs streaming RPC calls that finish with server-side gRPC error codes.
func LoggingStream(log *slog.Logger) grpc.StreamServerInterceptor {
	return func(
		srv any,
		stream grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		err := handler(srv, stream)
		logServerError(log, info.FullMethod, err)
		return err
	}
}

func logServerError(log *slog.Logger, method string, err error) {
	if err == nil {
		return
	}

	st, ok := status.FromError(err)
	if !ok {
		log.Error("grpc request failed",
			"method", method,
			"code", codes.Unknown,
			"error", err,
		)
		return
	}
	if !isServerError(st.Code()) {
		return
	}

	errToLog := err
	var internalErr *grpcpkg.InternalError
	if errors.As(err, &internalErr) {
		errToLog = internalErr.Cause
	}

	log.Error("grpc request failed",
		"method", method,
		"code", st.Code().String(),
		"error", errToLog,
	)
}

func isServerError(code codes.Code) bool {
	switch code {
	case codes.Internal, codes.Unknown, codes.Unavailable, codes.DataLoss, codes.Aborted:
		return true
	default:
		return false
	}
}

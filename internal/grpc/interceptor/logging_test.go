package interceptor

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/MaxDrattcev/GophKeeper/api/proto/gophkeeper"
	grpcpkg "github.com/MaxDrattcev/GophKeeper/internal/grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func testLogger() (*slog.Logger, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	return slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})), buf
}

func TestLoggingServerError(t *testing.T) {
	log, buf := testLogger()
	interceptor := Logging(log)
	handler := func(ctx context.Context, req any) (any, error) {
		return nil, status.Error(codes.Internal, "database failure")
	}

	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: gophkeeper.KeeperService_GetEntry_FullMethodName,
	}, handler)
	if status.Code(err) != codes.Internal {
		t.Fatalf("expected internal error, got %v", err)
	}
	if !strings.Contains(buf.String(), "grpc request failed") {
		t.Fatalf("expected log entry, got: %s", buf.String())
	}
	if !strings.Contains(buf.String(), gophkeeper.KeeperService_GetEntry_FullMethodName) {
		t.Fatalf("expected method in log, got: %s", buf.String())
	}
}

func TestLoggingIgnoresClientError(t *testing.T) {
	log, buf := testLogger()
	interceptor := Logging(log)
	handler := func(ctx context.Context, req any) (any, error) {
		return nil, status.Error(codes.NotFound, "entry not found")
	}

	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: gophkeeper.KeeperService_GetEntry_FullMethodName,
	}, handler)
	if status.Code(err) != codes.NotFound {
		t.Fatalf("expected not found error, got %v", err)
	}
	if buf.Len() != 0 {
		t.Fatalf("client error should not be logged, got: %s", buf.String())
	}
}

func TestLoggingNonStatusError(t *testing.T) {
	log, buf := testLogger()
	interceptor := Logging(log)
	handler := func(ctx context.Context, req any) (any, error) {
		return nil, errors.New("unexpected error")
	}

	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: gophkeeper.KeeperService_GetEntry_FullMethodName,
	}, handler)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(buf.String(), "grpc request failed") {
		t.Fatalf("expected log entry for non-status error, got: %s", buf.String())
	}
}

func TestLoggingStreamServerError(t *testing.T) {
	log, buf := testLogger()
	interceptor := LoggingStream(log)
	handler := func(_ any, _ grpc.ServerStream) error {
		return status.Error(codes.Unavailable, "service unavailable")
	}

	err := interceptor(nil, nil, &grpc.StreamServerInfo{
		FullMethod: gophkeeper.KeeperService_UploadBinary_FullMethodName,
	}, handler)
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("expected unavailable error, got %v", err)
	}
	if !strings.Contains(buf.String(), "grpc request failed") {
		t.Fatalf("expected log entry, got: %s", buf.String())
	}
}

func TestLoggingInternalErrorCause(t *testing.T) {
	log, buf := testLogger()
	interceptor := Logging(log)
	handler := func(ctx context.Context, req any) (any, error) {
		return nil, &grpcpkg.InternalError{Cause: errors.New("postgres: relation users does not exist")}
	}

	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{
		FullMethod: gophkeeper.KeeperService_GetEntry_FullMethodName,
	}, handler)
	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.Internal {
		t.Fatalf("expected internal grpc status, got %v", err)
	}
	if st.Message() != grpcpkg.InternalServerErrorMsg {
		t.Fatalf("client should get neutral message, got %q", st.Message())
	}
	if !strings.Contains(buf.String(), "postgres: relation users does not exist") {
		t.Fatalf("server log should contain original error, got: %s", buf.String())
	}
}

func TestIsServerError(t *testing.T) {
	serverCodes := []codes.Code{
		codes.Internal,
		codes.Unknown,
		codes.Unavailable,
		codes.DataLoss,
		codes.Aborted,
	}
	for _, code := range serverCodes {
		if !isServerError(code) {
			t.Fatalf("expected %v to be a server error", code)
		}
	}

	clientCodes := []codes.Code{
		codes.NotFound,
		codes.InvalidArgument,
		codes.Unauthenticated,
		codes.FailedPrecondition,
	}
	for _, code := range clientCodes {
		if isServerError(code) {
			t.Fatalf("expected %v not to be a server error", code)
		}
	}
}

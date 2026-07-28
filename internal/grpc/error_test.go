package grpc

import (
	"errors"
	"strings"
	"testing"

	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func assertCode(t *testing.T, err error, want codes.Code) {
	t.Helper()
	st, ok := status.FromError(mapError(err))
	if !ok {
		t.Fatalf("expected grpc status")
	}
	if st.Code() != want {
		t.Fatalf("code = %v, want %v", st.Code(), want)
	}
}

func TestMapErrorDomainErrors(t *testing.T) {
	tests := []struct {
		err  error
		code codes.Code
	}{
		{domain.ErrUserExists, codes.AlreadyExists},
		{domain.ErrUserNotFound, codes.NotFound},
		{domain.ErrTokenHashNotFound, codes.Unauthenticated},
		{domain.ErrRefreshTokenExpired, codes.Unauthenticated},
		{domain.ErrEntryNotFound, codes.NotFound},
		{domain.ErrVersionConflict, codes.FailedPrecondition},
		{domain.ErrInvalidEntryType, codes.InvalidArgument},
		{domain.ErrBinaryNotUploaded, codes.FailedPrecondition},
		{domain.ErrInvalidSyncChange, codes.InvalidArgument},
	}

	for _, tc := range tests {
		assertCode(t, tc.err, tc.code)
	}
}

func TestMapErrorInternal(t *testing.T) {
	original := errors.New("postgres: relation users does not exist")
	mapped := mapError(original)

	st, ok := status.FromError(mapped)
	if !ok {
		t.Fatal("expected grpc status")
	}
	if st.Code() != codes.Internal {
		t.Fatalf("code = %v, want internal", st.Code())
	}
	if st.Message() != InternalServerErrorMsg {
		t.Fatalf("message = %q, want neutral client message", st.Message())
	}
	if strings.Contains(st.Message(), "postgres") {
		t.Fatal("internal error details must not be exposed to client")
	}

	var internalErr *InternalError
	if !errors.As(mapped, &internalErr) {
		t.Fatal("expected InternalError wrapper for server logging")
	}
	if !errors.Is(internalErr.Cause, original) {
		t.Fatalf("expected original error preserved, got %v", internalErr.Cause)
	}
}

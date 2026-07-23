package grpc

import (
	"errors"
	"testing"

	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"github.com/jackc/pgx/v5/pgconn"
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

func TestMapErrorPostgresUniqueViolation(t *testing.T) {
	pgErr := &pgconn.PgError{Code: "23505"}
	assertCode(t, pgErr, codes.AlreadyExists)
}

func TestMapErrorInternal(t *testing.T) {
	assertCode(t, errors.New("boom"), codes.Internal)
}

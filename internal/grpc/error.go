package grpc

import (
	"errors"

	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const InternalServerErrorMsg = "internal server error"

// InternalError hides internal error details from clients while preserving the cause for server logging.
type InternalError struct {
	Cause error
}

func (e *InternalError) Error() string {
	return InternalServerErrorMsg
}

func (e *InternalError) GRPCStatus() *status.Status {
	return status.New(codes.Internal, InternalServerErrorMsg)
}

func mapError(err error) error {
	switch {
	case errors.Is(err, domain.ErrUserExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, domain.ErrUserNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrTokenHashNotFound):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, domain.ErrTokenExpired):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, domain.ErrRefreshTokenExpired):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, domain.ErrEntryNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrVersionConflict):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, domain.ErrInvalidEntryType):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrBinaryNotUploaded):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, domain.ErrInvalidSyncChange):
		return status.Error(codes.InvalidArgument, err.Error())
	}
	return mapInternalError(err)
}

func mapInternalError(err error) error {
	if err == nil {
		return nil
	}
	return &InternalError{Cause: err}
}

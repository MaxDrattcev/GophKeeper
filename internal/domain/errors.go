package domain

import "errors"

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrTokenHashNotFound   = errors.New("token hash not found")
	ErrUserExists          = errors.New("user already exists")
	ErrTokenExpired        = errors.New("token expired")
	ErrRefreshTokenExpired = errors.New("refresh token expired")
	ErrEntryNotFound       = errors.New("entry not found")
	ErrVersionConflict     = errors.New("entry version conflict")
	ErrInvalidEntryType    = errors.New("invalid entry type")
	ErrBinaryNotUploaded   = errors.New("binary data not uploaded")
	ErrInvalidSyncChange   = errors.New("invalid sync change")
)

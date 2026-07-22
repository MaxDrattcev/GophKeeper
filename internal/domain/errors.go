package domain

import "errors"

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrTokenHashNotFound   = errors.New("token hash not found")
	ErrUserExists          = errors.New("user already exists")
	ErrTokenExpired        = errors.New("token expired")
	ErrRefreshTokenExpired = errors.New("refresh token expired")
)

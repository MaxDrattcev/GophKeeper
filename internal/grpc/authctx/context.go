package authctx

import (
	"context"
	"errors"
	"github.com/google/uuid"
)

type ctxKey struct{}

type User struct {
	ID    uuid.UUID
	Login string
}

func WithUser(ctx context.Context, user User) context.Context {
	return context.WithValue(ctx, ctxKey{}, user)
}

func UserFromContext(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(ctxKey{}).(User)
	return user, ok
}

func UserID(ctx context.Context) (uuid.UUID, error) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return uuid.Nil, errors.New("user not found in context")
	}
	return user.ID, nil
}

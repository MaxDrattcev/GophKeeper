package postgres

import (
	"context"
	"errors"
	"fmt"
	"github.com/MaxDrattcev/GophKeeper/internal/domain"
	"github.com/MaxDrattcev/GophKeeper/internal/domain/models"
	"github.com/MaxDrattcev/GophKeeper/internal/repository/retry"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) domain.UserRepository {
	return &UserRepository{
		pool: pool,
	}
}

func (u *UserRepository) Create(ctx context.Context, user models.User) error {
	query := "INSERT INTO users (id, login, password_hash) VALUES ($1, $2, $3)"

	return retry.WithRetry(ctx, func() error {
		_, err := u.pool.Exec(ctx, query, user.ID, user.Login, user.PasswordHash)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return domain.ErrUserExists
			}
			return fmt.Errorf("insert user: %w", err)
		}
		return nil
	})
}

func (u *UserRepository) GetByID(ctx context.Context, userID uuid.UUID) (models.User, error) {
	query := "SELECT id, login, password_hash, created_at FROM users WHERE id = $1"
	var user models.User
	err := retry.WithRetry(ctx, func() error {
		return u.pool.QueryRow(ctx, query, userID).Scan(
			&user.ID,
			&user.Login,
			&user.PasswordHash,
			&user.CreatedAt,
		)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, domain.ErrUserNotFound
		}
		return models.User{}, fmt.Errorf("get user by ID: %w", err)
	}
	return user, nil
}

func (u *UserRepository) GetByLogin(ctx context.Context, login string) (models.User, error) {
	query := "SELECT id, login, password_hash, created_at FROM users WHERE login = $1"

	var user models.User

	err := retry.WithRetry(ctx, func() error {
		return u.pool.QueryRow(ctx, query, login).Scan(
			&user.ID,
			&user.Login,
			&user.PasswordHash,
			&user.CreatedAt,
		)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, domain.ErrUserNotFound
		}
		return models.User{}, fmt.Errorf("get user by login: %w", err)
	}
	return user, nil
}

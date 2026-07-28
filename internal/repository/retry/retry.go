// internal/repository/retry/retry.go
package retry

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	MaxAttempts int
	Delays      []time.Duration
}

var defaultConfig = Config{
	MaxAttempts: 4,
	Delays: []time.Duration{
		time.Second,
		3 * time.Second,
		5 * time.Second,
	},
}

// WithRetry retries fn on transient PostgreSQL/transport errors.
func WithRetry(ctx context.Context, fn func() error) error {
	return withRetry(ctx, defaultConfig, fn)
}

// WithRetryConfig is optional, if you need custom settings in tests.
func WithRetryConfig(ctx context.Context, cfg Config, fn func() error) error {
	return withRetry(ctx, cfg, fn)
}

// WithTxRetry runs fn in a transaction with retry.
func WithTxRetry(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	return WithRetry(ctx, func() error {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}

		if err := fn(tx); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}

		return tx.Commit(ctx)
	})
}

func withRetry(ctx context.Context, cfg Config, fn func() error) error {
	if cfg.MaxAttempts <= 0 {
		cfg = defaultConfig
	}

	var lastErr error

	for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}
		if !isRetryable(err) {
			return err
		}

		lastErr = err
		if attempt == cfg.MaxAttempts {
			break
		}

		if err := sleep(ctx, delayForAttempt(cfg.Delays, attempt)); err != nil {
			return err
		}
	}

	return lastErr
}

func isRetryable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return isRetryablePGCode(pgErr.Code)
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}

	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "connection reset") ||
		strings.Contains(msg, "broken pipe") ||
		strings.Contains(msg, "connection refused") ||
		errors.Is(err, io.EOF)
}

func isRetryablePGCode(code string) bool {
	switch code {
	case "40001", "40P01": // deadlock / serialization
		return true
	case "57P01", "57P02", "57P03", "53300", "55006", "55P03":
		return true
	default:
		return strings.HasPrefix(code, "08") // connection errors
	}
}

func delayForAttempt(delays []time.Duration, attempt int) time.Duration {
	if len(delays) == 0 {
		return time.Second
	}
	idx := attempt - 1
	if idx >= len(delays) {
		return delays[len(delays)-1]
	}
	return delays[idx]
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

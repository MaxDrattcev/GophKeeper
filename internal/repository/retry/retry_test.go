package retry

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestWithRetrySuccess(t *testing.T) {
	calls := 0
	err := WithRetryConfig(context.Background(), Config{MaxAttempts: 3, Delays: []time.Duration{time.Millisecond}}, func() error {
		calls++
		if calls < 2 {
			return &pgconn.PgError{Code: "40001"}
		}
		return nil
	})
	if err != nil || calls != 2 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestWithRetryNonRetryable(t *testing.T) {
	want := errors.New("fatal")
	err := WithRetry(context.Background(), func() error {
		return want
	})
	if !errors.Is(err, want) {
		t.Fatalf("expected fatal error, got %v", err)
	}
}

func TestIsRetryable(t *testing.T) {
	if isRetryable(nil) {
		t.Fatal("nil is not retryable")
	}
	if !isRetryable(&pgconn.PgError{Code: "40001"}) {
		t.Fatal("deadlock should be retryable")
	}
	if isRetryable(context.Canceled) {
		t.Fatal("canceled should not retry")
	}
	if !isRetryable(errors.New("connection reset by peer")) {
		t.Fatal("connection reset should retry")
	}
	if !isRetryable(io.EOF) {
		t.Fatal("EOF should retry")
	}
}

func TestDelayForAttempt(t *testing.T) {
	delays := []time.Duration{time.Second, 2 * time.Second, 3 * time.Second}
	if delayForAttempt(delays, 1) != time.Second {
		t.Fatal("first delay mismatch")
	}
	if delayForAttempt(delays, 10) != 3*time.Second {
		t.Fatal("last delay should clamp")
	}
	if delayForAttempt(nil, 1) != time.Second {
		t.Fatal("default delay expected")
	}
}

func TestSleepRespectsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := sleep(ctx, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled, got %v", err)
	}
}

func TestIsRetryablePGCode(t *testing.T) {
	if !isRetryablePGCode("57P01") || !isRetryablePGCode("08006") {
		t.Fatal("expected retryable pg codes")
	}
	if isRetryablePGCode("23505") {
		t.Fatal("unique violation should not retry")
	}
}

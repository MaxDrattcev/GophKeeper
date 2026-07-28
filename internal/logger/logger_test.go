package logger

import (
	"log/slog"
	"testing"
)

func TestNewTextAndJSON(t *testing.T) {
	text := New("debug", "text")
	if text == nil {
		t.Fatal("expected text logger")
	}

	jsonLogger := New("warn", "json")
	if jsonLogger == nil {
		t.Fatal("expected json logger")
	}

	defaults := New("", "")
	if defaults == nil {
		t.Fatal("expected default logger")
	}
}

func TestParseLevel(t *testing.T) {
	tests := []struct {
		in   string
		want slog.Level
	}{
		{"debug", slog.LevelDebug},
		{"warn", slog.LevelWarn},
		{"warning", slog.LevelWarn},
		{"error", slog.LevelError},
		{"info", slog.LevelInfo},
		{"unknown", slog.LevelInfo},
	}
	for _, tc := range tests {
		if got := parseLevel(tc.in); got != tc.want {
			t.Fatalf("parseLevel(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

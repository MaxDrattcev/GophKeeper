package validate

import (
	"flag"
	"os"
	"testing"
)

func TestCheckUnknownFlags(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
	_ = flag.String("c", "", "config")
	_ = flag.String("a", "", "address")

	os.Args = []string{"cmd", "-c", "cfg.yaml"}
	if err := CheckUnknownFlags(); err != nil {
		t.Fatalf("expected known flags ok, got %v", err)
	}

	os.Args = []string{"cmd", "-missing"}
	if err := CheckUnknownFlags(); err == nil {
		t.Fatal("expected unknown flag error")
	}
}

func TestCheckUnknownFlagsSkipsPositionalArgs(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)
	_ = flag.String("c", "", "config")
	os.Args = []string{"cmd", "positional", "-c", "cfg.yaml"}

	if err := CheckUnknownFlags(); err != nil {
		t.Fatalf("expected ok, got %v", err)
	}
}

package main

import (
	"github.com/MaxDrattcev/GophKeeper/internal/client/cli"
)

var (
	// Version is set at build time via -ldflags.
	Version = "dev"
	// BuildDate is set at build time via -ldflags.
	BuildDate = "unknown"
)

func main() {
	cli.Execute(Version, BuildDate)
}

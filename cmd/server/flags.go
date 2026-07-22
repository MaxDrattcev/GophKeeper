package main

import (
	"flag"
	"github.com/MaxDrattcev/GophKeeper/internal/validate"
)

type ServerFlags struct {
	ConfigPath string
	Address    string
	LogLevel   string
	LogFormat  string
	DSN        string
}

func parseServerFlags() (*ServerFlags, error) {
	var (
		configPath = flag.String("c", "", "path to config file")
		address    = flag.String("a", "", "server address and port")
		logLevel   = flag.String("log_lvl", "", "logger level")
		logFormat  = flag.String("log_form", "", "logger format")
		DSN        = flag.String("dsn", "", "DSN database connection")
	)
	flag.Parse()

	if err := validate.CheckUnknownFlags(); err != nil {
		return nil, err
	}

	return &ServerFlags{
		ConfigPath: *configPath,
		Address:    *address,
		LogLevel:   *logLevel,
		LogFormat:  *logFormat,
		DSN:        *DSN,
	}, nil
}

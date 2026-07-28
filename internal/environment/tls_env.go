package environment

import "github.com/MaxDrattcev/GophKeeper/internal/config"

// ApplyServerTLS overrides server TLS settings from environment variables.
func ApplyServerTLS(cfg *config.TLSConfig, env EnvVarServer) {
	if isTrue(env.TLSEnabled) {
		cfg.Enabled = true
	} else if isFalse(env.TLSEnabled) {
		cfg.Enabled = false
	}
	if env.TLSCertFile != "" {
		cfg.CertFile = env.TLSCertFile
	}
	if env.TLSKeyFile != "" {
		cfg.KeyFile = env.TLSKeyFile
	}
}

// ApplyClientTLS overrides client TLS settings from environment variables.
func ApplyClientTLS(cfg *config.TLSConfig, env EnvVarClient) {
	if isTrue(env.TLSEnabled) {
		cfg.Enabled = true
	} else if isFalse(env.TLSEnabled) {
		cfg.Enabled = false
	}
	if env.TLSCAFile != "" {
		cfg.CAFile = env.TLSCAFile
	}
	if env.TLSServerName != "" {
		cfg.ServerName = env.TLSServerName
	}
}

func isTrue(value string) bool {
	return value == "true" || value == "1"
}

func isFalse(value string) bool {
	return value == "false" || value == "0"
}

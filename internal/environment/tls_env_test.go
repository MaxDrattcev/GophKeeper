package environment

import (
	"testing"

	"github.com/MaxDrattcev/GophKeeper/internal/config"
)

func TestApplyServerTLS(t *testing.T) {
	cfg := config.TLSConfig{}
	ApplyServerTLS(&cfg, EnvVarServer{
		TLSEnabled:  "true",
		TLSCertFile: "server.crt",
		TLSKeyFile:  "server.key",
	})
	if !cfg.Enabled || cfg.CertFile != "server.crt" || cfg.KeyFile != "server.key" {
		t.Fatalf("unexpected tls config: %+v", cfg)
	}
}

func TestApplyClientTLS(t *testing.T) {
	cfg := config.TLSConfig{Enabled: true}
	ApplyClientTLS(&cfg, EnvVarClient{
		TLSEnabled:    "false",
		TLSCAFile:     "ca.crt",
		TLSServerName: "localhost",
	})
	if cfg.Enabled || cfg.CAFile != "ca.crt" || cfg.ServerName != "localhost" {
		t.Fatalf("unexpected tls config: %+v", cfg)
	}
}

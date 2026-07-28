package grpctls

import (
	"testing"

	"github.com/MaxDrattcev/GophKeeper/internal/config"
)

func TestServerCredentialsDisabled(t *testing.T) {
	creds, err := ServerCredentials(config.TLSConfig{Enabled: false})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if creds != nil {
		t.Fatal("expected nil credentials when tls disabled")
	}
}

func TestClientCredentialsDisabled(t *testing.T) {
	creds, err := ClientCredentials(config.TLSConfig{Enabled: false}, "localhost:8082")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if creds == nil {
		t.Fatal("expected insecure credentials")
	}
}

func TestServerCredentialsMissingFiles(t *testing.T) {
	_, err := ServerCredentials(config.TLSConfig{
		Enabled:  true,
		CertFile: "/nonexistent/server.crt",
		KeyFile:  "/nonexistent/server.key",
	})
	if err == nil {
		t.Fatal("expected error for missing cert files")
	}
}

func TestClientCredentialsMissingCA(t *testing.T) {
	_, err := ClientCredentials(config.TLSConfig{
		Enabled: true,
		CAFile:  "/nonexistent/ca.crt",
	}, "localhost:8082")
	if err == nil {
		t.Fatal("expected error for missing ca file")
	}
}

func TestHostFromAddress(t *testing.T) {
	if hostFromAddress("localhost:8082") != "localhost" {
		t.Fatal("host parse failed")
	}
	if hostFromAddress("127.0.0.1:9090") != "127.0.0.1" {
		t.Fatal("ip host parse failed")
	}
}

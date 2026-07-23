// Package grpctls loads TLS credentials for gRPC client and server.
package grpctls

import (
	"fmt"
	"os"

	"github.com/MaxDrattcev/GophKeeper/internal/config"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

// ServerCredentials returns TLS credentials for gRPC server or nil when TLS is disabled.
func ServerCredentials(cfg config.TLSConfig) (credentials.TransportCredentials, error) {
	if !cfg.Enabled {
		return nil, nil
	}
	if cfg.CertFile == "" || cfg.KeyFile == "" {
		return nil, fmt.Errorf("tls cert_file and key_file are required when tls is enabled")
	}
	if err := fileExists(cfg.CertFile); err != nil {
		return nil, fmt.Errorf("tls cert_file: %w", err)
	}
	if err := fileExists(cfg.KeyFile); err != nil {
		return nil, fmt.Errorf("tls key_file: %w", err)
	}

	creds, err := credentials.NewServerTLSFromFile(cfg.CertFile, cfg.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("load server tls: %w", err)
	}
	return creds, nil
}

// ClientCredentials returns transport credentials for gRPC client.
func ClientCredentials(cfg config.TLSConfig, serverAddress string) (credentials.TransportCredentials, error) {
	if !cfg.Enabled {
		return insecure.NewCredentials(), nil
	}
	if cfg.CAFile == "" {
		return nil, fmt.Errorf("tls ca_file is required when tls is enabled")
	}
	if err := fileExists(cfg.CAFile); err != nil {
		return nil, fmt.Errorf("tls ca_file: %w", err)
	}

	serverName := cfg.ServerName
	if serverName == "" {
		serverName = hostFromAddress(serverAddress)
	}

	creds, err := credentials.NewClientTLSFromFile(cfg.CAFile, serverName)
	if err != nil {
		return nil, fmt.Errorf("load client tls: %w", err)
	}
	return creds, nil
}

func fileExists(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("%s is a directory", path)
	}
	return nil
}

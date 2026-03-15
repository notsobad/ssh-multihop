package util

import (
	"fmt"
	"net"
	"os"
	"path/filepath"

	"github.com/hallelujah-shih/ssh-multihop/internal/pkg/config"
)

// ResolveHost resolves hostname to IP address following SSH resolution order:
// 1. Special case: "local" → 127.0.0.1
// 2. SSH config lookup
// 3. DNS fallback
func ResolveHost(hostname string) (string, error) {
	// 1. Special handling
	if hostname == "local" {
		return "127.0.0.1", nil
	}

	// 2. SSH config priority
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	configPath := filepath.Join(homeDir, ".ssh", "config")

	parser := config.NewParser()
	_, err = parser.ParseConfig(configPath)
	if err != nil {
		// If SSH config doesn't exist, skip to DNS
		return resolveByDNS(hostname)
	}

	// Try to get HostName from SSH config
	hostConfig, err := parser.GetHostConfig(hostname)
	if err == nil && hostConfig.HostName != "" {
		// Use the HostName from SSH config
		hostname = hostConfig.HostName
	}

	// 3. DNS resolution
	return resolveByDNS(hostname)
}

// resolveByDNS performs DNS lookup and returns the first IP address
func resolveByDNS(hostname string) (string, error) {
	ips, err := net.LookupHost(hostname)
	if err != nil {
		return "", fmt.Errorf("DNS resolution failed for '%s': %w", hostname, err)
	}

	if len(ips) == 0 {
		return "", fmt.Errorf("no IPs found for host '%s'", hostname)
	}

	return ips[0], nil
}

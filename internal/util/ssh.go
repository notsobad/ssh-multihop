package util

import (
	"fmt"
	"net"
)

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

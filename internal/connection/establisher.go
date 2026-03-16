package connection

import (
	"fmt"
	"net"
	"syscall"

	"github.com/hallelujah-shih/ssh-multihop/internal/tunnel"
	"golang.org/x/crypto/ssh"
)

// Establish establishes SSH connections through multiple hops.
//
// It connects sequentially through each hop:
// - First hop: direct connection via net.Dial
// - Subsequent hops: connection through previous hop's Dial
//
// Returns:
// - finalClient: the last SSH client in the chain (for port forwarding)
// - allClients: all SSH clients (for connection pooling)
// - error: any error that occurred (includes hop index)
func Establish(hops []*tunnel.HopConfig, builder *SSHClientConfigBuilder) (finalClient *ssh.Client, allClients []*ssh.Client, err error) {
	// Validate inputs
	if len(hops) == 0 {
		return nil, nil, fmt.Errorf("no hops provided")
	}

	if builder == nil {
		return nil, nil, fmt.Errorf("builder is nil")
	}

	// Create slice to track all clients
	allClients = make([]*ssh.Client, 0, len(hops))

	// Establish connections sequentially
	for i, hop := range hops {
		// Build SSH config for this hop
		sshConfig, err := builder.Build(hop)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to build SSH config for hop %d (%s): %w", i, hop.Host, err)
		}

		// Establish connection
		var conn net.Conn
		// Use net.JoinHostPort to support both IPv4 and IPv6
		addr := net.JoinHostPort(hop.HostName, fmt.Sprintf("%d", hop.Port))

		if i == 0 {
			// First hop: direct connection
			conn, err = net.DialTimeout("tcp", addr, defaultTimeout)
		} else {
			// Subsequent hops: dial through previous hop
			prevClient := allClients[i-1]
			conn, err = prevClient.Dial("tcp", addr)
		}

		if err != nil {
			return nil, nil, fmt.Errorf("failed to connect to hop %d (%s at %s): %w", i, hop.Host, addr, err)
		}

		// Configure TCP keepalive to detect connection breaks faster
		// This helps detect remote host reboots much faster than system default (7200s)
		if err := configureTCPKeepalive(conn); err != nil {
			_ = conn.Close()
			return nil, nil, fmt.Errorf("failed to configure TCP keepalive for hop %d (%s): %w", i, hop.Host, err)
		}

		// Create SSH client connection
		sshConn, chans, reqs, err := ssh.NewClientConn(conn, addr, sshConfig)
		if err != nil {
			_ = conn.Close()
			return nil, nil, fmt.Errorf("SSH handshake failed for hop %d (%s): %w", i, hop.Host, err)
		}

		// Create SSH client
		client := ssh.NewClient(sshConn, chans, reqs)
		allClients = append(allClients, client)
	}

	// Return final client and all clients
	finalClient = allClients[len(allClients)-1]
	return finalClient, allClients, nil
}

// defaultTimeout is the default timeout for establishing TCP connections
const defaultTimeout = 30 * 1000000000 // 30 seconds in nanoseconds

// configureTCPKeepalive configures TCP keepalive on a connection
// This allows detection of broken connections much faster than system default (7200s)
func configureTCPKeepalive(conn net.Conn) error {
	tcpConn, ok := conn.(*net.TCPConn)
	if !ok {
		// Not a TCP connection (might be Unix socket), skip
		return nil
	}

	// Get raw file descriptor
	file, err := tcpConn.File()
	if err != nil {
		return fmt.Errorf("failed to get file descriptor: %w", err)
	}
	defer func() { _ = file.Close() }()

	fd := int(file.Fd())

	// Configure TCP keepalive
	// SO_KEEPALIVE: Enable keepalive
	if err := syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_KEEPALIVE, 1); err != nil {
		return fmt.Errorf("failed to enable SO_KEEPALIVE: %w", err)
	}

	// TCP_KEEPIDLE: Seconds of inactivity before sending first keepalive (15s)
	// TCP_KEEPINTVL: Seconds between failed keepalive probes (5s)
	// TCP_KEEPCNT: Number of failed keepalive probes before giving up (3)
	// Total detection time: 15s + 3 * 5s = 30 seconds

	// Note: These constants might not exist on all platforms
	// Linux uses TCP_KEEPIDLE/TCP_KEEPINTVL/TCP_KEEPCNT
	// macOS/BSD uses TCP_KEEPALIVE/TCP_KEEPINTVL

	// Try Linux constants first
	const (
		TCP_KEEPIDLE  = 0x4 // Seconds of inactivity before sending first keepalive
		TCP_KEEPINTVL = 0x5 // Seconds between keepalive probes
		TCP_KEEPCNT   = 0x6 // Number of failed probes before giving up
	)

	// Set TCP_KEEPIDLE (15 seconds)
	if err := syscall.SetsockoptInt(fd, syscall.IPPROTO_TCP, TCP_KEEPIDLE, 15); err != nil {
		// Might fail on non-Linux systems, continue anyway
		return fmt.Errorf("failed to set TCP_KEEPIDLE: %w", err)
	}

	// Set TCP_KEEPINTVL (5 seconds)
	if err := syscall.SetsockoptInt(fd, syscall.IPPROTO_TCP, TCP_KEEPINTVL, 5); err != nil {
		return fmt.Errorf("failed to set TCP_KEEPINTVL: %w", err)
	}

	// Set TCP_KEEPCNT (3 probes)
	if err := syscall.SetsockoptInt(fd, syscall.IPPROTO_TCP, TCP_KEEPCNT, 3); err != nil {
		return fmt.Errorf("failed to set TCP_KEEPCNT: %w", err)
	}

	return nil
}

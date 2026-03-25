package connection

import (
	"fmt"
	"net"

	"github.com/hallelujah-shih/ssh-multihop/internal/tunnel"
	"github.com/hallelujah-shih/ssh-multihop/internal/util"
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
			closeAllClients(allClients)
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
			closeAllClients(allClients)
			return nil, nil, fmt.Errorf("failed to connect to hop %d (%s at %s): %w", i, hop.Host, addr, err)
		}

		// Configure TCP keepalive to detect connection breaks faster
		// This helps detect remote host reboots much faster than system default (7200s)
		// Only applies to direct TCP connections (first hop), not SSH-tunneled connections
		if i == 0 {
			if err := util.SetTCPKeepalive(conn); err != nil {
				_ = conn.Close()
				closeAllClients(allClients)
				return nil, nil, fmt.Errorf("failed to configure TCP keepalive for hop %d (%s): %w", i, hop.Host, err)
			}
		}

		// Create SSH client connection
		sshConn, chans, reqs, err := ssh.NewClientConn(conn, addr, sshConfig)
		if err != nil {
			_ = conn.Close()
			closeAllClients(allClients)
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

// closeAllClients closes all SSH clients in reverse order.
// This is used to cleanup partially established connections on error.
func closeAllClients(clients []*ssh.Client) {
	for i := len(clients) - 1; i >= 0; i-- {
		if clients[i] != nil {
			_ = clients[i].Close()
		}
	}
}

// defaultTimeout is the default timeout for establishing TCP connections
const defaultTimeout = 30 * 1000000000 // 30 seconds in nanoseconds

package connection

import (
	"fmt"

	"github.com/hallelujah-shih/ssh-multihop/internal/tunnel"
	"golang.org/x/crypto/ssh"
)

// CleanupFunc is a function that cleans up resources
type CleanupFunc func()

// EstablishSSHChain establishes SSH connections through a hop chain
// Returns the final SSH client and a cleanup function.
//
// This is a simplified connection establishment that:
// - Creates SSH connections through multi-hop chain
// - Returns only the final client (for Forward to use)
// - Provides cleanup function to close all connections
// - No health monitoring, no auto-reconnect, no state management
//
// Forward manages its own health checking and rebuild logic.
//
// The passphraseSocket parameter is used for retrieving SSH key passphrases.
func EstablishSSHChain(hopChain []*tunnel.HopConfig, passphraseSocket *PassphraseSocket) (*ssh.Client, CleanupFunc, error) {
	if len(hopChain) == 0 {
		return nil, nil, fmt.Errorf("empty hop chain")
	}

	// Skip the first hop (local machine)
	if len(hopChain) < 2 {
		return nil, nil, fmt.Errorf("hop chain must have at least 2 hops (local + destination)")
	}

	var clients []*ssh.Client
	var cleanups []CleanupFunc

	// Establish connections for each hop after local
	for i := 1; i < len(hopChain); i++ {
		hop := hopChain[i]

		// Determine previous client (nil for first connection after local)
		var prevClient *ssh.Client
		if len(clients) > 0 {
			prevClient = clients[len(clients)-1]
		}

		// Establish connection to this hop
		client, cleanup, err := establishSingleHop(hop, prevClient, passphraseSocket)
		if err != nil {
			// Cleanup all previous connections on error
			for j := len(cleanups) - 1; j >= 0; j-- {
				cleanups[j]()
			}
			return nil, nil, fmt.Errorf("failed to establish hop %d (%s): %w", i, hop.Host, err)
		}

		clients = append(clients, client)
		cleanups = append(cleanups, cleanup)
	}

	// Create unified cleanup function that closes all connections in reverse order
	unifiedCleanup := func() {
		for i := len(cleanups) - 1; i >= 0; i-- {
			cleanups[i]()
		}
	}

	// Return the final client
	return clients[len(clients)-1], unifiedCleanup, nil
}

// establishSingleHop establishes a single SSH connection
// If prevClient is nil, establishes direct connection
// If prevClient is provided, establishes tunneled connection through it
func establishSingleHop(hop *tunnel.HopConfig, prevClient *ssh.Client, passphraseSocket *PassphraseSocket) (*ssh.Client, CleanupFunc, error) {
	// Build SSH config for this hop
	builder := NewSSHClientConfigBuilder()
	if passphraseSocket != nil {
		builder.SetPassphraseSocket(passphraseSocket)
	}
	config, err := builder.Build(hop)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to build SSH config: %w", err)
	}

	// Build address string in "hostname:port" format
	address := fmt.Sprintf("%s:%d", hop.HostName, hop.Port)

	// Establish connection
	var client *ssh.Client
	if prevClient == nil {
		// Direct connection
		client, err = dialDirect(address, config)
	} else {
		// Tunneled connection through previous hop
		client, err = dialTunneled(prevClient, address, config)
	}

	if err != nil {
		return nil, nil, err
	}

	// Create cleanup function
	cleanup := func() {
		_ = client.Close()
	}

	return client, cleanup, nil
}

// dialDirect establishes a direct SSH connection
func dialDirect(hostname string, config *ssh.ClientConfig) (*ssh.Client, error) {
	conn, err := ssh.Dial("tcp", hostname, config)
	if err != nil {
		return nil, fmt.Errorf("direct dial failed: %w", err)
	}
	return conn, nil
}

// dialTunneled establishes a tunneled SSH connection through a previous client
func dialTunneled(prevClient *ssh.Client, hostname string, config *ssh.ClientConfig) (*ssh.Client, error) {
	// Dial through the previous SSH connection
	conn, err := prevClient.Dial("tcp", hostname)
	if err != nil {
		return nil, fmt.Errorf("tunneled dial failed: %w", err)
	}

	// Create SSH connection over the tunneled connection
	ncc, chans, reqs, err := ssh.NewClientConn(conn, hostname, config)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("new client conn failed: %w", err)
	}

	client := ssh.NewClient(ncc, chans, reqs)
	return client, nil
}

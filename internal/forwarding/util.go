package forwarding

import (
	"context"
	"fmt"
	"io"
	"math/rand"
	"net"
	"sync"
	"time"

	"github.com/hallelujah-shih/ssh-multihop/internal/connection"
	"github.com/hallelujah-shih/ssh-multihop/internal/tunnel"
	"go.uber.org/zap"
	"golang.org/x/crypto/ssh"
)

// CleanupFunc is a function that cleans up resources
type CleanupFunc func()

// RandomHealthCheckInterval generates a random health check interval between 15-30 seconds
// This prevents "thundering herd" problem where all forwards check health simultaneously
func RandomHealthCheckInterval() time.Duration {
	// Random interval between 15 and 30 seconds
	minSeconds := 15
	maxSeconds := 30
	randomSeconds := minSeconds + rand.Intn(maxSeconds-minSeconds+1)
	return time.Duration(randomSeconds) * time.Second
}

// establishSSHConnection establishes SSH connections through a hop chain
//
// This is a common utility used by all Forward types to establish
// the SSH client needed for port forwarding.
//
// Returns the final SSH client in the chain and a cleanup function.
func establishSSHConnection(hopChain []*tunnel.HopConfig) (*ssh.Client, CleanupFunc, error) {
	// Use simplified connection establishment (no ManagedSSHClient abstraction)
	client, cleanup, err := connection.EstablishSSHChain(hopChain)
	if err != nil {
		return nil, nil, err
	}

	// Wrap connection.CleanupFunc to forwarding.CleanupFunc
	wrappedCleanup := func() {
		cleanup()
	}

	return client, wrappedCleanup, nil
}

// acceptConnections accepts incoming connections on a listener
//
// This is a common utility for LocalForward to accept connections
// and send them through a channel for handling.
//
// The context can be used to cancel the accept loop.
// Supports both TCP and Unix Domain Socket listeners.
func acceptConnections(ctx context.Context, listener net.Listener, connCh chan<- net.Conn) error {
	// Try to set up accept deadline for TCP listeners
	tcpListener, ok := listener.(*net.TCPListener)
	if !ok {
		// For non-TCP listeners (e.g., Unix Domain Socket), use goroutine approach
		return acceptConnectionsGeneric(ctx, listener, connCh)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		default:
			// Set accept deadline to allow checking context
			if err := tcpListener.SetDeadline(time.Now().Add(1 * time.Second)); err != nil {
				return fmt.Errorf("failed to set deadline: %w", err)
			}

			conn, err := listener.Accept()
			if err != nil {
				// Timeout is expected (due to deadline)
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					continue
				}
				// Real error or closed
				return err
			}

			// Send connection to channel (non-blocking)
			select {
			case connCh <- conn:
			default:
				// Channel full or closed, close the connection
				_ = conn.Close()
				zap.L().Warn("Connection dropped, channel full")
			}
		}
	}
}

// acceptConnectionsGeneric accepts connections for listeners that don't support deadlines (e.g., Unix sockets)
func acceptConnectionsGeneric(ctx context.Context, listener net.Listener, connCh chan<- net.Conn) error {
	// Use goroutine to handle context cancellation
	acceptDone := make(chan error, 1)

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				acceptDone <- err
				return
			}

			// Send connection to channel (non-blocking)
			select {
			case connCh <- conn:
			case <-ctx.Done():
				_ = conn.Close()
				return
			default:
				// Channel full or closed, close the connection
				_ = conn.Close()
				zap.L().Warn("Connection dropped, channel full")
			}
		}
	}()

	// Wait for context cancellation or accept error
	select {
	case <-ctx.Done():
		// Context cancelled, close listener to stop accept goroutine
		_ = listener.Close()
		return ctx.Err()
	case err := <-acceptDone:
		// Accept error (listener closed or real error)
		if err.Error() != "use of closed network connection" {
			return err
		}
		return nil
	}
}

// bidirectionalCopy copies data bidirectionally between two connections
//
// This is a common utility for all Forward types to perform data forwarding.
//
// Returns when both copy operations are complete or an error occurs.
func bidirectionalCopy(conn1, conn2 net.Conn) error {
	var wg sync.WaitGroup
	errCh := make(chan error, 2)

	// Copy conn1 -> conn2
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err := io.Copy(conn2, conn1)
		if err != nil {
			errCh <- err
		}
	}()

	// Copy conn2 -> conn1
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err := io.Copy(conn1, conn2)
		if err != nil {
			errCh <- err
		}
	}()

	// Wait for both copies to complete
	wg.Wait()
	close(errCh)

	// Return first error if any
	for err := range errCh {
		if err != nil && err != io.EOF {
			return err
		}
	}

	return nil
}

// copyData copies data from src to dst with buffering
//
// This is a lower-level utility that provides more control over
// the copy operation, including buffering and error handling.
func copyData(dst net.Conn, src net.Conn) (int64, error) {
	buf := make([]byte, 32*1024) // 32KB buffer
	var written int64

	for {
		nr, err := src.Read(buf)
		if nr > 0 {
			nw, err := dst.Write(buf[0:nr])
			if nw > 0 {
				written += int64(nw)
			}
			if err != nil {
				return written, err
			}
			if nr != nw {
				return written, fmt.Errorf("short write")
			}
		}
		if err != nil {
			if err.Error() == "EOF" {
				return written, nil
			}
			return written, err
		}
	}
}

// waitForHealthCheck waits for a forward to become healthy
//
// This is used by StartAndWait to poll the status of a forward
// until it reaches Running state or times out.
func waitForHealthCheck(ctx context.Context, forward Forward, timeout time.Duration) error {
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	consecutiveRunningChecks := 0

	for {
		select {
		case <-timeoutCtx.Done():
			return fmt.Errorf("timeout waiting for forward %s to establish", forward.String())

		case <-ticker.C:
			status := forward.Status()
			if status == StatusRunning {
				consecutiveRunningChecks++
				// Require 3 consecutive running checks (300ms) to ensure stability
				if consecutiveRunningChecks >= 3 {
					return nil
				}
			} else {
				// StatusStopped or StatusError - reset counter
				consecutiveRunningChecks = 0
			}
		}
	}
}

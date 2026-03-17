package forwarding

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/hallelujah-shih/ssh-multihop/internal/connection"
	"github.com/hallelujah-shih/ssh-multihop/internal/tunnel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLocalListenToRemote_BasicLifecycle tests the basic lifecycle of a forward
func TestLocalListenToRemote_BasicLifecycle(t *testing.T) {
	// Find free port for testing
	port, err := findFreePort()
	require.NoError(t, err)
	bindAddr := fmt.Sprintf("127.0.0.1:%d", port)

	// Create test database
	testDB, err := createTestDB()
	require.NoError(t, err)
	defer func() {
		if err := testDB.Close(); err != nil {
			t.Logf("Failed to close test database: %v", err)
		}
	}()

	// Create forward with invalid SSH config (will fail to connect, but that's OK)
	forwardID := "test-forward-1"
	hopChain := []*tunnel.HopConfig{
		{
			Host:         "testhost",
			HostName:     "invalid-host-that-does-not-exist.example.com",
			Port:         22,
			User:         "testuser",
			IdentityFile: "/nonexistent/key",
		},
	}

	pool := connection.NewConnectionManager(connection.DefaultConfig(), nil)
	defer pool.Close()

	lf := NewLocalListenToRemote(bindAddr, "127.0.0.1:9999", forwardID, testDB, pool, hopChain)

	// Test initial status
	assert.Equal(t, StatusStopped, lf.Status())
	assert.Equal(t, "local_listen_to_remote", lf.Type())
	assert.Contains(t, lf.String(), bindAddr)

	// Test that start fails (invalid SSH config)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	startErr := lf.Start(ctx)
	assert.Error(t, startErr, "Start should fail with invalid SSH config")

	// Status should be error after failed start
	assert.Eventually(t, func() bool {
		return lf.Status() == StatusError
	}, 2*time.Second, 100*time.Millisecond, "Forward should be in error state after failed start")

	// Verify database was updated with error status
	status, err := testDB.GetStatus(forwardID)
	require.NoError(t, err, "Should be able to retrieve status from database")
	assert.Equal(t, "error", status.Status, "Database status should be error")
	assert.NotEmpty(t, status.ErrorMessage, "Error message should be set in database")

	// Test stop (should be safe to call even after error)
	stopErr := lf.Stop()
	assert.NoError(t, stopErr, "Stop should not return error even after failed start")
}

// TestLocalListenToRemote_StatusTransitions tests status transitions
func TestLocalListenToRemote_StatusTransitions(t *testing.T) {
	port, err := findFreePort()
	require.NoError(t, err)
	bindAddr := fmt.Sprintf("127.0.0.1:%d", port)

	testDB, err := createTestDB()
	require.NoError(t, err)
	defer func() {
		if err := testDB.Close(); err != nil {
			t.Logf("Failed to close test database: %v", err)
		}
	}()

	forwardID := "test-forward-transitions"
	hopChain := []*tunnel.HopConfig{
		{
			Host:         "testhost",
			HostName:     "invalid.example.com",
			Port:         22,
			User:         "testuser",
			IdentityFile: "/nonexistent/key",
		},
	}

	pool := connection.NewConnectionManager(connection.DefaultConfig(), nil)
	defer pool.Close()

	lf := NewLocalListenToRemote(bindAddr, "127.0.0.1:9999", forwardID, testDB, pool, hopChain)

	// Initial state: Stopped
	assert.Equal(t, StatusStopped, lf.Status())

	// Attempt to start (will fail, but transitions through statuses)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	startErr := lf.Start(ctx)

	// After failed start, should be in error state
	assert.Error(t, startErr)
	assert.Eventually(t, func() bool {
		return lf.Status() == StatusError
	}, 2*time.Second, 100*time.Millisecond)

	// Stop should transition to Stopped
	stopErr := lf.Stop()
	assert.NoError(t, stopErr)
	assert.Equal(t, StatusStopped, lf.Status())
}

// TestLocalListenToRemote_String tests string representation
func TestLocalListenToRemote_String(t *testing.T) {
	testDB, err := createTestDB()
	require.NoError(t, err)
	defer func() {
		if err := testDB.Close(); err != nil {
			t.Logf("Failed to close test database: %v", err)
		}
	}()

	pool := connection.NewConnectionManager(connection.DefaultConfig(), nil)
	defer pool.Close()

	lf := NewLocalListenToRemote(
		"127.0.0.1:8888",
		"192.168.1.100:9999",
		"test-id",
		testDB,
		pool,
		[]*tunnel.HopConfig{},
	)

	str := lf.String()
	assert.Contains(t, str, "LocalListenToRemote")
	assert.Contains(t, str, "127.0.0.1:8888")
	assert.Contains(t, str, "192.168.1.100:9999")
}

// TestLocalListenToRemote_Type tests forward type
func TestLocalListenToRemote_Type(t *testing.T) {
	testDB, err := createTestDB()
	require.NoError(t, err)
	defer func() {
		if err := testDB.Close(); err != nil {
			t.Logf("Failed to close test database: %v", err)
		}
	}()

	pool := connection.NewConnectionManager(connection.DefaultConfig(), nil)
	defer pool.Close()

	lf := NewLocalListenToRemote(
		"127.0.0.1:8888",
		"192.168.1.100:9999",
		"test-id",
		testDB,
		pool,
		[]*tunnel.HopConfig{},
	)

	assert.Equal(t, "local_listen_to_remote", lf.Type())
}

// TestLocalListenToRemote_HealthCheckWhenStopped tests health check when stopped
func TestLocalListenToRemote_HealthCheckWhenStopped(t *testing.T) {
	testDB, err := createTestDB()
	require.NoError(t, err)
	defer func() {
		if err := testDB.Close(); err != nil {
			t.Logf("Failed to close test database: %v", err)
		}
	}()

	pool := connection.NewConnectionManager(connection.DefaultConfig(), nil)
	defer pool.Close()

	lf := NewLocalListenToRemote(
		"127.0.0.1:8888",
		"192.168.1.100:9999",
		"test-id",
		testDB,
		pool,
		[]*tunnel.HopConfig{},
	)

	// Health check should fail when not running
	err = lf.HealthCheck()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not running")
}

// TestLocalListenToRemote_ConcurrentStop tests concurrent stop calls
func TestLocalListenToRemote_ConcurrentStop(t *testing.T) {
	port, err := findFreePort()
	require.NoError(t, err)
	bindAddr := fmt.Sprintf("127.0.0.1:%d", port)

	testDB, err := createTestDB()
	require.NoError(t, err)
	defer func() {
		if err := testDB.Close(); err != nil {
			t.Logf("Failed to close test database: %v", err)
		}
	}()

	forwardID := "test-concurrent-stop"
	hopChain := []*tunnel.HopConfig{
		{
			Host:         "testhost",
			HostName:     "invalid.example.com",
			Port:         22,
			User:         "testuser",
			IdentityFile: "/nonexistent/key",
		},
	}

	pool := connection.NewConnectionManager(connection.DefaultConfig(), nil)
	defer pool.Close()

	lf := NewLocalListenToRemote(bindAddr, "127.0.0.1:9999", forwardID, testDB, pool, hopChain)

	// Start (will fail)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_ = lf.Start(ctx)

	// Wait for error state
	assert.Eventually(t, func() bool {
		return lf.Status() == StatusError
	}, 2*time.Second, 100*time.Millisecond)

	// Call Stop multiple times concurrently
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			_ = lf.Stop()
			done <- true
		}()
	}

	// All stops should complete without deadlock
	for i := 0; i < 10; i++ {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("Timeout waiting for Stop() to complete")
		}
	}

	// Status should be stopped
	assert.Equal(t, StatusStopped, lf.Status())
}

// TestLocalListenToRemote_DatabaseStatusUpdate tests database status updates
func TestLocalListenToRemote_DatabaseStatusUpdate(t *testing.T) {
	port, err := findFreePort()
	require.NoError(t, err)
	bindAddr := fmt.Sprintf("127.0.0.1:%d", port)

	testDB, err := createTestDB()
	require.NoError(t, err)
	defer func() {
		if err := testDB.Close(); err != nil {
			t.Logf("Failed to close test database: %v", err)
		}
	}()

	forwardID := "test-db-status"
	hopChain := []*tunnel.HopConfig{
		{
			Host:         "testhost",
			HostName:     "invalid.example.com",
			Port:         22,
			User:         "testuser",
			IdentityFile: "/nonexistent/key",
		},
	}

	pool := connection.NewConnectionManager(connection.DefaultConfig(), nil)
	defer pool.Close()

	lf := NewLocalListenToRemote(bindAddr, "127.0.0.1:9999", forwardID, testDB, pool, hopChain)

	// Start (will fail and update database)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	startErr := lf.Start(ctx)
	assert.Error(t, startErr)

	// Verify database was updated
	assert.Eventually(t, func() bool {
		status, err := testDB.GetStatus(forwardID)
		if err != nil {
			return false
		}
		return status.Status == "error" && status.ErrorMessage != ""
	}, 2*time.Second, 100*time.Millisecond, "Database should contain error status")

	// Get final status
	status, err := testDB.GetStatus(forwardID)
	require.NoError(t, err)
	assert.Equal(t, "error", status.Status)
	assert.NotEmpty(t, status.ErrorMessage)
	assert.NotZero(t, status.LastHeartbeat)
}

// TestLocalListenToRemote_NilDatabase tests behavior with nil database
func TestLocalListenToRemote_NilDatabase(t *testing.T) {
	port, err := findFreePort()
	require.NoError(t, err)
	bindAddr := fmt.Sprintf("127.0.0.1:%d", port)

	// Create forward with nil database and nil pool
	pool := connection.NewConnectionManager(connection.DefaultConfig(), nil)
	defer pool.Close()

	lf := NewLocalListenToRemote(bindAddr, "127.0.0.1:9999", "test-nil-db", nil, pool, []*tunnel.HopConfig{
		{
			Host:         "testhost",
			HostName:     "invalid.example.com",
			Port:         22,
			User:         "testuser",
			IdentityFile: "/nonexistent/key",
		},
	})

	// Start should still fail gracefully
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	startErr := lf.Start(ctx)
	assert.Error(t, startErr)
	assert.Eventually(t, func() bool {
		return lf.Status() == StatusError
	}, 2*time.Second, 100*time.Millisecond)

	// Stop should work
	assert.NoError(t, lf.Stop())
}

// TestLocalListenToRemote_EmptyHopChain tests behavior with empty hop chain
func TestLocalListenToRemote_EmptyHopChain(t *testing.T) {
	port, err := findFreePort()
	require.NoError(t, err)
	bindAddr := fmt.Sprintf("127.0.0.1:%d", port)

	testDB, err := createTestDB()
	require.NoError(t, err)
	defer func() {
		if err := testDB.Close(); err != nil {
			t.Logf("Failed to close test database: %v", err)
		}
	}()

	// Create forward with empty hop chain
	pool := connection.NewConnectionManager(connection.DefaultConfig(), nil)
	defer pool.Close()

	lf := NewLocalListenToRemote(bindAddr, "127.0.0.1:9999", "test-empty-hop", testDB, pool, []*tunnel.HopConfig{})

	// Start should fail (no SSH config)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	startErr := lf.Start(ctx)
	assert.Error(t, startErr)
	assert.Eventually(t, func() bool {
		return lf.Status() == StatusError
	}, 2*time.Second, 100*time.Millisecond)
}

// TestLocalListenToRemote_CleanupOnFailedStart tests cleanup when Start() fails
// This verifies resources are cleaned up properly on failures like port conflicts
func TestLocalListenToRemote_CleanupOnFailedStart(t *testing.T) {
	// Find free port for testing
	port, err := findFreePort()
	require.NoError(t, err)
	bindAddr := fmt.Sprintf("127.0.0.1:%d", port)

	testDB, err := createTestDB()
	require.NoError(t, err)
	defer func() {
		if err := testDB.Close(); err != nil {
			t.Logf("Failed to close test database: %v", err)
		}
	}()

	forwardID := "test-cleanup-failed-start"

	// Create a forward that will fail to connect (invalid SSH config)
	hopChain := []*tunnel.HopConfig{
		{
			Host:         "testhost",
			HostName:     "invalid-host-that-does-not-exist.example.com",
			Port:         22,
			User:         "testuser",
			IdentityFile: "/nonexistent/key",
		},
	}

	pool := connection.NewConnectionManager(connection.DefaultConfig(), nil)
	defer pool.Close()

	lf := NewLocalListenToRemote(bindAddr, "127.0.0.1:9999", forwardID, testDB, pool, hopChain)

	// Attempt to start (will fail during SSH connection)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	startErr := lf.Start(ctx)
	assert.Error(t, startErr, "Start should fail with invalid SSH config")

	// Wait for error state to be set
	assert.Eventually(t, func() bool {
		return lf.Status() == StatusError
	}, 2*time.Second, 100*time.Millisecond, "Forward should be in error state after failed start")

	// Verify database was updated with error status
	status, err := testDB.GetStatus(forwardID)
	require.NoError(t, err, "Should be able to retrieve status from database")
	assert.Equal(t, "error", status.Status, "Database status should be error")
	assert.NotEmpty(t, status.ErrorMessage, "Error message should be set in database")

	// Test that we can immediately reuse the port (proves listener was cleaned up)
	// Create a new forward on the same port
	pool2 := connection.NewConnectionManager(connection.DefaultConfig(), nil)
	defer pool2.Close()

	lf2 := NewLocalListenToRemote(bindAddr, "127.0.0.1:9999", "test-cleanup-reuse-port", testDB, pool2, hopChain)

	// This should not fail with "address already in use"
	// It will fail for SSH connection, but not for port conflict
	ctx2, cancel2 := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel2()

	startErr2 := lf2.Start(ctx2)
	// The start should fail due to SSH connection, not port binding
	if startErr2 != nil {
		assert.NotContains(t, startErr2.Error(), "address already in use",
			"Port should be available after cleanup")
		assert.NotContains(t, startErr2.Error(), "bind: address already in use",
			"Port should be available after cleanup")
	}

	// Clean up second forward
	_ = lf2.Stop()
}

// TestLocalListenToRemote_StopIdempotent tests that calling Stop() multiple times
// doesn't panic or hang. This verifies the cleanupOnce pattern works correctly.
func TestLocalListenToRemote_StopIdempotent(t *testing.T) {
	port, err := findFreePort()
	require.NoError(t, err)
	bindAddr := fmt.Sprintf("127.0.0.1:%d", port)

	testDB, err := createTestDB()
	require.NoError(t, err)
	defer func() {
		if err := testDB.Close(); err != nil {
			t.Logf("Failed to close test database: %v", err)
		}
	}()

	forwardID := "test-stop-idempotent"

	// Create a forward that will fail (invalid SSH config)
	hopChain := []*tunnel.HopConfig{
		{
			Host:         "testhost",
			HostName:     "invalid.example.com",
			Port:         22,
			User:         "testuser",
			IdentityFile: "/nonexistent/key",
		},
	}

	pool := connection.NewConnectionManager(connection.DefaultConfig(), nil)
	defer pool.Close()

	lf := NewLocalListenToRemote(bindAddr, "127.0.0.1:9999", forwardID, testDB, pool, hopChain)

	// Start (will create listener successfully, connection handling happens later)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_ = lf.Start(ctx)

	// Note: With connection pooling, the forward starts successfully even with invalid hop config.
	// The pool.Acquire() is called later in handleConnection(), not during Start().
	// So the forward will be in Running status, not Error status.
	// Verify forward is running
	assert.Equal(t, StatusRunning, lf.Status(), "Forward should be in running state")

	// Call Stop() multiple times - should not panic or hang
	// This verifies cleanupOnce ensures cleanup only runs once
	for i := 0; i < 5; i++ {
		stopErr := lf.Stop()
		assert.NoError(t, stopErr, "Stop() should not error on call %d", i+1)
		assert.Equal(t, StatusStopped, lf.Status(), "Status should be stopped after call %d", i+1)
	}

	// Verify no goroutines are leaked by checking we can create a new forward on same port
	pool2 := connection.NewConnectionManager(connection.DefaultConfig(), nil)
	defer pool2.Close()

	lf2 := NewLocalListenToRemote(bindAddr, "127.0.0.1:9999", "test-idempotent-reuse", testDB, pool2, hopChain)

	ctx2, cancel2 := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel2()

	// Should not fail with port conflict
	startErr2 := lf2.Start(ctx2)
	if startErr2 != nil {
		assert.NotContains(t, startErr2.Error(), "address already in use",
			"Port should be available after multiple Stop() calls")
	}

	_ = lf2.Stop()
}

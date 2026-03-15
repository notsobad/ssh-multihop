package connection

import (
	"context"
	"fmt"
	"sync"

	agentpkg "github.com/hallelujah-shih/ssh-multihop/internal/pkg/agent"
	"go.uber.org/zap"
	"golang.org/x/crypto/ssh"
	sshagent "golang.org/x/crypto/ssh/agent"
)

// BuiltInAgent manages a pure Go SSH agent for the application.
// It runs entirely in-memory without external processes, making it
// suitable for setuid/setgid scenarios.
type BuiltInAgent struct {
	mu           sync.Mutex
	goAgent      *agentpkg.GoAgent
	initialized  bool
	ctx          context.Context
	cancel       context.CancelFunc
	shutdownOnce sync.Once
}

// globalBuiltInAgent is the singleton instance
var globalBuiltInAgent *BuiltInAgent
var globalBuiltInAgentOnce sync.Once

// GetBuiltInAgent returns the singleton built-in agent instance,
// initializing it on first use.
func GetBuiltInAgent() (*BuiltInAgent, error) {
	var initErr error
	globalBuiltInAgentOnce.Do(func() {
		globalBuiltInAgent, initErr = newBuiltInAgent()
	})
	return globalBuiltInAgent, initErr
}

// newBuiltInAgent creates and initializes a built-in agent.
func newBuiltInAgent() (*BuiltInAgent, error) {
	ctx, cancel := context.WithCancel(context.Background())

	a := &BuiltInAgent{
		ctx:    ctx,
		cancel: cancel,
	}

	if err := a.init(); err != nil {
		return nil, err
	}

	return a, nil
}

// init initializes the built-in agent.
func (a *BuiltInAgent) init() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Create pure Go agent
	goAgent, err := agentpkg.NewGoAgent()
	if err != nil {
		return fmt.Errorf("failed to create Go agent: %w", err)
	}

	// Initialize: load keys and start socket server
	if err := goAgent.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize Go agent: %w", err)
	}

	a.goAgent = goAgent
	a.initialized = true

	userCtx := goAgent.GetUserContext()
	zap.L().Info("Pure Go SSH agent initialized",
		zap.String("user", userCtx.String()),
		zap.Int("keys_loaded", goAgent.GetKeyCount()),
		zap.String("socket", goAgent.GetSocketPath()),
		zap.Bool("setuid_mode", goAgent.IsSetUID()))

	return nil
}

// Stop stops the built-in agent and cleans up resources.
func (a *BuiltInAgent) Stop() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	var err error
	a.shutdownOnce.Do(func() {
		if !a.initialized {
			return
		}

		if a.goAgent != nil {
			if stopErr := a.goAgent.Stop(); stopErr != nil {
				err = stopErr
			}
		}

		a.initialized = false
		zap.L().Info("Stopped pure Go SSH agent")
	})

	return err
}

// GetSigners returns the signers from the agent.
func (a *BuiltInAgent) GetSigners() ([]ssh.Signer, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.initialized {
		return nil, fmt.Errorf("agent not initialized")
	}

	// Get the underlying agent
	ag := a.goAgent.GetAgent()
	return ag.Signers()
}

// IsAvailable returns true if the agent is available and has keys.
func (a *BuiltInAgent) IsAvailable() bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.initialized {
		return false
	}

	return a.goAgent.IsAvailable()
}

// GetSocketPath returns the agent socket path.
func (a *BuiltInAgent) GetSocketPath() string {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.goAgent != nil {
		return a.goAgent.GetSocketPath()
	}
	return ""
}

// GetKeyCount returns the number of keys loaded.
func (a *BuiltInAgent) GetKeyCount() int {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.goAgent != nil {
		return a.goAgent.GetKeyCount()
	}
	return 0
}

// GetAgent returns the underlying agent for advanced usage.
func (a *BuiltInAgent) GetAgent() sshagent.Agent {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.goAgent != nil {
		return a.goAgent.GetAgent()
	}
	return nil
}

// CleanupOrphanedAgents is a no-op for pure Go agent.
// The old process-based agent needed this, but the pure Go agent
// doesn't leave orphaned processes.
func CleanupOrphanedAgents() error {
	// No-op for pure Go agent
	return nil
}

package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/hallelujah-shih/ssh-multihop/internal/api"
	"github.com/hallelujah-shih/ssh-multihop/internal/db"
	"github.com/hallelujah-shih/ssh-multihop/internal/pkg/connection"
	"github.com/hallelujah-shih/ssh-multihop/internal/pkg/utils"
	"github.com/hallelujah-shih/ssh-multihop/internal/service"
	"github.com/urfave/cli/v2"
	"go.uber.org/zap"
)

func init() {
	logger, _ := zap.NewDevelopment()
	zap.ReplaceGlobals(logger)
}

var daemonCommand = &cli.Command{
	Name:  "daemon",
	Usage: "Start the SSH multi-hop forwarding daemon",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:  "db-path",
			Usage: "Path to SQLite database (default: ~/.ssh-multihop/ssh-multihop-fwd.db)",
		},
		&cli.StringFlag{
			Name:  "host",
			Usage: "API server host",
			Value: "127.0.0.1",
		},
		&cli.IntFlag{
			Name:  "port",
			Usage: "API server port",
			Value: 8080,
		},
	},
	Action: func(c *cli.Context) error {
		return runDaemon(c)
	},
}

func runDaemon(c *cli.Context) error {
	// Get configuration
	dbPath := c.String("db-path")
	host := c.String("host")
	port := c.Int("port")

	// Set default db path if not specified
	// Use utils.UserHomeDir() for setuid/setgid compatibility
	if dbPath == "" {
		homeDir, err := utils.UserHomeDir()
		if err != nil || homeDir == "" {
			return fmt.Errorf("failed to determine home directory: %w", err)
		}
		dbPath = filepath.Join(homeDir, ".ssh-multihop", "ssh-multihop-fwd.db")
	}

	// Ensure database directory exists
	dbDir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return fmt.Errorf("failed to create database directory: %w", err)
	}

	zap.L().Info("Starting SSH multi-hop forwarding daemon",
		zap.String("db_path", dbPath),
		zap.String("api_addr", fmt.Sprintf("%s:%d", host, port)))

	// Clean up any orphaned ssh-agent processes from previous crashes
	if err := connection.CleanupOrphanedAgents(); err != nil {
		zap.L().Warn("Failed to clean up orphaned SSH agents",
			zap.Error(err))
		// Don't fail - just log warning
	}

	// Initialize built-in SSH agent early, before any SSH connections
	// This ensures SSH_AUTH_SOCK is available for all connections
	if _, err := connection.GetBuiltInAgent(); err != nil {
		zap.L().Warn("Failed to initialize built-in SSH agent",
			zap.Error(err))
		// Continue anyway - might be able to use external agent or keys
	}

	// Initialize database
	database, err := db.New(db.Config{Path: dbPath})
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer database.Close()

	// Initialize service
	svc := service.New(database)

	// Start service (load and start all forwards)
	if err := svc.Start(); err != nil {
		return fmt.Errorf("failed to start service: %w", err)
	}
	defer svc.Stop()

	// Initialize API server
	server := api.NewServer(api.Config{
		Host: host,
		Port: port,
	}, svc)

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Setup signal handling
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	// Start server in goroutine
	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Start(ctx)
	}()

	// Wait for signal or error
	select {
	case sig := <-sigCh:
		zap.L().Info("Received signal, shutting down", zap.String("signal", sig.String()))
		cancel()
		err := <-errCh

		// Clean up built-in SSH agent on graceful shutdown
		if agent, agentErr := connection.GetBuiltInAgent(); agentErr == nil {
			if stopErr := agent.Stop(); stopErr != nil {
				zap.L().Warn("Failed to stop built-in SSH agent",
					zap.Error(stopErr))
			}
		}

		return err
	case err := <-errCh:
		if err != nil {
			zap.L().Error("Server error", zap.Error(err))
			// Still try to cleanup on error
			if agent, agentErr := connection.GetBuiltInAgent(); agentErr == nil {
				_ = agent.Stop()
			}
			return err
		}
	}

	return nil
}

# Test Scripts

This directory contains integration test scripts for verifying SSH multi-hop functionality.

## Prerequisites

- SSH multihop daemon running: `./ssh-multihop daemon --port 8080`
- SSH config with test hosts configured
- Required Go build tags for integration tests

## Available Scripts

### Scenario Tests
- **`test-7-scenarios.sh`** - Comprehensive 7-scenario testing
  - Tests all forward types
  - Validates error handling
  - Run time: ~5 minutes

### API Tests
- **`test-api.sh`** - REST API endpoint testing
  - Create, list, delete forwards
  - Status endpoint validation
  - Run time: ~2 minutes

### Daemon Tests
- **`test-daemon.sh`** - Daemon mode functionality
  - Startup and shutdown
  - Signal handling
  - Run time: ~3 minutes

### Architecture Tests
- **`test-simplified-architecture.sh`** - Architecture verification
  - Fail-fast behavior
  - Service-layer recovery
  - Run time: ~4 minutes

### Graceful Shutdown Tests
- **`test-graceful-shutdown.sh`** - Ctrl+C handling
  - Context cancellation
  - Resource cleanup
  - Run time: ~2 minutes

## Running Tests

### Run all tests
```bash
cd docs/scripts
./test-7-scenarios.sh
```

### Run specific test
```bash
cd docs/scripts
./test-api.sh
```

### Run with verbose output
```bash
bash -x ./test-daemon.sh
```

## Helper Scripts

Three utility scripts for safe port management:

- **`check-port.sh`** - Check what's using a port (safe inspection, no killing)
  - Usage: `./check-port.sh [port]`
  - Exit codes: 0=available, 2=ssh-multihop, 3=other process

- **`stop-daemon.sh`** - Safely stop ssh-multihop daemon with confirmation
  - Usage: `./stop-daemon.sh`
  - Prompts before stopping, graceful shutdown first

- **`find-available-port.sh`** - Find an available port automatically
  - Usage: `./find-available-port.sh [start_port]`
  - Scans from start_port to start_port+1000

These scripts prevent accidental termination of important services.

## Writing New Tests

Follow this template:
```bash
#!/bin/bash
# Test: <description>
# Prerequisites: <what needs to be running>
# Expected: <what should happen>

set -e

# Setup
BASE_URL="http://localhost:8080/api/v1"

# Test steps
echo "Test: <step description>"
# ... test code ...

# Verify
if [ condition ]; then
    echo "✓ PASS"
else
    echo "✗ FAIL"
    exit 1
fi
```

## Troubleshooting

### Port already in use

**Step 1: Check if ssh-multihop is running**
```bash
# Check for ssh-multihop processes
ps aux | grep ssh-multihop | grep -v grep
```

**Step 2: If ssh-multihop is running, stop it safely**
```bash
# Find the process
SSH_MULTIHOP_PID=$(pgrep -f "ssh-multihop daemon")

# If found, stop gracefully
if [ -n "$SSH_MULTIHOP_PID" ]; then
    echo "Stopping ssh-multihop daemon (PID: $SSH_MULTIHOP_PID)"
    kill -TERM $SSH_MULTIHOP_PID  # Graceful shutdown first
    sleep 2

    # If still running, force kill
    if ps -p $SSH_MULTIHOP_PID > /dev/null 2>&1; then
        echo "Force killing ssh-multihop daemon"
        kill -9 $SSH_MULTIHOP_PID
    fi
fi
```

**Step 3: If port is occupied by other process, choose different port**
```bash
# Check what's using port 8080
lsof -i:8080

# If it's NOT ssh-multihop, DO NOT KILL IT!
# Instead, use a different port:
./ssh-multihop daemon --port 8081
```

**Step 4: Find an available port automatically**
```bash
# Find available port (this script finds one)
./find-available-port.sh
```

### Database locked
```bash
# Check if another daemon is running first
ps aux | grep ssh-multihop | grep -v grep

# If no daemon running, remove stale lock
rm -f ~/.ssh-multihop/ssh-multihop-fwd.db
```

### SSH connection fails
```bash
# Test SSH config
ssh -G vmr.u24

# Test connection directly
ssh vmr.u24 "echo 'connection works'"

# Check SSH key permissions
ls -la ~/.ssh/id_rsa*
```

## See Also
- [Architecture Documentation](../ARCHITECTURE.md)
- [API Reference](../api/REFERENCE.md)

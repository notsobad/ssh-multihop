# SSH Multi-Hop Port Forwarding Tool

A powerful SSH multi-hop port forwarding tool with unified CLI interface and daemon mode.

## Features

- **Multi-hop Tunneling**: Automatically parse OpenSSH config with ProxyJump support
- **Unified CLI**: Simple commands for host discovery and tunnel mapping
- **Daemon Mode**: Background service with REST API for persistent forwarding
- **Auto-Reconnection**: Automatic connection recovery with exponential backoff
- **Pure Go SSH Agent**: Built-in SSH agent (no external processes needed)
- **setuid/setgid Support**: Runs correctly with elevated privileges

## Quick Start

### Installation

```bash
# Build
make build

# Or install
make install
```

### Basic Usage

```bash
# List all hosts from SSH config
ssh-multihop list-hosts

# Create a port mapping
ssh-multihop map \
  --forward 127.0.0.1:8888@local \
  --to 127.0.0.1:8888@vmr.u24

# Start daemon
ssh-multihop daemon --port 8080
```

## Documentation

- **[SIMPLIFIED_ARCHITECTURE.md](SIMPLIFIED_ARCHITECTURE.md)** - System architecture and design principles
- **[docs/](docs/)** - Additional documentation (API reference, testing guides)

## Development

```bash
# Run tests
make test

# Run integration tests
go test ./... -tags=integration

# Build for all platforms
make build-all
```

## License

See LICENSE file for details.

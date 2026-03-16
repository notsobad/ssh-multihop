# Documentation

## User Guides

- **[README](../README.md)** - Project overview and quick start
- **[Architecture](../ARCHITECTURE.md)** - System architecture and design principles
- **[setuid/setgid Support](../SETUID_SUPPORT.md)** - Running with elevated privileges

## Developer Documentation

### API Reference
- **[API Reference](api/REFERENCE.md)** - REST API documentation
  - Address format and semantics
  - Forward types and validation rules
  - Example configurations for all scenarios

### Guides
- **[Documentation Standards](DOCUMENTATION_STANDARDS.md)** - How to write and format documentation
- **[Test Scripts](scripts/README.md)** - Testing guide and script usage

## Historical Documentation

- **[Archive](archive/)** - Historical implementation notes and refactor summaries

## Quick Links

### Forward Types
- `LocalListenToRemote` - SSH -L (local listen to remote service)
- `RemoteListenToLocal` - SSH -R (remote listen to local service)
- `RemoteListenToRemote` - Remote-to-remote bridging

### Key Components
- `ForwardService` - Lifecycle management and recovery
- `Forward interface` - Unified port forwarding API
- Health checking and graceful shutdown

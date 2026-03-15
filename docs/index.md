# Documentation

## Architecture

- **[Simplified Architecture](../SIMPLIFIED_ARCHITECTURE.md)** - Overall system architecture and design principles
  - Clear separation between Forward instances and ForwardService
  - Fail-fast error handling
  - Database-driven state management
  - Service-layer recovery logic

## API Reference

- **[New API Reference](api/NEW-API-REFERENCE.md)** - REST API documentation
  - Address format and semantics
  - Forward types and validation rules
  - Example configurations for all scenarios

## Project Structure

- **[Project Structure Review](PROJECT_STRUCTURE_REVIEW.md)** - Go best practices analysis
  - Current structure evaluation
  - Improvement recommendations (noted for future reference)
  - Package organization guidelines

## Scripts

Test scripts are available in [scripts/](scripts/):
- `test-7-scenarios.sh` - Comprehensive scenario testing
- `test-api.sh` - API endpoint testing
- `test-daemon.sh` - Daemon mode testing
- `test-simplified-architecture.sh` - Architecture verification

## Quick Links

- **Forward Types:**
  - `LocalListenToRemote` - SSH -L (local listen to remote service)
  - `RemoteListenToLocal` - SSH -R (remote listen to local service)
  - `RemoteListenToRemote` - Remote-to-remote bridging
  - `InlineForwardOrchestrator` - Composed forwarding using UDS bridge

- **Key Components:**
  - `ForwardService` - Lifecycle management and recovery
  - `StateManager` - Forward state machines
  - `Pool` - Worker pool for concurrent execution
  - `RecoveryManager` - Periodic recovery service

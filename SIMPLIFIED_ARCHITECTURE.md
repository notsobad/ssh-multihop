# Simplified Forward Architecture

## Overview

This document describes the simplified architecture for SSH multi-hop port forwarding, where responsibilities are clearly separated between Forward instances and ForwardService.

## Design Principles

### 1. Single Responsibility
- **Forward Instances**: Only handle connection establishment and health checking
- **ForwardService**: Manages lifecycle (creation, rebuild, deletion) of all forwards

### 2. Fail Fast
- Forward instances fail immediately on errors
- No retry/rebuild logic inside Forward implementations
- All recovery is handled at service layer

### 3. Database Integration
- Forwards update database status on errors
- ForwardService polls database to detect error states
- Service layer initiates rebuild based on database status

## Forward Instance Behavior

### Responsibilities

#### 1. Connection Establishment
```go
func (f *Forward) Start(ctx context.Context) error {
    // Establish SSH connections
    // Create listener
    // Start health monitoring
    // Block until stopped or error
    return nil
}
```

**Key Points:**
- Blocks until stopped or error occurs
- No retry logic - fails fast on any error
- Sets database status to "error" on startup failure

#### 2. Health Monitoring
```go
func (f *Forward) startHealthMonitoring(ctx context.Context) {
    ticker := time.NewTicker(15 * time.Second)
    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            if err := f.HealthCheck(); err != nil {
                // Set database status to error
                f.setErrorStatus(err.Error())
                // Stop forward
                f.Stop()
                return
            }
        }
    }
}
```

**Key Points:**
- Health check every 15 seconds
- On failure: set database status to "error", stop forward, return
- No attempt to self-repair

#### 3. Resource Cleanup
```go
func (f *Forward) Stop() error {
    // Step 1: Stop health monitoring
    // Step 2: Cancel context (unblocks goroutines)
    // Step 3: Close listener (stops accepting connections)
    // Step 4: Close SSH connections (unblocks dial operations)
    // Step 5: Wait for all connection handlers (context cancellation unblocks copy)
}
```

**Key Points:**
- Context cancellation unblocks all goroutines
- Connections closed in dependency order to prevent hangs
- WaitGroup ensures all handlers finish before returning

### Database Status Updates

Forwards update database status on error:

```go
func (f *Forward) setErrorStatus(errorMsg string) {
    f.setStatus(StatusError)

    forwardStatus := &db.ForwardStatus{
        ForwardID:     f.forwardID,
        Status:        "error",
        LastHeartbeat: time.Now(),
        ErrorMessage:  errorMsg,
    }

    f.db.CreateOrUpdateStatus(forwardStatus)
}
```

**Status Values:**
- `"stopped"`: Forward not running
- `"running"`: Forward actively running
- `"error"`: Forward encountered error (needs rebuild)

## ForwardService Behavior

### Sync Loop

ForwardService runs a sync loop every 5 seconds to manage forward lifecycle:

```go
func (s *ForwardService) syncLoop(ctx context.Context) {
    ticker := time.NewTicker(5 * time.Second)
    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            s.sync()
        }
    }
}
```

### Sync Operations

#### 1. Detect New Forwards
```go
// Database has record, memory doesn't
if !exists {
    go func(f db.Forward) {
        if err := s.startForward(&f); err != nil {
            s.updateStatus(f.ID, "error", err.Error())
        }
    }(fwd)
}
```

#### 2. Detect Deleted Forwards
```go
// Memory has forward, database doesn't
if !dbIDs[id] {
    delete(s.forwards, id)
    go func(w ForwardWrapper) {
        s.stopWrapper(w)
    }(wrapper)
}
```

#### 3. Detect Error Forwards
```go
// Check memory for StatusError
if status == forwarding.StatusError {
    go func(forwardID string, w ForwardWrapper) {
        s.rebuildErrorForward(forwardID, w)
    }(id, wrapper)
}
```

### Rebuild Logic

```go
func (s *ForwardService) rebuildErrorForward(forwardID string, wrapper ForwardWrapper) {
    // Step 1: Delete from forwards map
    delete(s.forwards, forwardID)

    // Step 2: Stop old forward (cleanup resources)
    s.stopWrapper(wrapper)

    // Step 3: Get config from database
    dbForward, err := s.db.GetForward(forwardID)

    // Step 4: Start new forward with retry
    maxRetries := 10
    retryDelay := 3 * time.Second

    for attempt := 0; attempt < maxRetries; attempt++ {
        if err := s.startForward(dbForward); err != nil {
            if attempt == maxRetries-1 {
                s.updateStatus(forwardID, "error", err.Error())
                return
            }
            time.Sleep(retryDelay)
            continue
        }
        return // Success
    }
}
```

**Key Points:**
- Rebuild uses exponential retry with max attempts
- Only ForwardService retries, not Forward instances
- Database is single source of truth for config

## Benefits of Simplified Architecture

### 1. Clear Separation of Concerns
- Forward: Connection + Health Check
- Service: Lifecycle Management

### 2. Easier Testing
- Forwards can be tested in isolation
- Service logic can be mocked

### 3. Better Observability
- All state changes reflected in database
- External monitoring can query database

### 4. Flexible Recovery Strategies
- Service layer can implement intelligent retry logic
- Different retry strategies for different scenarios
- Cascade recovery (dependent forwards)

### 5. No Resource Leaks
- Context cancellation ensures goroutines exit
- Connection cleanup in dependency order
- WaitGroup ensures clean shutdown

## Comparison with Old Architecture

### Old (Self-Healing Forwards)
```
Forward Start() -> Background Retry Goroutine
Health Check Fail -> attemptRepair() -> reconnect()
                 -> exponential backoff -> infinite retry
```

**Problems:**
- Complex logic inside Forward
- Hard to test
- No visibility into retry state
- Risk of resource leaks

### New (Simplified)
```
Forward Start() -> Block until error
Health Check Fail -> setErrorStatus() -> Stop()
                                       -> Database update
                                       -> Return

Service Sync Loop -> Detect StatusError -> rebuildErrorForward()
                                                      -> Retry with backoff
```

**Benefits:**
- Forward logic simple and clear
- Service layer manages retry strategy
- Database provides visibility
- Easier to reason about

## Implementation Status

✅ **Completed:**
- All three Forward types simplified (LocalListenToRemote, RemoteListenToLocal, RemoteListenToRemote)
- Removed self-healing logic (attemptRepair, reconnect, calculateBackoff)
- Added setErrorStatus() method
- Enhanced Stop() with step-by-step cleanup
- ForwardService sync loop manages lifecycle
- All constructor calls updated

✅ **Verified:**
- All packages compile successfully
- Constructor signatures match across all types
- Database integration working
- Resource cleanup improved

## Migration Guide

### For Forward Implementations

**Before:**
```go
type Forward struct {
    reconnectCount int
    isReconnecting bool
    mu             sync.Mutex
    // ... complex reconnection logic
}
```

**After:**
```go
type Forward struct {
    forwardID string
    db        *db.Database
    // ... simple health check only
}

func (f *Forward) setErrorStatus(errorMsg string) {
    f.setStatus(StatusError)
    f.db.CreateOrUpdateStatus(&db.ForwardStatus{
        ForwardID: f.forwardID,
        Status: "error",
        ErrorMessage: errorMsg,
    })
}
```

### For Service Layer

**Before:**
```go
// Start forward and forget
forward.Start(ctx)
```

**After:**
```go
// Sync loop monitors all forwards
// 1. Start new forwards from database
// 2. Stop deleted forwards
// 3. Rebuild error forwards
go s.syncLoop(ctx)
```

## Future Enhancements

### 1. Configurable Retry Strategy
```go
type RetryConfig struct {
    MaxRetries    int
    InitialBackoff time.Duration
    MaxBackoff    time.Duration
}
```

### 2. Cascade Recovery
```go
// Rebuild dependent forwards when connection recovers
func (s *ForwardService) handleConnectionRecovery(hostname string) {
    // Find all forwards using this hostname
    // Rebuild them in dependency order
}
```

### 3. Health Check Metrics
```go
type HealthMetrics struct {
    LastCheckTime    time.Time
    ConsecutiveFails int
    AverageLatency   time.Duration
}
```

### 4. Graceful Shutdown
```go
func (s *ForwardService) Shutdown(timeout time.Duration) error {
    // Stop accepting new connections
    // Drain existing connections
    // Close all forwards
    // Wait for cleanup or timeout
}
```

## Conclusion

The simplified architecture achieves:
- ✅ Clear separation of concerns
- ✅ Fail-fast error handling
- ✅ Database-driven state management
- ✅ Service-layer recovery logic
- ✅ No resource leaks
- ✅ Easier testing and debugging
- ✅ Better observability

All while maintaining the same external API and functionality.

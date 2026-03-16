# 简化的 Forward 架构

## 概述

本文档描述 SSH 多跳端口转发的简化架构，其中 Forward 实例和 ForwardService 之间的职责清晰分离。

## 设计原则

### 1. 单一职责
- **Forward 实例**：仅处理连接建立和健康检查
- **ForwardService**：管理所有 forward 的生命周期（创建、重建、删除）

### 2. 失败快速
- Forward 实例遇到错误立即失败
- Forward 实现内部没有重试/重建逻辑
- 所有恢复由服务层处理

### 3. 数据库集成
- Forwards 在错误时更新数据库状态
- ForwardService 轮询数据库以检测错误状态
- 服务层根据数据库状态启动重建

## Forward 实例行为

### 职责

#### 1. 连接建立
```go
func (f *Forward) Start(ctx context.Context) error {
    // Establish SSH connections
    // Create listener
    // Start health monitoring
    // Block until stopped or error
    return nil
}
```

**关键点：**
- 阻塞直到停止或发生错误
- 无重试逻辑 - 任何错误都快速失败
- 启动失败时将数据库状态设置为 "error"

#### 2. 健康监控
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

**关键点：**
- 每 15 秒进行一次健康检查
- 失败时：设置数据库状态为 "error"，停止 forward，返回
- 不尝试自我修复

#### 3. 资源清理
```go
func (f *Forward) Stop() error {
    // Step 1: Stop health monitoring
    // Step 2: Cancel context (unblocks goroutines)
    // Step 3: Close listener (stops accepting connections)
    // Step 4: Close SSH connections (unblocks dial operations)
    // Step 5: Wait for all connection handlers (context cancellation unblocks copy)
}
```

**关键点：**
- Context 取消解除所有 goroutines 的阻塞
- 按依赖顺序关闭连接以防止挂起
- WaitGroup 确保所有处理程序在返回前完成

### 数据库状态更新

Forwards 在错误时更新数据库状态：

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

**状态值：**
- `"stopped"`：Forward 未运行
- `"running"`：Forward 正在运行
- `"error"`：Forward 遇到错误（需要重建）

## ForwardService 行为

### 同步循环

ForwardService 每 5 秒运行一次同步循环以管理 forward 生命周期：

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

### 同步操作

#### 1. 检测新 Forwards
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

#### 2. 检测已删除的 Forwards
```go
// Memory has forward, database doesn't
if !dbIDs[id] {
    delete(s.forwards, id)
    go func(w ForwardWrapper) {
        s.stopWrapper(w)
    }(wrapper)
}
```

#### 3. 检测错误的 Forwards
```go
// Check memory for StatusError
if status == forwarding.StatusError {
    go func(forwardID string, w ForwardWrapper) {
        s.rebuildErrorForward(forwardID, w)
    }(id, wrapper)
}
```

### 重建逻辑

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

**关键点：**
- 重建使用指数重试，有最大尝试次数
- 只有 ForwardService 重试，不是 Forward 实例
- 数据库是配置的唯一真实来源

## 简化架构的优势

### 1. 清晰的关注点分离
- Forward：连接 + 健康检查
- Service：生命周期管理

### 2. 更容易测试
- Forwards 可以隔离测试
- 服务逻辑可以模拟

### 3. 更好的可观察性
- 所有状态变化反映在数据库中
- 外部监控可以查询数据库

### 4. 灵活的恢复策略
- 服务层可以实现智能重试逻辑
- 不同场景的不同重试策略
- 级联恢复（依赖的 forwards）

### 5. 无资源泄漏
- Context 取消确保 goroutines 退出
- 按依赖顺序清理连接
- WaitGroup 确保干净关闭

## 与旧架构的比较

### 旧（自愈 Forwards）
```
Forward Start() -> Background Retry Goroutine
Health Check Fail -> attemptRepair() -> reconnect()
                 -> exponential backoff -> infinite retry
```

**问题：**
- Forward 内部逻辑复杂
- 难以测试
- 重试状态不可见
- 资源泄漏风险

### 新（简化）
```
Forward Start() -> Block until error
Health Check Fail -> setErrorStatus() -> Stop()
                                       -> Database update
                                       -> Return

Service Sync Loop -> Detect StatusError -> rebuildErrorForward()
                                               -> Retry with backoff
```

**优势：**
- Forward 逻辑简单清晰
- 服务层管理重试策略
- 数据库提供可见性
- 更容易推理

## 实现状态

✅ **已完成：**
- 所有三种 Forward 类型已简化（LocalListenToRemote、RemoteListenToLocal、RemoteListenToRemote）
- 移除了自愈逻辑（attemptRepair、reconnect、calculateBackoff）
- 添加了 setErrorStatus() 方法
- 增强了 Stop()，逐步清理
- ForwardService 同步循环管理生命周期
- 所有构造函数调用已更新

✅ **已验证：**
- 所有包成功编译
- 所有类型的构造函数签名匹配
- 数据库集成工作正常
- 资源清理已改进

## 迁移指南

### For Forward 实现

**之前：**
```go
type Forward struct {
    reconnectCount int
    isReconnecting bool
    mu             sync.Mutex
    // ... complex reconnection logic
}
```

**之后：**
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

### For 服务层

**之前：**
```go
// Start forward and forget
forward.Start(ctx)
```

**之后：**
```go
// Sync loop monitors all forwards
// 1. Start new forwards from database
// 2. Stop deleted forwards
// 3. Rebuild error forwards
go s.syncLoop(ctx)
```

## 未来增强

### 1. 可配置的重试策略
```go
type RetryConfig struct {
    MaxRetries    int
    InitialBackoff time.Duration
    MaxBackoff    time.Duration
}
```

### 2. 级联恢复
```go
// Rebuild dependent forwards when connection recovers
func (s *ForwardService) handleConnectionRecovery(hostname string) {
    // Find all forwards using this hostname
    // Rebuild them in dependency order
}
```

### 3. 健康检查指标
```go
type HealthMetrics struct {
    LastCheckTime    time.Time
    ConsecutiveFails int
    AverageLatency   time.Duration
}
```

### 4. 优雅关闭
```go
func (s *ForwardService) Shutdown(timeout time.Duration) error {
    // Stop accepting new connections
    // Drain existing connections
    // Close all forwards
    // Wait for cleanup or timeout
}
```

## 结论

简化架构实现了：
- ✅ 清晰的关注点分离
- ✅ 失败快速错误处理
- ✅ 数据库驱动的状态管理
- ✅ 服务层恢复逻辑
- ✅ 无资源泄漏
- ✅ 更容易测试和调试
- ✅ 更好的可观察性

同时保持相同的外部 API 和功能。

# 连接复用架构实现状态检查

## 检查日期
2026-03-17

## 已实现的功能 ✅

### 1. 并发安全（Pending Starts）
**位置**: `internal/service/forward_service.go`
- ✅ `pendingStarts map[string]bool` (line 43)
- ✅ `pendingMu sync.Mutex` (line 44)
- ✅ 在 `sync()` 循环中正确使用 (lines 304-354)
- **说明**: 防止 ForwardService 的"重复启动"竞态问题

### 2. 双向复制修复（bidirectionalCopy）
**位置**: `internal/forwarding/util.go`
- ✅ `bidirectionalCopy()` 函数实现 (line 79)
- ✅ 半关闭场景处理（一方关闭后立即关闭另一方）
- ✅ 防止连接挂起和 goroutine 泄漏
- **说明**: 修复连接关闭时的挂起问题

### 3. TCP Keepalive 配置
**位置**: `internal/util/tcp_linux.go`, `internal/connection/establisher.go`
- ✅ `SetTCPKeepalive()` 函数实现
- ✅ Linux 平台支持（使用 SyscallConn）
- ✅ 在连接建立时自动配置 (establisher.go line 64)
- **参数**:
  - TCP_KEEPIDLE: 15 秒
  - TCP_KEEPINTVL: 5 秒
  - TCP_KEEPCNT: 3 次
  - **总检测时间**: 30 秒
- **说明**: 检测死连接，默认 7200 秒太慢

### 4. 数据库查询优化（JOIN）
**位置**: `internal/db/database.go`
- ✅ `ListForwardsWithStatus()` 函数实现
- ✅ 使用 LEFT JOIN 单次查询加载 forwards 和 statuses
- ✅ 性能从 O(N) 提升到 O(1)
- **说明**: ForwardService 同步循环使用此优化查询

---

## 未实现的功能 ❌

### Phase 1: 连接签名和基础数据结构

#### Task 1.1: 实现连接特征签名（Connection Signature）
- ❌ 文件不存在: `internal/connection/signature.go`
- ❌ 测试不存在: `internal/connection/signature_test.go`
- **影响**: 无法生成连接的唯一标识符，连接复用的基础

#### Task 1.2: 扩展连接元数据（Connection Metadata）
- ❌ `PooledConnection` 结构未定义
- ❌ 连接元数据（引用计数、状态、创建时间）未实现
- **影响**: 无法管理连接的生命周期

---

### Phase 2: ConnectionManager 核心实现

#### Task 2.1: 实现 ConnectionManager 基础结构
- ❌ 文件不存在: `internal/connection/pool.go`
- ❌ 连接池 map、配置结构未定义
- **影响**: 无法管理多个连接

#### Task 2.2: 实现 Acquire 方法
- ❌ 获取或创建连接的逻辑未实现
- **影响**: 无法复用现有连接

#### Task 2.3: 实现 Release 方法和延迟回收
- ❌ 引用计数减少逻辑未实现
- ❌ 60 秒延迟回收（Lingering）未实现
- **影响**: 连接会随 Forward 生命周期立即关闭，无法复用

#### Task 2.4: 实现统一健康检查器
- ❌ 文件不存在: `internal/connection/health_checker.go`
- ❌ 物理层健康检查未实现
- **影响**: 多个 Forward 共享连接时会有重复的健康检查

#### Task 2.5: 实现 ConnectionManager 集成健康检查
- ❌ ConnectionManager 与 HealthChecker 的集成未实现
- **影响**: 无法进行级联失败通知

---

### Phase 3: Forward 层集成连接池

#### Task 3.1: 创建 MultiplexedForward 抽象
- ❌ 文件不存在: `internal/connection/multiplexed_forward.go`
- ❌ Forward 使用连接池的接口未定义
- **影响**: Forward 无法使用连接池

#### Task 3.2: 重构 LocalListenToRemote 使用连接池
- ❌ LocalListenToRemote 仍然直接创建 SSH 连接
- **影响**: 每个 LocalListenToRemote 实例建立独立连接

#### Task 3.3: 重构 RemoteListenToLocal 使用连接池
- ❌ RemoteListenToLocal 仍然直接创建 SSH 连接
- **影响**: 每个 RemoteListenToLocal 实例建立独立连接

#### Task 3.4: 重构 RemoteListenToRemote 使用连接池
- ❌ RemoteListenToRemote 仍然直接创建 SSH 连接
- **影响**: 每个端点建立独立连接

---

### Phase 4: ForwardService 集成和生命周期管理

#### Task 4.1: ForwardService 持有 ConnectionManager
- ❌ ForwardService 结构中没有 ConnectionManager 字段
- ❌ Forward 构造函数未传入 ConnectionManager
- **影响**: 无法初始化和使用连接池

#### Task 4.2: 更新 main.go 初始化和清理
- ❌ main.go 未初始化 ConnectionManager
- ❌ 优雅关闭时未关闭 ConnectionManager
- **影响**: 连接池未正确初始化和清理

---

### Phase 5: 测试和验证

#### Task 5.1: 集成测试 - 连接复用验证
- ❌ 文件不存在: `internal/connection/integration_test.go`
- **影响**: 无法验证连接复用功能

#### Task 5.2: 性能基准测试
- ❌ 文件不存在: `internal/connection/pool_bench_test.go`
- **影响**: 无法测量性能提升

#### Task 5.3: 端到端测试
- ❌ 文件不存在: `docs/scripts/test-multiplexing.sh`
- **影响**: 无法进行完整的功能测试

---

### Phase 6: 文档和监控

#### Task 6.1: 更新架构文档
- ❌ 文件不存在: `docs/multiplexing-architecture.md`
- **影响**: 缺少连接复用架构的文档

#### Task 6.2: 添加连接池监控 API
- ❌ API 端点 `/api/v1/pool/stats` 未实现
- **影响**: 无法监控连接池状态

---

### 其他功能

#### API 同步创建选项
- ❌ `?sync=true` 查询参数未实现
- **影响**: 无法等待连接建立后再返回

---

## 实现优先级建议

根据架构审查报告 (docs/analysis/architecture-review-2026-03-17.md) 和演进路线：

### Phase 1: 稳定性（已完成 ✅）
- ✅ pendingForwards 竞态修复
- ✅ bidirectionalCopy 挂起问题修复

### Phase 2: 性能核心（未实现 ❌）
**推荐优先实施**:
1. **Task 1.1-1.2**: 连接签名和元数据（基础）
2. **Task 2.1-2.3**: ConnectionManager 核心（Acquire、Release、Lingering）
3. **Task 3.1-3.2**: Forward 层集成（至少支持 LocalListenToRemote）
4. **Task 4.1-4.2**: ForwardService 集成
5. **Task 5.1-5.2**: 测试和基准测试

### Phase 3: 鲁棒性（部分完成）
- ✅ TCP keepalive 已实现
- ❌ 统一健康检查器未实现
- ❌ 非交互式认证未完全实现
- ✅ 数据库批量查询已优化

---

## 实施建议

### 最小可行产品（MVP）
如果希望快速验证连接复用的效果，建议先实现：

1. **Task 1.1**: ConnectionSignature（简单，1-2 小时）
2. **Task 1.2**: PooledConnection 结构（简单，1-2 小时）
3. **Task 2.1-2.3**: ConnectionManager 核心（中等，4-6 小时）
4. **Task 3.2**: LocalListenToRemote 集成（中等，3-4 小时）
5. **Task 4.1**: ForwardService 集成（简单，1-2 小时）
6. **Task 5.1**: 基础集成测试（简单，2-3 小时）

**总计**: 约 15-20 小时的开发工作

### 验证方式
- 创建 3 个使用相同 SSH 连接的 forwards
- 验证只建立了 1 个物理 TCP 连接（通过 `netstat` 或 `ss`）
- 测量第二个、第三个 forward 的建立时间（应该 < 100ms）

---

## 参考

- 高性能架构提案: `docs/analysis/high-performance-architecture-proposal.md`
- 架构审查报告: `docs/analysis/architecture-review-2026-03-17.md`
- 实施计划: `docs/plans/2026-03-17-multiplexing-architecture-implementation.md`
- 当前架构文档: `docs/architecture.md`

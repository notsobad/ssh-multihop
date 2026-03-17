# 伪码计划更新索引

## 更新状态

### ✅ 已创建伪码版本的任务

以下任务的伪码版本已创建在 `/tmp/` 目录：

1. **Task 1.1: pendingStarts 机制** → 已在主计划中更新
2. **Task 1.2: bidirectionalCopy 改进** → 已在主计划中更新
3. **Task 1.3: SyscallConn TCP keepalive** → 已在主计划中更新
4. **Task 1.4: Database JOIN 优化** → `/tmp/task_1_4_pseudo.md`
5. **Task 1.5: sync=true API 选项** → `/tmp/task_1_5_pseudo.md`
6. **Phase 2: 安全加固** (3个任务) → `/tmp/phase_2_pseudo.md`

### 📋 当前主计划文件状态

主计划文件：`docs/plans/2026-03-17-architecture-improvements.md`

**内容**：
- ✅ Task 1.1-1.3: 使用伪码描述
- ⚠️ Task 1.4-1.5: 原始版本（包含具体代码示例）
- ✅ Phase 2: 原始版本（包含具体代码示例）
- ✅ Phase 3: 验证和文档

**原因**：备份恢复后，Task 1.4-1.5 的伪码版本未合并到主文件。

## 使用方法

### 选项 A：使用伪码模板直接实施

推荐使用已创建的伪码模板文件进行实施：

```bash
# 查看任务伪码
cat /tmp/task_1_4_pseudo.md      # Task 1.4: Database JOIN
cat /tmp/task_1_5_pseudo.md      # Task 1.5: sync API
cat /tmp/phase_2_pseudo.md       # Phase 2: 安全加固

# 实施时：
# 1. 阅读伪码模板了解目标
# 2. 查阅 implementation-notes.md 了解代码适配
# 3. 参考实际源代码进行实施
```

### 选项 B：将伪码版本合并到主计划

如果您希望主计划完全使用伪码，可以手动合并：

```bash
# 查看需要合并的内容
cat /tmp/task_1_4_pseudo.md
cat /tmp/task_1_5_pseudo.md
cat /tmp/phase_2_pseudo.md

# 然后编辑主计划文件，用伪码版本替换对应任务
vim docs/plans/2026-03-17-architecture-improvements.md
```

### 选项 C：保持现状（推荐）

保持当前状态：
- 主计划包含伪码和代码示例混合
- 伪码模板在 `/tmp/` 目录供参考
- 实施时结合两者使用

## 伪码模板文件位置

```bash
/tmp/task_1_4_pseudo.md      # Task 1.4 完整伪码
/tmp/task_1_5_pseudo.md      # Task 1.5 完整伪码
/tmp/phase_2_pseudo.md       # Phase 2 完整伪码（3个任务）
```

## 文件说明

### 主计划文档
- **路径**: `docs/plans/2026-03-17-architecture-improvements.md`
- **内容**: 实施计划（部分伪码，部分代码示例）
- **用途**: 总体规划和步骤参考

### 实施注意事项
- **路径**: `docs/plans/2026-03-17-implementation-notes.md`
- **内容**: 详细的代码适配指南和实际代码示例
- **用途**: 实施时的代码适配参考

### 伪码模板
- **路径**: `/tmp/task_*.md` 和 `/tmp/phase_*.md`
- **内容**: 纯伪码描述的任务
- **用途**: 伪码参考示例

## 推荐实施流程

1. **阅读主计划** (`2026-03-17-architecture-improvements.md`)
   - 了解所有任务和实施顺序

2. **选择要实施的任务**
   - 例如：Task 1.4 Database JOIN

3. **阅读对应伪码模板**
   ```bash
   cat /tmp/task_1_4_pseudo.md
   ```
   - 理解伪码描述的逻辑和步骤

4. **查阅实施注意事项**
   ```bash
   cat docs/plans/2026-03-17-implementation-notes.md
   ```
   - 了解实际代码结构和适配要求

5. **参考实际源代码**
   ```bash
   # 查看要修改的文件
   vim internal/db/database.go
   vim internal/service/forward_service.go
   ```

6. **实施并测试**
   - 按照步骤实施
   - 运行测试验证

7. **提交代码**
   - 使用建议的 commit 消息

## 任务伪码摘要

### Task 1.4: Database JOIN 优化
- **目标**: 将 O(N) 次独立查询优化为 1 次 LEFT JOIN 查询
- **关键点**:
  - 创建 `ForwardWithStatus` 结构体（不修改 Forward 模型）
  - 使用 LEFT JOIN 确保无状态的 forward 也能返回
  - 更新 sync() 方法使用 joined 结果
- **性能提升**: 100 forwards = 1 query vs 100 queries

### Task 1.5: sync=true API 选项
- **目标**: 添加同步等待连接的 API 选项
- **关键点**:
  - 在 CreateForwardRequest 添加 `Sync bool` 字段
  - 实现 waitForActiveStatus() 轮询函数
  - 30 秒超时保护
  - 返回最终状态而非 "pending"

### Task 2.1: 移除交互式认证
- **目标**: 守护进程模式禁止 stdin 交互
- **关键点**:
  - 检测守护进程模式（stdin 不是终端）
  - 移除 fmt.Scanln 交互提示
  - 添加预加载 passphrase 支持
  - 失败快速返回，不挂起

### Task 2.2: SSH Agent 自动检测
- **目标**: 自动从 SSH_AUTH_SOCK 继承 agent
- **关键点**:
  - 实现 NewBuiltinAgentFromEnv()
  - 在 NewSSHClientConfigBuilder() 中自动检测
  - 优雅处理缺失/无效的 agent socket
  - 记录 agent 检测日志

### Task 2.3: Passphrase Socket
- **目标**: 为加密密钥提供密码传递套接字
- **关键点**:
  - Unix domain socket (文件权限 0600)
  - 简单文本协议
  - 指纹映射到密码
  - 记录所有访问以审计

## 下一步

您可以选择：

**A. 开始实施**
- 使用当前的混合计划（伪码 + 代码示例）
- 参考伪码模板理解逻辑
- 按照实施注意事项适配实际代码

**B. 完善计划文档**
- 将伪码模板合并到主计划
- 创建完全统一的伪码版本
- 但这需要额外的文档工作

**C. 保持现状并开始**
- 当前状态已足够实施使用
- 主计划 + 实施注意事项 + 伪码模板
- 三者结合提供完整的指导

---

**推荐**: 选择 **C**（保持现状并开始实施）

当前文档组合已提供：
- ✅ 任务目标和步骤
- ✅ 伪码逻辑说明
- ✅ 代码适配指南
- ✅ 实际代码示例

可以开始实施了！

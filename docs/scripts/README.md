# 测试脚本

此目录包含用于验证 SSH multi-hop 功能的集成测试脚本。

## 前置条件

- SSH multihop daemon 正在运行：`./ssh-multihop daemon --port 8080`
- SSH 配置中已配置测试主机
- 集成测试所需的 Go build tags

## 可用脚本

### 场景测试
- **`test-7-scenarios.sh`** - 全面的 7 场景测试
  - 测试所有 forward 类型
  - 验证错误处理
  - 运行时间：约 5 分钟

### API 测试
- **`test-api.sh`** - REST API 端点测试
  - 创建、列出、删除 forwards
  - 状态端点验证
  - 运行时间：约 2 分钟

### Daemon 测试
- **`test-daemon.sh`** - Daemon 模式功能
  - 启动和关闭
  - 信号处理
  - 运行时间：约 3 分钟

### 架构测试
- **`test-simplified-architecture.sh`** - 架构验证
  - 失败快速行为
  - 服务层恢复
  - 运行时间：约 4 分钟

### 优雅关闭测试
- **`test-graceful-shutdown.sh`** - Ctrl+C 处理
  - Context 取消
  - 资源清理
  - 运行时间：约 2 分钟

## 运行测试

### 运行所有测试
```bash
cd docs/scripts
./test-7-scenarios.sh
```

### 运行特定测试
```bash
cd docs/scripts
./test-api.sh
```

### 使用详细输出运行
```bash
bash -x ./test-daemon.sh
```

## 辅助脚本

三个用于安全端口管理的实用脚本：

- **`check-port.sh`** - 检查端口使用情况（安全检查，不终止进程）
  - 用法：`./check-port.sh [port]`
  - 退出码：0=可用，2=ssh-multihop，3=其他进程

- **`stop-daemon.sh`** - 安全停止 ssh-multihop daemon（需确认）
  - 用法：`./stop-daemon.sh`
  - 停止前提示，优先优雅关闭

- **`find-available-port.sh`** - 自动查找可用端口
  - 用法：`./find-available-port.sh [start_port]`
  - 从 start_port 扫描到 start_port+1000

这些脚本可防止意外终止重要服务。

## 编写新测试

遵循以下模板：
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

## 故障排除

### 端口已被占用

**Step 1: 检查 ssh-multihop 是否正在运行**
```bash
# Check for ssh-multihop processes
ps aux | grep ssh-multihop | grep -v grep
```

**Step 2: 如果 ssh-multihop 正在运行，安全停止它**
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

**Step 3: 如果端口被其他进程占用，选择不同的端口**
```bash
# Check what's using port 8080
lsof -i:8080

# If it's NOT ssh-multihop, DO NOT KILL IT!
# Instead, use a different port:
./ssh-multihop daemon --port 8081
```

**Step 4: 自动查找可用端口**
```bash
# Find available port (this script finds one)
./find-available-port.sh
```

### 数据库被锁定
```bash
# Check if another daemon is running first
ps aux | grep ssh-multihop | grep -v grep

# If no daemon running, remove stale lock
rm -f ~/.ssh-multihop/ssh-multihop-fwd.db
```

### SSH 连接失败
```bash
# Test SSH config
ssh -G vmr.u24

# Test connection directly
ssh vmr.u24 "echo 'connection works'"

# Check SSH key permissions
ls -la ~/.ssh/id_rsa*
```

## 参见
- [架构文档](../ARCHITECTURE.md)
- [API 参考](../api/REFERENCE.md)

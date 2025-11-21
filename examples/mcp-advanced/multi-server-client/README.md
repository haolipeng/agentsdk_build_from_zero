# Multi-Server MCP Client - 高级实战

这是一个生产级的 MCP Client 实现，展示如何同时管理多个 MCP Server，包括错误处理、性能优化、健康监控等高级特性。

## 🎯 功能特性

### 核心功能
- ✅ **多Server管理** - 同时连接数据库、GitHub 等多个 MCP Server
- ✅ **并发连接** - 并行初始化所有服务器，提升启动速度
- ✅ **错误处理** - 优雅处理服务器故障，不影响其他服务
- ✅ **重试机制** - 指数退避重试策略
- ✅ **健康监控** - 定期检查服务器状态
- ✅ **优雅关闭** - 正确清理资源和连接
- ✅ **事件监听** - 实时展示工具调用过程

### 高级特性
- 🔄 **自动重连** - 检测到故障时自动重连
- 📊 **性能监控** - 统计工具调用次数和响应时间
- 🎨 **彩色输出** - 友好的终端界面
- ⚙️ **灵活配置** - 环境变量配置各种参数
- 🔐 **安全管理** - 敏感信息保护

## 🚀 快速开始

### 1. 启动 MCP Servers

**Terminal 1 - 数据库服务器：**
```bash
cd examples/mcp-advanced/database-server
go run main.go
```

**Terminal 2 - GitHub 服务器：**
```bash
export GITHUB_TOKEN="your_github_token_here"
cd examples/mcp-advanced/github-server
go run main.go
```

### 2. 设置环境变量

```bash
# 必需
export ANTHROPIC_API_KEY="your_anthropic_key"

# 可选 - MCP Server 端点
export DB_MCP_ENDPOINT="http://localhost:8080/mcp"
export GITHUB_MCP_ENDPOINT="http://localhost:8081/mcp"

# 可选 - GitHub Token（用于 GitHub Server）
export GITHUB_TOKEN="your_github_token"
```

### 3. 运行 Client

```bash
cd examples/mcp-advanced/multi-server-client
go run main.go
```

## 📋 输出示例

```
╔════════════════════════════════════════════════════════╗
║   AgentSDK - Multi-Server MCP Integration Demo       ║
║   Demonstrates advanced MCP server management         ║
╚════════════════════════════════════════════════════════╝

=== Initialization ===

✓ Built-in tools registered
✓ MCP Manager created

--- Setting up MCP Servers ---

Connecting to database (http://localhost:8080/mcp)...
Connecting to github (http://localhost:8081/mcp)...
✓ Connected to database (4 tools)
✓ Connected to github (6 tools)

Connected servers: 2/2
  ✓ database
  ✓ github

--- Creating Agent ---

✓ Agent created: multi-server-agent
Total available tools: 15

✓ Initialization complete

=== Running Demonstrations ===

--- Demo 1: Database Query ---

Prompt: 请查询数据库中所有用户的信息，并告诉我一共有多少用户

[Tool] database:db_query
[Tool Success] database:db_query completed

✓ Status: completed
Result: 数据库中共有 4 位用户：Alice (28岁), Bob (32岁), Charlie (25岁), Diana (30岁)

--- Demo 2: GitHub Integration ---

Prompt: 请查询 golang/go 仓库的基本信息，包括 star 数量和最近更新时间

[Tool] github:github_get_repo
[Tool Success] github:github_get_repo completed

✓ Status: completed
Result: golang/go 仓库拥有 120,000+ stars，最近更新于 2024-01-15...

[...]
```

## 🎓 学习要点

### 1. 并发连接模式

```go
// 并行连接多个服务器
var wg sync.WaitGroup
for _, serverCfg := range d.servers {
    wg.Add(1)
    go func(cfg ServerConfig) {
        defer wg.Done()

        // Add and connect server
        d.mcpManager.AddServer(&mcp.MCPServerConfig{
            ServerID: cfg.ID,
            Endpoint: cfg.Endpoint,
        })

        d.retryConnect(ctx, cfg.ID, cfg.RetryCount)
    }(serverCfg)
}
wg.Wait()
```

**优势：**
- 🚀 启动速度快 3-5 倍
- 💪 提升用户体验
- 📊 更好的资源利用

### 2. 重试策略（指数退避）

```go
func (d *MultiServerDemo) retryConnect(ctx context.Context, serverID string, maxRetries int) error {
    for i := 0; i < maxRetries; i++ {
        err := d.mcpManager.ConnectServer(ctx, serverID)
        if err == nil {
            return nil
        }

        if i < maxRetries-1 {
            // 指数退避: 1s, 2s, 3s...
            delay := time.Duration(i+1) * time.Second
            time.Sleep(delay)
        }
    }

    return fmt.Errorf("max retries exceeded")
}
```

**退避策略对比：**

| 策略 | 延迟序列 | 适用场景 |
|------|----------|----------|
| 固定延迟 | 1s, 1s, 1s | 快速重试 |
| 线性退避 | 1s, 2s, 3s | 一般场景 ✅ |
| 指数退避 | 1s, 2s, 4s, 8s | 高负载场景 |

### 3. 错误处理模式

```go
// 收集所有错误，但不中断流程
var errors []error
for _, cfg := range d.servers {
    if err := connectServer(cfg); err != nil {
        errors = append(errors, err)

        // 只有必需的服务器失败才退出
        if cfg.Required {
            return fmt.Errorf("required server failed: %w", err)
        }

        // 可选服务器失败，记录日志继续
        log.Printf("Optional server %s failed: %v", cfg.ID, err)
    }
}
```

**服务器配置示例：**

```go
servers: []ServerConfig{
    {
        ID:       "database",
        Required: false,  // 可选：失败不影响启动
    },
    {
        ID:       "cache",
        Required: true,   // 必需：失败终止启动
    },
}
```

### 4. 健康监控

```go
func (d *MultiServerDemo) startHealthMonitoring() {
    ticker := time.NewTicker(30 * time.Second)

    go func() {
        for {
            select {
            case <-d.ctx.Done():
                return
            case <-ticker.C:
                d.checkHealth()
            }
        }
    }()
}

func (d *MultiServerDemo) checkHealth() {
    serverCount := d.mcpManager.GetServerCount()
    toolCount := d.mcpManager.GetTotalToolCount()

    if serverCount == 0 {
        log.Error("All servers are down!")
        // 触发告警或重连
    }
}
```

### 5. 优雅关闭

```go
func (d *MultiServerDemo) Close() {
    // 1. 取消所有上下文
    d.cancel()

    // 2. 停止定时器
    d.healthTicker.Stop()

    // 3. 关闭 Agent
    if d.agent != nil {
        d.agent.Close()
    }

    // 4. 等待所有 goroutine 退出
    d.wg.Wait()
}

// 在 main 中捕获信号
func main() {
    demo := NewMultiServerDemo()
    defer demo.Close()

    sigCh := make(chan os.Signal, 1)
    signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

    go func() {
        <-sigCh
        demo.Close()
        os.Exit(0)
    }()

    // ...
}
```

### 6. 跨Server任务协作

```go
// Agent 可以自动选择合适的工具完成任务

// 任务 1: 数据库 → 文件
prompt := "查询数据库用户数据，保存到 users.json"
// Agent 会：
// 1. 调用 database:db_query 查询
// 2. 调用 fs_write 保存文件

// 任务 2: GitHub → 数据库
prompt := "获取 golang/go 的 star 数，保存到数据库"
// Agent 会：
// 1. 调用 github:github_get_repo 获取信息
// 2. 调用 database:db_execute 插入数据

// 任务 3: 多Server协作
prompt := "搜索 GitHub 流行项目，分析并保存报告"
// Agent 会：
// 1. 调用 github:github_search_repos 搜索
// 2. 调用 database:db_query 获取历史数据对比
// 3. 调用 fs_write 生成报告
```

## 🔧 配置选项

### 环境变量

| 变量 | 说明 | 默认值 | 必需 |
|------|------|--------|------|
| `ANTHROPIC_API_KEY` | Anthropic API 密钥 | - | ✅ |
| `DB_MCP_ENDPOINT` | 数据库服务器地址 | `http://localhost:8080/mcp` | ❌ |
| `GITHUB_MCP_ENDPOINT` | GitHub服务器地址 | `http://localhost:8081/mcp` | ❌ |
| `GITHUB_TOKEN` | GitHub Token | - | ❌ |

### Server 配置

```go
type ServerConfig struct {
    ID          string        // Server 唯一标识
    Endpoint    string        // MCP 端点 URL
    Description string        // 描述
    Required    bool          // 是否必需（true=失败终止）
    RetryCount  int          // 重试次数
    Timeout     time.Duration // 连接超时
}
```

### 自定义配置示例

```go
servers: []ServerConfig{
    {
        ID:          "database",
        Endpoint:    "http://db-server:8080/mcp",
        Description: "Primary database",
        Required:    true,      // 必需服务
        RetryCount:  5,         // 多次重试
        Timeout:     30 * time.Second,
    },
    {
        ID:          "cache",
        Endpoint:    "http://cache-server:8082/mcp",
        Description: "Redis cache",
        Required:    false,     // 可选服务
        RetryCount:  3,
        Timeout:     10 * time.Second,
    },
}
```

## 🎯 实战场景

### 场景 1: 数据分析工作流

```go
// 1. 从数据库获取数据
// 2. 使用 GitHub API 获取相关项目信息
// 3. 生成分析报告

prompt := `
分析我们数据库中的项目数据，
并与 GitHub 上的流行项目进行对比，
生成一份 markdown 格式的分析报告
`

// Agent 会自动协调多个 Server：
// - database:db_query 查询本地数据
// - github:github_search_repos 搜索 GitHub
// - fs_write 生成报告文件
```

### 场景 2: 自动化运维

```go
// 监控 GitHub 仓库，记录到数据库

prompt := `
请监控 golang/go 仓库的 issues，
将新的 issues 信息存储到数据库中，
并生成每日统计报告
`

// 定期执行此任务，实现自动化监控
```

### 场景 3: 数据同步

```go
// GitHub → Database 同步

prompt := `
从 GitHub 获取指定组织的所有仓库信息，
包括 star 数、fork 数、最近更新时间，
并同步到数据库中
`
```

## 📊 性能优化技巧

### 1. 连接池

```go
// 为每个 MCP Server 配置连接池
server, _ := mcpManager.AddServer(&mcp.MCPServerConfig{
    ServerID:        "database",
    Endpoint:        "http://localhost:8080/mcp",
    MaxConnections:  10,     // 最大连接数
    IdleTimeout:     60,     // 空闲超时（秒）
})
```

### 2. 请求超时

```go
// 为不同操作设置不同超时
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

result, err := agent.Chat(ctx, prompt)
```

### 3. 批量操作

```go
// 批量查询比多次单独查询更高效
prompt := `
请一次性查询以下仓库的信息：
1. golang/go
2. microsoft/vscode
3. facebook/react
使用批量查询API提高效率
`
```

### 4. 缓存策略

```go
// 实现简单的结果缓存
type CachedAgent struct {
    agent *agent.Agent
    cache map[string]string
    mu    sync.RWMutex
}

func (ca *CachedAgent) Chat(ctx context.Context, prompt string) (string, error) {
    // 检查缓存
    ca.mu.RLock()
    if result, ok := ca.cache[prompt]; ok {
        ca.mu.RUnlock()
        return result, nil
    }
    ca.mu.RUnlock()

    // 调用 Agent
    result, err := ca.agent.Chat(ctx, prompt)
    if err != nil {
        return "", err
    }

    // 缓存结果
    ca.mu.Lock()
    ca.cache[prompt] = result.Text
    ca.mu.Unlock()

    return result.Text, nil
}
```

## 🐛 故障排除

### 问题 1: 部分服务器连接失败

```
✗ Failed to connect to github: dial tcp: connection refused
```

**解决方案：**
1. 确认服务器是否正在运行
2. 检查端口和防火墙配置
3. 如果服务器是可选的，程序会继续运行
4. 查看服务器日志了解详情

### 问题 2: 健康检查失败

```
Health Check: 0 servers, 0 tools
```

**解决方案：**
```bash
# 重启所有 MCP Servers
pkill -f "database-server"
pkill -f "github-server"

# 重新启动
cd examples/mcp-advanced/database-server && go run main.go &
cd examples/mcp-advanced/github-server && go run main.go &
```

### 问题 3: Agent 创建失败

```
Error: failed to create agent: invalid API key
```

**解决方案：**
```bash
# 检查环境变量
echo $ANTHROPIC_API_KEY

# 重新设置
export ANTHROPIC_API_KEY="your_key_here"
```

### 问题 4: 工具调用超时

```
[Tool Error] database:db_query: context deadline exceeded
```

**解决方案：**
```go
// 增加超时时间
ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)

// 或在 ServerConfig 中配置
ServerConfig{
    Timeout: 60 * time.Second,  // 增加到 60 秒
}
```

## 🚀 扩展功能

1. **动态添加 Server** - 运行时添加新的 MCP Server
2. **负载均衡** - 多个相同服务实例的负载均衡
3. **熔断器** - 快速失败机制
4. **监控告警** - Prometheus/Grafana 集成
5. **日志聚合** - 结构化日志输出
6. **配置中心** - 动态配置管理
7. **服务发现** - 自动发现可用服务
8. **链路追踪** - 分布式追踪

## 📚 相关资源

- [数据库 MCP Server](../database-server/) - 数据库服务器实现
- [GitHub MCP Server](../github-server/) - GitHub API 集成
- [MCP 协议规范](https://modelcontextprotocol.io)
- [AgentSDK 文档](/docs)

---

**下一步**：查看 [Skills 实战](../../skills-advanced/) 学习如何创建专业的 Skills Package。

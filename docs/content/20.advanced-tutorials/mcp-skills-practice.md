---
title: MCP 和 Skills 实战教程
description: 从零到一掌握 MCP Server 开发和 Skills Package 设计
navigation:
  icon: i-lucide-rocket
---

# MCP 和 Skills 实战教程

本教程将带你从基础到高级，全面掌握 MCP Server 开发和 Skills Package 设计，通过真实项目学习最佳实践。

## 📚 教程概览

### 学习路径

```mermaid
graph LR
    A[基础概念] --> B[MCP Server 开发]
    A --> C[Skills Package 设计]
    B --> D[多Server协作]
    C --> E[高级Skills模式]
    D --> F[生产级应用]
    E --> F
```

### 课程安排

| 阶段 | 内容 | 时间 | 难度 |
|------|------|------|------|
| **第一部分** | MCP Server 实战 | 4-6小时 | ⭐⭐⭐ |
| **第二部分** | Skills Package 实战 | 3-4小时 | ⭐⭐ |
| **第三部分** | 高级集成 | 2-3小时 | ⭐⭐⭐⭐ |

## 🎯 第一部分：MCP Server 实战

### 1.1 构建数据库 MCP Server

**学习目标：**
- 理解 MCP 协议
- 实现真实的数据库操作工具
- 掌握错误处理和安全防护

**实战项目：** [Database MCP Server](/examples/mcp-advanced/database-server/)

#### 核心知识点

**1. MCP 协议结构**

```go
// JSON-RPC 2.0 请求
type JSONRPCRequest struct {
    JSONRPC string                 `json:"jsonrpc"`  // "2.0"
    ID      interface{}            `json:"id"`
    Method  string                 `json:"method"`    // "tools/list" 或 "tools/call"
    Params  map[string]interface{} `json:"params"`
}

// 响应
type JSONRPCResponse struct {
    JSONRPC string      `json:"jsonrpc"`
    ID      interface{} `json:"id"`
    Result  interface{} `json:"result,omitempty"`
    Error   *RPCError   `json:"error,omitempty"`
}
```

**2. 工具声明**

```go
func (s *DatabaseServer) getToolsList() map[string]interface{} {
    return map[string]interface{}{
        "tools": []map[string]interface{}{
            {
                "name":        "db_query",
                "description": "Execute a SELECT query",
                "inputSchema": map[string]interface{}{
                    "type": "object",
                    "properties": map[string]interface{}{
                        "query": map[string]interface{}{
                            "type": "string",
                        },
                    },
                    "required": []string{"query"},
                },
            },
        },
    }
}
```

**3. 安全最佳实践**

```go
// ✅ SQL 注入防护
func (s *DatabaseServer) executeQuery(args map[string]interface{}) (map[string]interface{}, error) {
    query := args["query"].(string)

    // 只允许 SELECT
    if !strings.HasPrefix(strings.ToUpper(query), "SELECT") {
        return nil, fmt.Errorf("only SELECT queries allowed")
    }

    // 使用参数化查询
    rows, err := s.db.Query(query)
    // ...
}
```

#### 动手实践

**任务 1：启动数据库 Server**
```bash
cd examples/mcp-advanced/database-server
go run main.go
```

**任务 2：测试工具调用**
```bash
curl -X POST http://localhost:8080/mcp \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
```

**任务 3：查询数据**
```bash
curl -X POST http://localhost:8080/mcp \
  -d '{
    "jsonrpc":"2.0",
    "id":2,
    "method":"tools/call",
    "params":{
      "name":"db_query",
      "arguments":{"query":"SELECT * FROM users"}
    }
  }'
```

### 1.2 构建 GitHub API MCP Server

**学习目标：**
- 集成外部 API
- 处理认证和速率限制
- 实现复杂的数据转换

**实战项目：** [GitHub MCP Server](/examples/mcp-advanced/github-server/)

#### 核心知识点

**1. 外部 API 封装**

```go
func (s *GitHubServer) makeGitHubRequest(
    ctx context.Context,
    method, url string,
    body interface{},
) (map[string]interface{}, error) {
    // 1. 构建请求
    req, _ := http.NewRequestWithContext(ctx, method, url, bodyReader)

    // 2. 认证
    req.Header.Set("Authorization", "Bearer "+s.token)

    // 3. 执行
    resp, _ := s.httpClient.Do(req)

    // 4. 错误处理
    if resp.StatusCode >= 400 {
        return nil, fmt.Errorf("API error: %d", resp.StatusCode)
    }

    // 5. 解析响应
    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)

    return result, nil
}
```

**2. 认证管理**

```go
// ✅ 安全的 Token 管理
token := os.Getenv("GITHUB_TOKEN")
req.Header.Set("Authorization", "Bearer "+token)

// ❌ 不安全
token := "ghp_xxxxxxxxxxxxx"  // 硬编码
```

**3. 速率限制处理**

```go
// 检查剩余配额
func (s *GitHubServer) checkRateLimit(ctx context.Context) error {
    result, _ := s.makeGitHubRequest(ctx, "GET",
        "https://api.github.com/rate_limit", nil)

    remaining := int(result["rate"].(map[string]interface{})["remaining"].(float64))

    if remaining < 10 {
        return fmt.Errorf("rate limit nearly exceeded")
    }

    return nil
}
```

#### 动手实践

**任务 1：获取 GitHub Token**
访问 https://github.com/settings/tokens 创建 Token

**任务 2：启动 GitHub Server**
```bash
export GITHUB_TOKEN="your_token"
cd examples/mcp-advanced/github-server
go run main.go
```

**任务 3：查询仓库**
```bash
curl -X POST http://localhost:8081/mcp \
  -d '{
    "jsonrpc":"2.0",
    "id":1,
    "method":"tools/call",
    "params":{
      "name":"github_get_repo",
      "arguments":{"owner":"golang","repo":"go"}
    }
  }'
```

### 1.3 Multi-Server 协作

**学习目标：**
- 同时管理多个 MCP Server
- 实现错误恢复和重试
- 性能优化和监控

**实战项目：** [Multi-Server Client](/examples/mcp-advanced/multi-server-client/)

#### 核心知识点

**1. 并发连接**

```go
// 并行连接所有服务器
var wg sync.WaitGroup
for _, serverCfg := range servers {
    wg.Add(1)
    go func(cfg ServerConfig) {
        defer wg.Done()

        // 添加服务器
        mcpManager.AddServer(&mcp.MCPServerConfig{
            ServerID: cfg.ID,
            Endpoint: cfg.Endpoint,
        })

        // 连接（带重试）
        retryConnect(ctx, cfg.ID, cfg.RetryCount)
    }(serverCfg)
}
wg.Wait()
```

**2. 重试策略**

```go
// 指数退避重试
func retryConnect(ctx context.Context, serverID string, maxRetries int) error {
    for i := 0; i < maxRetries; i++ {
        err := mcpManager.ConnectServer(ctx, serverID)
        if err == nil {
            return nil
        }

        // 退避: 1s, 2s, 3s...
        delay := time.Duration(i+1) * time.Second
        time.Sleep(delay)
    }

    return errors.New("max retries exceeded")
}
```

**3. 健康监控**

```go
// 定期健康检查
func (d *Demo) startHealthMonitoring() {
    ticker := time.NewTicker(30 * time.Second)

    go func() {
        for {
            select {
            case <-d.ctx.Done():
                return
            case <-ticker.C:
                serverCount := d.mcpManager.GetServerCount()
                toolCount := d.mcpManager.GetTotalToolCount()
                log.Printf("Health: %d servers, %d tools", serverCount, toolCount)
            }
        }
    }()
}
```

#### 动手实践

**任务 1：启动所有 Server**
```bash
# Terminal 1
cd examples/mcp-advanced/database-server && go run main.go

# Terminal 2
export GITHUB_TOKEN="your_token"
cd examples/mcp-advanced/github-server && go run main.go
```

**任务 2：运行 Multi-Server Client**
```bash
# Terminal 3
export ANTHROPIC_API_KEY="your_key"
cd examples/mcp-advanced/multi-server-client
go run main.go
```

**任务 3：观察输出**
- 查看并发连接过程
- 观察健康检查日志
- 测试跨 Server 任务

## 🎨 第二部分：Skills Package 实战

### 2.1 创建专业 Skills

**学习目标：**
- 设计高质量的 Skill
- 编写清晰的知识库内容
- 配置合适的触发机制

**实战项目：** [Skills Advanced](/examples/skills-advanced/)

#### 核心知识点

**1. Skill 结构**

```markdown
---
name: go-code-review
description: Go 语言代码审查标准
allowed-tools: ["Read", "Grep"]
triggers:
  - type: keyword
    keywords: ["代码审查", "review"]
  - type: file_pattern
    pattern: "**/*.go"
---

# Skill 内容

## 审查清单

### 1. 错误处理
- [ ] 所有错误都被检查
- [ ] 使用 errors.Is/As
...

### 2. 并发安全
- [ ] 使用 sync.Mutex 保护共享数据
...
```

**2. 触发策略**

| 类型 | 何时使用 | 示例 |
|------|---------|------|
| `always` | 核心规范 | 安全准则 |
| `keyword` | 可选知识 | 特定主题 |
| `file_pattern` | 文件类型 | `**/*.go` |
| `context` | 工作流阶段 | `during /review` |

**3. 内容组织**

```markdown
# Skill 名称

## 概述
简要说明

## 核心原则
- 原则 1
- 原则 2

## 检查清单
- [ ] 项目 1
- [ ] 项目 2

## 示例

### ✅ 正确
```代码```

### ❌ 错误
```代码```

## 参考资料
```

#### 动手实践

**任务 1：查看现有 Skills**
```bash
cd examples/skills-advanced/skills-package/skills
cat go-code-review.md
cat security-audit.md
cat technical-writing.md
```

**任务 2：创建自定义 Skill**
```bash
# 创建新 Skill
cat > python-best-practices.md << 'EOF'
---
name: python-best-practices
description: Python 最佳实践
triggers:
  - type: file_pattern
    pattern: "**/*.py"
---

# Python 最佳实践

## 代码风格
- 遵循 PEP 8
- 使用 type hints
...
EOF
```

**任务 3：测试 Skill**
```bash
cd examples/skills-advanced/client
export ANTHROPIC_API_KEY="your_key"
go run main.go
```

### 2.2 Skills 高级模式

**学习目标：**
- 组织大型 Skills Package
- 实现版本管理
- 优化性能

#### 核心知识点

**1. 目录组织**

```
skills/
├── core/              # 核心规范 (always)
│   ├── security-policy.md
│   └── code-standards.md
├── languages/         # 编程语言
│   ├── go/
│   ├── python/
│   └── javascript/
├── frameworks/        # 框架
│   ├── react.md
│   └── django.md
└── workflows/         # 工作流
    ├── code-review.md
    └── deployment.md
```

**2. 版本管理**

```bash
# Git 分支
git checkout v1.0    # 稳定版
git checkout develop # 开发版

# 目录版本
skills/
├── v1/
└── v2/
```

**3. 远程加载**

```go
// OSS
SkillsPackageConfig: &types.SkillsPackageConfig{
    Path: "oss://bucket/skills/",
}

// S3
SkillsPackageConfig: &types.SkillsPackageConfig{
    Path: "s3://bucket/skills/",
}

// HTTP
SkillsPackageConfig: &types.SkillsPackageConfig{
    Path: "https://cdn.com/skills/",
}
```

#### 动手实践

**任务 1：组织 Skills**
创建分层的 Skills 目录结构

**任务 2：实现版本切换**
```go
version := os.Getenv("SKILLS_VERSION")
if version == "" {
    version = "v1"
}

config := &types.SkillsPackageConfig{
    Path: fmt.Sprintf("./skills/%s", version),
}
```

**任务 3：性能优化**
```go
// 启用缓存
SkillsPackageConfig: &types.SkillsPackageConfig{
    Path:         "./skills",
    CacheEnabled: true,
    CacheTTL:     30 * time.Minute,
}
```

## 🚀 第三部分：高级集成

### 3.1 构建完整应用

**综合项目：智能代码审查助手**

结合 MCP 和 Skills，构建一个生产级应用：

```go
// 1. 多个 MCP Server
mcpManager.AddServer(&mcp.MCPServerConfig{
    ServerID: "github",
    Endpoint: githubEndpoint,
})
mcpManager.AddServer(&mcp.MCPServerConfig{
    ServerID: "database",
    Endpoint: dbEndpoint,
})

// 2. 专业 Skills
SkillsPackageConfig: &types.SkillsPackageConfig{
    Path: "./skills",
    EnabledSkills: []string{
        "go-code-review",
        "security-audit",
        "performance-optimization",
    },
}

// 3. 工作流
result, _ := agent.Chat(ctx, `
请审查 PR #123 的代码：
1. 检查代码质量
2. 进行安全审计
3. 验证性能
4. 将审查结果记录到数据库
5. 在 GitHub 上添加评论
`)
```

### 3.2 生产部署

**部署清单：**

- [ ] **容器化**
  ```dockerfile
  FROM golang:1.21
  COPY . /app
  RUN go build
  CMD ["./app"]
  ```

- [ ] **配置管理**
  - 使用环境变量
  - 配置文件热加载
  - 密钥管理 (Vault/Secret Manager)

- [ ] **监控告警**
  - Prometheus metrics
  - 日志聚合 (ELK)
  - 告警规则

- [ ] **高可用**
  - 多实例部署
  - 负载均衡
  - 健康检查

## 📝 实战练习

### 练习 1：扩展数据库 Server

**目标：** 添加事务支持

```go
// 添加新工具
{
    "name": "db_transaction",
    "description": "Execute multiple queries in a transaction",
    "inputSchema": {
        "queries": {"type": "array"}
    }
}
```

### 练习 2：创建领域 Skill

**目标：** 为你的专业领域创建 Skill

例如：
- 数据科学 - `data-science-best-practices.md`
- DevOps - `kubernetes-deployment-guide.md`
- 前端 - `react-performance-optimization.md`

### 练习 3：构建完整流程

**目标：** 实现自动化工作流

```
1. 监听 GitHub Webhook
2. 获取 PR 代码
3. 运行审查 (使用 Skills)
4. 记录结果到数据库
5. 发布审查评论
```

## 🎓 学习资源

### 官方文档
- [MCP 协议规范](https://modelcontextprotocol.io)
- [AgentSDK 文档](/docs)

### 示例代码
- [MCP Advanced Examples](/examples/mcp-advanced/)
- [Skills Advanced Examples](/examples/skills-advanced/)

### 社区
- [GitHub Discussions](https://github.com/wordflowlab/agentsdk/discussions)
- [Issue Tracker](https://github.com/wordflowlab/agentsdk/issues)

## ✅ 学习检查点

完成本教程后，你应该能够：

- [ ] 从零开发 MCP Server
- [ ] 集成外部 API 到 MCP
- [ ] 管理多个 MCP Server
- [ ] 设计高质量的 Skills
- [ ] 组织大型 Skills Package
- [ ] 构建生产级应用
- [ ] 部署和监控服务

## 🎯 下一步

1. **深入学习**
   - 研究高级 MCP 特性
   - 探索更多 Skills 模式

2. **贡献社区**
   - 分享你的 MCP Server
   - 贡献 Skills Package

3. **构建项目**
   - 将所学应用到实际项目
   - 分享经验和最佳实践

---

**祝学习愉快！** 如有问题，欢迎在 [GitHub](https://github.com/wordflowlab/agentsdk) 上提问。

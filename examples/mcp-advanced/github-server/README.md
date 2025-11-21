# GitHub API MCP Server - 实战教程

这是一个生产级的 MCP Server，提供 GitHub API 集成能力。Agent 可以通过此服务器查询仓库、管理 Issues、搜索代码等。

## 🎯 功能特性

- 📦 **仓库查询** (`github_get_repo`) - 获取仓库详细信息
- 🐛 **Issue 管理** (`github_list_issues`, `github_create_issue`) - 查看和创建 Issues
- 🔀 **PR 管理** (`github_list_prs`) - 查看 Pull Requests
- 🔍 **仓库搜索** (`github_search_repos`) - 搜索 GitHub 仓库
- 📄 **文件读取** (`github_get_file`) - 读取仓库文件内容
- 🔐 **认证支持** - 使用 GitHub Personal Access Token
- ⚡ **速率限制友好** - 自动处理 API 速率限制

## 🚀 快速开始

### 1. 获取 GitHub Token

访问 https://github.com/settings/tokens 创建 Personal Access Token

**所需权限：**
- `repo` - 完整仓库访问权限
- `public_repo` - 仅公开仓库（如果只需要公开仓库）

### 2. 设置环境变量

```bash
export GITHUB_TOKEN="ghp_your_token_here"
export PORT=8081  # 可选，默认 8081
```

### 3. 启动服务器

```bash
cd examples/mcp-advanced/github-server
go run main.go
```

### 4. 测试工具

**获取仓库信息：**

```bash
curl -X POST http://localhost:8081/mcp \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/call",
    "params": {
      "name": "github_get_repo",
      "arguments": {
        "owner": "wordflowlab",
        "repo": "agentsdk"
      }
    }
  }'
```

**列出 Issues：**

```bash
curl -X POST http://localhost:8081/mcp \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 2,
    "method": "tools/call",
    "params": {
      "name": "github_list_issues",
      "arguments": {
        "owner": "wordflowlab",
        "repo": "agentsdk",
        "state": "open",
        "limit": 5
      }
    }
  }'
```

**搜索仓库：**

```bash
curl -X POST http://localhost:8081/mcp \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 3,
    "method": "tools/call",
    "params": {
      "name": "github_search_repos",
      "arguments": {
        "query": "language:go stars:>1000",
        "sort": "stars",
        "limit": 10
      }
    }
  }'
```

**读取文件内容：**

```bash
curl -X POST http://localhost:8081/mcp \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 4,
    "method": "tools/call",
    "params": {
      "name": "github_get_file",
      "arguments": {
        "owner": "wordflowlab",
        "repo": "agentsdk",
        "path": "README.md"
      }
    }
  }'
```

**创建 Issue：**

```bash
curl -X POST http://localhost:8081/mcp \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 5,
    "method": "tools/call",
    "params": {
      "name": "github_create_issue",
      "arguments": {
        "owner": "your-username",
        "repo": "your-repo",
        "title": "Test issue from MCP",
        "body": "This issue was created via the GitHub MCP Server",
        "labels": ["bug", "automation"]
      }
    }
  }'
```

## 📦 与 AgentSDK 集成

### 完整示例

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/wordflowlab/agentsdk/pkg/agent"
	"github.com/wordflowlab/agentsdk/pkg/tools"
	"github.com/wordflowlab/agentsdk/pkg/tools/builtin"
	"github.com/wordflowlab/agentsdk/pkg/tools/mcp"
	"github.com/wordflowlab/agentsdk/pkg/types"
)

func main() {
	ctx := context.Background()

	// 1. 创建工具注册表
	toolRegistry := tools.NewRegistry()
	builtin.RegisterAll(toolRegistry)

	// 2. 创建 MCP Manager
	mcpManager := mcp.NewMCPManager(toolRegistry)

	// 3. 添加 GitHub MCP Server
	_, err := mcpManager.AddServer(&mcp.MCPServerConfig{
		ServerID: "github",
		Endpoint: "http://localhost:8081/mcp",
	})
	if err != nil {
		log.Fatalf("Failed to add GitHub MCP server: %v", err)
	}

	err = mcpManager.ConnectServer(ctx, "github")
	if err != nil {
		log.Fatalf("Failed to connect to GitHub MCP server: %v", err)
	}

	fmt.Println("✅ Connected to GitHub MCP server")

	// 4. 创建 Agent（省略依赖创建...）
	ag, err := agent.Create(ctx, &types.AgentConfig{
		AgentID:    "github-agent",
		TemplateID: "assistant",
		ModelConfig: &types.ModelConfig{
			Provider: "anthropic",
			Model:    "claude-sonnet-4-5",
			APIKey:   os.Getenv("ANTHROPIC_API_KEY"),
		},
		Sandbox: &types.SandboxConfig{
			Kind:    types.SandboxKindLocal,
			WorkDir: "./workspace",
		},
	}, deps)

	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}
	defer ag.Close()

	// 5. 使用 GitHub 工具
	testCases := []string{
		"请帮我查询 wordflowlab/agentsdk 仓库的基本信息",
		"列出 golang/go 仓库最近的 5 个 open issues",
		"搜索 GitHub 上 star 数最多的 Go 语言项目",
		"读取 wordflowlab/agentsdk 仓库的 README.md 文件",
	}

	for i, prompt := range testCases {
		fmt.Printf("\n--- 测试 %d ---\n", i+1)
		fmt.Printf("Prompt: %s\n", prompt)

		result, err := ag.Chat(ctx, prompt)
		if err != nil {
			log.Printf("Chat failed: %v", err)
			continue
		}

		fmt.Printf("Result: %s\n", result.Text)
	}
}
```

## 🎓 学习要点

### 1. 外部 API 集成模式

```go
// 统一的 API 请求方法
func (s *GitHubServer) makeGitHubRequest(
    ctx context.Context,
    method, url string,
    body interface{},
) (map[string]interface{}, error) {
    // 1. 构建请求
    req, _ := http.NewRequestWithContext(ctx, method, url, bodyReader)

    // 2. 添加认证头
    req.Header.Set("Authorization", "Bearer "+s.token)

    // 3. 执行请求
    resp, err := s.httpClient.Do(req)

    // 4. 处理响应
    if resp.StatusCode >= 400 {
        return nil, fmt.Errorf("API error: %d", resp.StatusCode)
    }

    // 5. 解析 JSON
    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)

    return result, nil
}
```

### 2. 错误处理最佳实践

```go
// GitHub API 错误处理
if resp.StatusCode >= 400 {
    var errResp map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&errResp)

    // 提供有意义的错误信息
    return nil, fmt.Errorf("GitHub API error (%d): %v",
        resp.StatusCode,
        errResp["message"])
}
```

### 3. 认证与安全

```go
// ✅ 推荐：使用环境变量
token := os.Getenv("GITHUB_TOKEN")

// ✅ 推荐：在请求头中传递 token
req.Header.Set("Authorization", "Bearer "+token)

// ❌ 不推荐：硬编码 token
token := "ghp_xxxxxxxxxxxxx"

// ❌ 不推荐：在 URL 中传递 token
url := "https://api.github.com/?token=" + token
```

### 4. 速率限制处理

GitHub API 有速率限制：
- **未认证**：60 requests/hour
- **已认证**：5000 requests/hour

```go
// 检查速率限制
func (s *GitHubServer) checkRateLimit(ctx context.Context) error {
    result, err := s.makeGitHubRequest(ctx, "GET",
        "https://api.github.com/rate_limit", nil)

    if err != nil {
        return err
    }

    rate := result["rate"].(map[string]interface{})
    remaining := int(rate["remaining"].(float64))

    if remaining < 10 {
        return fmt.Errorf("rate limit nearly exceeded: %d remaining", remaining)
    }

    return nil
}
```

### 5. 超时和重试

```go
// HTTP 客户端配置
s.httpClient = &http.Client{
    Timeout: 30 * time.Second,  // 设置超时
}

// 上下文超时
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

// 重试逻辑
func retryRequest(fn func() error, maxRetries int) error {
    var err error
    for i := 0; i < maxRetries; i++ {
        err = fn()
        if err == nil {
            return nil
        }
        time.Sleep(time.Second * time.Duration(i+1))
    }
    return err
}
```

## 🎯 实战场景

### 场景 1: 自动化 Issue 管理

```go
// Agent 自动创建和标记 issues
prompt := `
请帮我在 myrepo 中创建一个 issue：
标题："性能优化"
内容："需要优化数据库查询性能"
标签：["enhancement", "performance"]
`

result, _ := ag.Chat(ctx, prompt)
// Agent 会调用 github_create_issue 工具
```

### 场景 2: 代码审查助手

```go
prompt := `
请帮我审查 wordflowlab/agentsdk 仓库中的
examples/mcp/main.go 文件，
检查是否有潜在的问题
`

// Agent 会：
// 1. 调用 github_get_file 读取文件
// 2. 分析代码
// 3. 给出建议
```

### 场景 3: 技术调研

```go
prompt := `
帮我找出 GitHub 上最流行的 10 个 Go 语言 Web 框架，
并比较它们的 star 数和最近更新时间
`

// Agent 会：
// 1. 调用 github_search_repos 搜索
// 2. 整理结果
// 3. 生成对比表格
```

## 🔐 安全最佳实践

### 1. Token 管理

```bash
# ✅ 使用环境变量
export GITHUB_TOKEN="ghp_xxx"

# ✅ 使用 .env 文件（不要提交到 git）
echo "GITHUB_TOKEN=ghp_xxx" > .env
echo ".env" >> .gitignore

# ❌ 不要硬编码
token := "ghp_xxx"  // 危险！
```

### 2. 最小权限原则

创建 GitHub Token 时，只授予必要的权限：

- **只读操作**：只需 `public_repo` 或 `repo:read`
- **创建 Issues**：需要 `repo` 或 `public_repo`
- **修改代码**：需要完整 `repo` 权限

### 3. 输入验证

```go
// 验证仓库名称格式
func validateRepoName(repo string) error {
    if strings.Contains(repo, "..") || strings.Contains(repo, "/") {
        return fmt.Errorf("invalid repo name")
    }
    return nil
}

// 防止路径遍历攻击
func validateFilePath(path string) error {
    if strings.HasPrefix(path, "/") || strings.Contains(path, "..") {
        return fmt.Errorf("invalid file path")
    }
    return nil
}
```

## 🧪 测试

### 单元测试

```go
func TestGitHubServer(t *testing.T) {
    server := NewGitHubServer(os.Getenv("GITHUB_TOKEN"))

    // 测试获取仓库
    result, err := server.getRepository(context.Background(), map[string]interface{}{
        "owner": "golang",
        "repo": "go",
    })

    assert.NoError(t, err)
    assert.NotNil(t, result["name"])
}
```

### Mock GitHub API

```go
// 使用 httptest 模拟 GitHub API
func TestWithMockAPI(t *testing.T) {
    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        json.NewEncoder(w).Encode(map[string]interface{}{
            "name": "test-repo",
            "stars": 100,
        })
    }))
    defer ts.Close()

    // 修改 API endpoint 指向 mock server
    // ...
}
```

## 📊 性能优化

### 1. 缓存策略

```go
type CachedGitHubServer struct {
    *GitHubServer
    cache *lru.Cache
}

func (s *CachedGitHubServer) getRepository(ctx context.Context, args map[string]interface{}) (map[string]interface{}, error) {
    key := fmt.Sprintf("%s/%s", args["owner"], args["repo"])

    // 检查缓存
    if cached, ok := s.cache.Get(key); ok {
        return cached.(map[string]interface{}), nil
    }

    // 调用 API
    result, err := s.GitHubServer.getRepository(ctx, args)
    if err != nil {
        return nil, err
    }

    // 缓存结果（5 分钟）
    s.cache.Add(key, result)

    return result, nil
}
```

### 2. 批量请求

```go
// 使用 GraphQL API 批量查询
func (s *GitHubServer) batchGetRepos(ctx context.Context, repos []string) ([]map[string]interface{}, error) {
    // 构建 GraphQL 查询
    query := `
        query {
            repo1: repository(owner: "owner1", name: "repo1") { ... }
            repo2: repository(owner: "owner2", name: "repo2") { ... }
        }
    `
    // 一次请求获取多个仓库信息
}
```

## 🔍 故障排除

### 问题 1: 认证失败

```
Error: GitHub API error (401): Bad credentials
```

**解决：**
1. 检查 `GITHUB_TOKEN` 是否正确设置
2. 验证 token 是否过期
3. 确认 token 有足够的权限

### 问题 2: 速率限制

```
Error: GitHub API error (403): rate limit exceeded
```

**解决：**
```bash
# 检查速率限制状态
curl -H "Authorization: Bearer $GITHUB_TOKEN" \
  https://api.github.com/rate_limit

# 使用认证 token（提高限制到 5000/hour）
export GITHUB_TOKEN="your_token"
```

### 问题 3: 找不到仓库

```
Error: GitHub API error (404): Not Found
```

**解决：**
1. 检查仓库名称拼写
2. 确认仓库是公开的，或 token 有访问权限
3. 验证 owner 和 repo 参数

## 🚀 扩展功能

1. **Webhook 集成** - 监听 GitHub 事件
2. **Actions 管理** - 触发和监控 GitHub Actions
3. **Commit 操作** - 创建、修改文件
4. **Branch 管理** - 创建、合并分支
5. **Release 管理** - 创建和发布 releases
6. **GraphQL API** - 使用更高效的 GraphQL
7. **缓存优化** - 减少 API 调用次数
8. **批量操作** - 同时处理多个仓库

## 📚 相关资源

- [GitHub REST API 文档](https://docs.github.com/en/rest)
- [GitHub API 速率限制](https://docs.github.com/en/rest/rate-limit)
- [创建 Personal Access Token](https://github.com/settings/tokens)
- [MCP 协议规范](https://modelcontextprotocol.io)

---

**下一步**：查看 [Multi-Server Client](../multi-server-client/) 学习如何同时使用多个 MCP Server。

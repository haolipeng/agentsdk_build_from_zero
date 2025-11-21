# 数据库 MCP Server - 实战教程

这是一个生产级的 MCP Server 实现，提供 SQLite 数据库操作能力。

## 🎯 功能特性

- ✅ **查询功能** (`db_query`) - 执行 SELECT 查询
- ✅ **写入功能** (`db_execute`) - 执行 INSERT/UPDATE/DELETE
- ✅ **表管理** (`db_list_tables`) - 列出所有表
- ✅ **架构查询** (`db_describe_table`) - 查看表结构
- 🔒 **安全防护** - SQL 注入防护、查询类型限制
- 📊 **示例数据** - 自动创建示例表和数据
- ❤️ **健康检查** - `/health` 端点

## 🚀 快速开始

### 1. 安装依赖

```bash
go get github.com/mattn/go-sqlite3
```

### 2. 启动服务器

```bash
cd examples/mcp-advanced/database-server
go run main.go
```

服务器将在 `http://localhost:8080` 启动，并自动创建示例数据库。

### 3. 测试 MCP Server

**列出可用工具：**

```bash
curl -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/list"
  }'
```

**查询用户数据：**

```bash
curl -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 2,
    "method": "tools/call",
    "params": {
      "name": "db_query",
      "arguments": {
        "query": "SELECT * FROM users WHERE age > 25"
      }
    }
  }'
```

**列出所有表：**

```bash
curl -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 3,
    "method": "tools/call",
    "params": {
      "name": "db_list_tables",
      "arguments": {}
    }
  }'
```

**查看表结构：**

```bash
curl -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 4,
    "method": "tools/call",
    "params": {
      "name": "db_describe_table",
      "arguments": {
        "table": "users"
      }
    }
  }'
```

**插入新用户：**

```bash
curl -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 5,
    "method": "tools/call",
    "params": {
      "name": "db_execute",
      "arguments": {
        "query": "INSERT INTO users (name, email, age) VALUES ('"'Eve'"', '"'eve@example.com'"', 27)"
      }
    }
  }'
```

## 🔧 环境变量配置

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `PORT` | 服务器端口 | `8080` |
| `DB_PATH` | 数据库文件路径 | `./demo.db` |

**示例：**

```bash
export PORT=9000
export DB_PATH=/data/myapp.db
go run main.go
```

## 📦 与 AgentSDK 集成

### 1. 启动 MCP Server

```bash
# Terminal 1
cd examples/mcp-advanced/database-server
go run main.go
```

### 2. 在 Agent 中使用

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

	// 2. 创建 MCP Manager 并连接数据库 Server
	mcpManager := mcp.NewMCPManager(toolRegistry)

	_, err := mcpManager.AddServer(&mcp.MCPServerConfig{
		ServerID: "database",
		Endpoint: "http://localhost:8080/mcp",
	})
	if err != nil {
		log.Fatalf("Failed to add MCP server: %v", err)
	}

	err = mcpManager.ConnectServer(ctx, "database")
	if err != nil {
		log.Fatalf("Failed to connect to MCP server: %v", err)
	}

	fmt.Println("✅ Connected to database MCP server")

	// 3. 创建 Agent（省略依赖创建...）
	ag, err := agent.Create(ctx, &types.AgentConfig{
		AgentID:    "db-agent",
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

	// 4. 使用数据库工具
	result, err := ag.Chat(ctx, "请查询所有年龄大于25岁的用户")
	if err != nil {
		log.Fatalf("Chat failed: %v", err)
	}

	fmt.Printf("Result: %s\n", result.Text)
}
```

## 🎓 学习要点

### 1. MCP Server 结构

```
Database MCP Server
├── JSONRPCRequest/Response     # JSON-RPC 2.0 协议
├── HandleMCP()                 # 请求处理入口
├── getToolsList()              # 声明可用工具
└── callTool()                  # 执行工具调用
    ├── db_query                # 查询工具
    ├── db_execute              # 写入工具
    ├── db_list_tables          # 列表工具
    └── db_describe_table       # 架构工具
```

### 2. 安全最佳实践

**SQL 注入防护：**

```go
// ❌ 不安全
query := fmt.Sprintf("SELECT * FROM users WHERE name = '%s'", userInput)

// ✅ 安全 - 使用参数化查询
stmt, _ := db.Prepare("SELECT * FROM users WHERE name = ?")
stmt.QueryRow(userInput)
```

**查询类型限制：**

```go
// 只允许 SELECT 在 db_query
if !strings.HasPrefix(strings.ToUpper(query), "SELECT") {
    return nil, fmt.Errorf("only SELECT queries allowed")
}

// 只允许 INSERT/UPDATE/DELETE 在 db_execute
allowed := []string{"INSERT", "UPDATE", "DELETE"}
```

### 3. 错误处理模式

```go
// 工具调用错误会返回到 Agent
func (s *DatabaseServer) callTool(params map[string]interface{}) (map[string]interface{}, error) {
    result, err := s.executeQuery(args)
    if err != nil {
        // 这个错误会被封装成 JSON-RPC 错误
        return nil, fmt.Errorf("query failed: %w", err)
    }
    return result, nil
}
```

### 4. 数据格式化

```go
// 将数据库结果转换为 JSON 友好格式
for rows.Next() {
    values := make([]interface{}, len(columns))
    // ...
    row := make(map[string]interface{})
    for i, col := range columns {
        // 处理特殊类型
        if b, ok := val.([]byte); ok {
            val = string(b)  // []byte -> string
        }
        row[col] = val
    }
}
```

## 🧪 测试与验证

### 单元测试示例

```go
func TestDatabaseServer(t *testing.T) {
    server, _ := NewDatabaseServer(":memory:")
    defer server.Close()

    // 测试查询
    result, err := server.executeQuery(map[string]interface{}{
        "query": "SELECT * FROM users",
    })
    assert.NoError(t, err)
    assert.NotNil(t, result["rows"])
}
```

### 集成测试

```bash
# 启动服务器
go run main.go &
SERVER_PID=$!

# 等待启动
sleep 2

# 测试健康检查
curl http://localhost:8080/health

# 测试工具列表
curl -X POST http://localhost:8080/mcp \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'

# 清理
kill $SERVER_PID
```

## 📊 示例数据

服务器自动创建两个示例表：

**users 表：**
```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL,
    age INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 示例数据
INSERT INTO users (name, email, age) VALUES
('Alice', 'alice@example.com', 28),
('Bob', 'bob@example.com', 32),
('Charlie', 'charlie@example.com', 25),
('Diana', 'diana@example.com', 30);
```

**products 表：**
```sql
CREATE TABLE products (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    price REAL NOT NULL,
    stock INTEGER DEFAULT 0,
    category TEXT
);

-- 示例数据
INSERT INTO products (name, price, stock, category) VALUES
('Laptop', 999.99, 50, 'Electronics'),
('Mouse', 29.99, 200, 'Electronics'),
-- ...
```

## 🔍 故障排除

### 问题 1: 数据库文件权限错误

```
Error: unable to open database file
```

**解决：**
```bash
chmod 644 demo.db
# 或指定可写路径
export DB_PATH=/tmp/demo.db
```

### 问题 2: 端口已被占用

```
Error: bind: address already in use
```

**解决：**
```bash
export PORT=8081
go run main.go
```

### 问题 3: SQL 语法错误

```json
{
  "error": {
    "code": -32603,
    "message": "query failed: near \"SELEC\": syntax error"
  }
}
```

**解决：** 检查 SQL 语法，使用标准 SQLite 语法。

## 🚀 扩展建议

1. **多数据库支持** - 添加 MySQL、PostgreSQL 支持
2. **连接池** - 使用 `database/sql` 的连接池
3. **事务支持** - 添加 `begin_transaction`、`commit`、`rollback` 工具
4. **查询缓存** - 缓存常用查询结果
5. **审计日志** - 记录所有数据库操作
6. **认证授权** - 添加 API Key 认证
7. **速率限制** - 防止滥用
8. **备份恢复** - 添加数据库备份工具

## 📚 相关资源

- [MCP 协议规范](https://modelcontextprotocol.io)
- [SQLite 文档](https://www.sqlite.org/docs.html)
- [JSON-RPC 2.0 规范](https://www.jsonrpc.org/specification)
- [AgentSDK MCP 文档](/docs/content/05.tools/2.builtin/2.mcp.md)

---

**下一步**：查看 [GitHub MCP Server](../github-server/) 学习如何集成外部 API。

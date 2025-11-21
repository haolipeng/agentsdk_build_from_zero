# AgentSDK 高级实战内容

本文档汇总了 AgentSDK 的高级实战内容，帮助你快速找到需要的学习资源。

## 🎯 新增实战内容概览

### 1. MCP Server 实战 (`examples/mcp-advanced/`)

#### 数据库 MCP Server
- **路径**: `/examples/mcp-advanced/database-server/`
- **功能**: 完整的 SQLite 数据库操作 MCP Server
- **特性**:
  - ✅ 查询功能 (`db_query`)
  - ✅ 写入功能 (`db_execute`)
  - ✅ 表管理 (`db_list_tables`, `db_describe_table`)
  - ✅ SQL 注入防护
  - ✅ 示例数据自动初始化
- **文档**: [README.md](examples/mcp-advanced/database-server/README.md)

#### GitHub API MCP Server
- **路径**: `/examples/mcp-advanced/github-server/`
- **功能**: GitHub API 集成 MCP Server
- **特性**:
  - ✅ 仓库查询 (`github_get_repo`)
  - ✅ Issue 管理 (`github_list_issues`, `github_create_issue`)
  - ✅ PR 管理 (`github_list_prs`)
  - ✅ 仓库搜索 (`github_search_repos`)
  - ✅ 文件读取 (`github_get_file`)
  - ✅ 认证和速率限制处理
- **文档**: [README.md](examples/mcp-advanced/github-server/README.md)

#### Multi-Server Client
- **路径**: `/examples/mcp-advanced/multi-server-client/`
- **功能**: 高级 MCP Client，管理多个 Server
- **特性**:
  - ✅ 并发连接多个 Server
  - ✅ 重试机制（指数退避）
  - ✅ 健康监控
  - ✅ 优雅关闭
  - ✅ 跨 Server 任务协作
- **文档**: [README.md](examples/mcp-advanced/multi-server-client/README.md)

### 2. Skills Package 实战 (`examples/skills-advanced/`)

#### 专业 Skills
- **路径**: `/examples/skills-advanced/skills-package/skills/`

**包含的 Skills**:

1. **go-code-review.md** - Go 代码审查
   - 代码结构、错误处理、并发安全
   - 性能优化、测试覆盖
   - 代码风格和命名规范
   - 安全性检查

2. **security-audit.md** - 安全审计
   - OWASP Top 10 完整覆盖
   - 常见漏洞防护
   - 安全最佳实践
   - 工具推荐

3. **technical-writing.md** - 技术写作
   - README 结构
   - API 文档模板
   - 教程写作指南
   - 格式化技巧

#### Skills Client
- **路径**: `/examples/skills-advanced/client/`
- **功能**: 演示 Skills 的使用
- **特性**:
  - 自动触发机制
  - 多 Skill 协作
  - 实战场景演示

**文档**: [README.md](examples/skills-advanced/README.md)

### 3. 实战教程文档

#### 综合教程
- **路径**: `/docs/content/20.advanced-tutorials/mcp-skills-practice.md`
- **内容**:
  - 第一部分：MCP Server 实战（4-6小时）
  - 第二部分：Skills Package 实战（3-4小时）
  - 第三部分：高级集成（2-3小时）
  - 实战练习和检查点

## 🚀 快速开始指南

### 方案 1：MCP 实战

```bash
# 1. 启动数据库 Server
cd examples/mcp-advanced/database-server
go run main.go  # 运行在 :8080

# 2. 启动 GitHub Server
export GITHUB_TOKEN="your_token"
cd examples/mcp-advanced/github-server
go run main.go  # 运行在 :8081

# 3. 运行 Multi-Server Client
export ANTHROPIC_API_KEY="your_key"
cd examples/mcp-advanced/multi-server-client
go run main.go
```

### 方案 2：Skills 实战

```bash
# 1. 查看 Skills
cd examples/skills-advanced/skills-package/skills
ls -la

# 2. 运行 Skills Client
export ANTHROPIC_API_KEY="your_key"
cd examples/skills-advanced/client
go run main.go
```

## 📚 学习路径

### 初学者路径

1. **基础概念** (1小时)
   - 阅读 MCP 基础文档
   - 理解 Skills 系统概念

2. **MCP 入门** (2-3小时)
   - 运行数据库 MCP Server 示例
   - 测试工具调用
   - 理解 JSON-RPC 协议

3. **Skills 入门** (1-2小时)
   - 查看现有 Skills
   - 运行 Skills Client
   - 创建简单的自定义 Skill

### 进阶路径

4. **MCP 进阶** (3-4小时)
   - 开发 GitHub MCP Server
   - 实现认证和错误处理
   - 集成外部 API

5. **Multi-Server** (2-3小时)
   - 理解并发连接
   - 实现重试和健康检查
   - 跨 Server 任务协作

6. **Skills 进阶** (2-3小时)
   - 设计复杂 Skills
   - 组织 Skills Package
   - 实现动态触发

### 高级路径

7. **生产实战** (4-6小时)
   - 构建完整应用
   - 部署和监控
   - 性能优化

## 🎓 知识要点总结

### MCP Server 开发

#### 核心技能
- [x] JSON-RPC 2.0 协议实现
- [x] 工具声明和参数验证
- [x] 错误处理和重试机制
- [x] 安全防护（SQL 注入、输入验证）
- [x] 外部 API 集成
- [x] 认证和速率限制

#### 最佳实践
- ✅ 使用参数化查询
- ✅ 实现健康检查端点
- ✅ 提供清晰的错误消息
- ✅ 记录详细的日志
- ✅ 支持优雅关闭

### Skills Package 设计

#### 核心技能
- [x] Skill 结构设计
- [x] 触发机制配置
- [x] 知识库内容组织
- [x] 版本管理
- [x] 性能优化

#### 最佳实践
- ✅ 单一职责原则
- ✅ 内容精炼（1000-2000 tokens）
- ✅ 清晰的检查清单
- ✅ 丰富的示例
- ✅ 合适的触发条件

## 💡 实战技巧

### MCP 开发技巧

1. **快速测试**
   ```bash
   # 使用 curl 快速测试
   curl -X POST http://localhost:8080/mcp \
     -H "Content-Type: application/json" \
     -d @test-request.json
   ```

2. **调试日志**
   ```go
   log.Printf("Tool called: %s, args: %+v", toolName, args)
   ```

3. **错误处理**
   ```go
   if err != nil {
       return nil, fmt.Errorf("failed to X: %w", err)
   }
   ```

### Skills 开发技巧

1. **内容模板**
   ```markdown
   # Skill 名称

   ## 概述
   ## 核心原则
   ## 检查清单
   ## 示例
   ## 参考资料
   ```

2. **触发优化**
   ```yaml
   # 组合多种触发方式
   triggers:
     - type: keyword
       keywords: ["review"]
     - type: file_pattern
       pattern: "**/*.go"
   ```

3. **内容测试**
   - 实际运行测试
   - 验证 Token 数量
   - 检查 Markdown 格式

## 🔧 常用命令

### MCP Server

```bash
# 启动服务器
go run main.go

# 指定端口
PORT=9000 go run main.go

# 指定数据库
DB_PATH=/path/to/db.sqlite go run main.go

# 测试连接
curl http://localhost:8080/health
```

### Skills

```bash
# 查看 Skills
ls skills/*.md

# 验证格式
cat skills/skill-name.md

# 测试加载
go test -run TestSkillLoading
```

## 📖 参考资源

### 官方文档
- [MCP 协议规范](https://modelcontextprotocol.io)
- [AgentSDK 文档](/docs)
- [MCP 工具集成](/docs/content/05.tools/2.builtin/2.mcp.md)
- [Skills 系统](/docs/content/02.core-concepts/9.skills-system.md)

### 示例代码
- [MCP 高级示例](/examples/mcp-advanced/)
- [Skills 高级示例](/examples/skills-advanced/)
- [基础示例](/examples/)

### 社区资源
- [GitHub Repository](https://github.com/wordflowlab/agentsdk)
- [Issues](https://github.com/wordflowlab/agentsdk/issues)
- [Discussions](https://github.com/wordflowlab/agentsdk/discussions)

## 🎯 下一步行动

### 立即开始
1. ✅ 选择一个实战项目（MCP 或 Skills）
2. ✅ 按照 README 运行示例
3. ✅ 理解核心概念
4. ✅ 修改代码进行实验

### 深入学习
1. 📚 阅读完整教程
2. 💻 完成实战练习
3. 🔨 开发自己的项目
4. 📣 分享经验和反馈

### 贡献社区
1. 🐛 报告问题
2. 💡 提出建议
3. 📝 改进文档
4. 🎁 分享你的 MCP Server 和 Skills

## 🏆 成就系统

追踪你的学习进度：

- [ ] 🥉 **入门者** - 成功运行所有示例
- [ ] 🥈 **实践者** - 创建自己的 MCP Server 或 Skill
- [ ] 🥇 **专家** - 完成所有实战练习
- [ ] 🏆 **大师** - 构建生产级应用
- [ ] ⭐ **贡献者** - 为社区做出贡献

---

## 📊 内容统计

- **MCP Server 示例**: 3 个（数据库、GitHub、Multi-Server）
- **Skills**: 3 个（Go 审查、安全审计、技术写作）
- **教程文档**: 4 个
- **代码行数**: ~3000+ 行
- **文档字数**: ~20000+ 字

**最后更新**: 2024-11-18

---

**祝学习愉快！** 🚀

有任何问题，欢迎在 [GitHub](https://github.com/wordflowlab/agentsdk/issues) 提问。

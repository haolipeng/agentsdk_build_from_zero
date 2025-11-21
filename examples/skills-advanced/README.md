# Skills Package 高级实战

这是一个完整的 Skills Package 实战示例，展示如何创建、组织和使用专业的领域知识库。

## 🎯 项目概览

本示例包含：
1. **完整的 Skills Package** - 3 个专业领域的 Skills
2. **实战客户端** - 演示如何使用 Skills
3. **最佳实践** - Skills 设计和组织模式

### 包含的 Skills

| Skill | 触发条件 | 用途 |
|-------|---------|------|
| **go-code-review** | `*.go` 文件 / "代码审查" | Go 代码审查标准 |
| **security-audit** | always / "安全" | OWASP Top 10 安全审计 |
| **technical-writing** | `*.md` 文件 / "文档" | 技术文档写作指南 |

## 🚀 快速开始

### 1. 查看 Skills

```bash
cd examples/skills-advanced/skills-package/skills
ls -la

# 查看具体 Skill 内容
cat go-code-review.md
cat security-audit.md
cat technical-writing.md
```

### 2. 运行演示

```bash
export ANTHROPIC_API_KEY="your_key_here"
cd examples/skills-advanced/client
go run main.go
```

### 3. 预期输出

```
╔═══════════════════════════════════════════════════════════╗
║   AgentSDK - Skills Package Advanced Demo               ║
║   Demonstrates professional Skills integration           ║
╚═══════════════════════════════════════════════════════════╝

✓ Agent created with Skills Package loaded

=== Demo 1: Go Code Review ===

Skill: go-code-review
Description: Review Go code with best practices

Prompt:
请审查以下 Go 代码，检查错误处理、并发安全和性能问题：
[代码示例...]

Response:
我发现以下问题：

1. **SQL 注入漏洞** (高危)
   - 使用字符串拼接构建 SQL 查询
   - 建议：使用参数化查询
   ...

2. **未处理错误** (中危)
   - QueryRow 的错误被忽略
   - 建议：检查并处理所有错误
   ...

3. **并发安全问题** (高危)
   - Counter.count 在并发访问时会发生数据竞争
   - 建议：使用 sync.Mutex 或 atomic 包
   ...

[继续其他演示...]
```

## 📦 Skills Package 结构

```
skills-package/
├── skills/                           # Skills 目录
│   ├── go-code-review.md            # Go 代码审查
│   ├── security-audit.md            # 安全审计
│   └── technical-writing.md         # 技术写作
└── README.md                        # 说明文档
```

### Skill 文件格式

每个 Skill 都是一个 Markdown 文件，包含：

```markdown
---
# YAML 元数据
name: skill-name
description: Skill 描述
allowed-tools: ["Read", "Write"]
triggers:
  - type: keyword
    keywords: ["关键词1", "关键词2"]
  - type: file_pattern
    pattern: "**/*.go"
---

# Skill 内容

详细的知识库内容...
```

## 🎓 学习要点

### 1. Skill 设计原则

#### 单一职责
每个 Skill 专注一个领域：

```
✅ 好的设计
- go-code-review.md (Go 语言审查)
- python-best-practices.md (Python 最佳实践)
- security-audit.md (安全审计)

❌ 不好的设计
- everything.md (包含所有编程语言和所有主题)
```

#### 内容精炼
控制 Skill 大小，避免信息过载：

```
推荐大小：
- 简单规范：500-1000 tokens
- 详细指南：1000-2000 tokens  ✅
- 完整教程：2000-5000 tokens
```

#### 清晰的触发条件

```yaml
# ✅ 明确的触发条件
triggers:
  - type: keyword
    keywords: ["code review", "审查"]
  - type: file_pattern
    pattern: "**/*.go"
  - type: context
    condition: "during /review"

# ❌ 模糊的触发条件
triggers:
  - type: keyword
    keywords: ["code"]  # 太宽泛
```

### 2. 触发机制详解

#### Always 触发
```yaml
# 用于核心规范，始终激活
triggers:
  - type: always

# 适用场景：安全准则、代码规范、必须遵守的原则
```

#### Keyword 触发
```yaml
# 当用户消息包含关键词时激活
triggers:
  - type: keyword
    keywords: ["安全", "security", "漏洞"]

# 适用场景：可选的专业知识
```

#### File Pattern 触发
```yaml
# 当操作特定文件时激活
triggers:
  - type: file_pattern
    pattern: "**/*.go"

# 适用场景：特定语言或文件类型的规范
```

#### Context 触发
```yaml
# 在特定上下文中激活
triggers:
  - type: context
    condition: "during /review"

# 适用场景：特定工作流阶段
```

### 3. 组合使用多个 Skills

Agent 可以同时激活多个相关 Skills：

```go
// 用户输入："请审查这个 Go 文件的安全性"

// Agent 会自动激活：
// 1. go-code-review (通过 keyword "审查")
// 2. security-audit (通过 keyword "安全")

// 两个 Skills 的知识库都会被注入，Agent 获得：
// - Go 语言最佳实践
// - 安全审计清单
```

### 4. 在应用中集成 Skills

#### 基本用法

```go
agentConfig := &types.AgentConfig{
    AgentID: "my-agent",
    SkillsPackageConfig: &types.SkillsPackageConfig{
        Path: "./skills",  // Skills 目录路径
    },
    // ...
}

ag, err := agent.Create(ctx, agentConfig, deps)
```

#### 加载特定 Skills

```go
SkillsPackageConfig: &types.SkillsPackageConfig{
    Path: "./skills",
    EnabledSkills: []string{
        "go-code-review",
        "security-audit",
    },  // 只加载指定的 Skills
}
```

#### 禁用特定 Skills

```go
SkillsPackageConfig: &types.SkillsPackageConfig{
    Path: "./skills",
    DisabledSkills: []string{
        "experimental-feature",
    },  // 排除某些 Skills
}
```

## 🎯 实战场景

### 场景 1: 代码审查助手

```go
prompt := `
请审查以下 Go 代码：

[代码内容...]
`

// Agent 会：
// 1. 激活 go-code-review Skill
// 2. 根据 Skill 中的清单逐项检查
// 3. 提供具体的改进建议
```

### 场景 2: 安全审计

```go
prompt := `
对这个 API 端点进行安全审计：

[代码内容...]
`

// Agent 会：
// 1. 激活 security-audit Skill
// 2. 检查 OWASP Top 10
// 3. 识别潜在漏洞
// 4. 提供修复建议
```

### 场景 3: 文档生成

```go
prompt := `
为这个函数编写 API 文档：

func ProcessData(input []byte) (*Result, error)
`

// Agent 会：
// 1. 激活 technical-writing Skill
// 2. 按照文档模板生成
// 3. 包含参数、返回值、示例等
```

### 场景 4: 多Skill协作

```go
prompt := `
请审查这段代码的安全性，
并为它编写文档
`

// Agent 会：
// 1. 同时激活 go-code-review 和 security-audit
// 2. 进行全面的代码审查
// 3. 激活 technical-writing
// 4. 生成规范的文档
```

## 📊 Skills vs 其他扩展方式

| 特性 | Skills | Custom Tools | Slash Commands |
|------|--------|--------------|----------------|
| **用途** | 知识注入 | 执行操作 | 快捷指令 |
| **触发** | 自动/关键词 | Agent 调用 | 用户输入 |
| **格式** | Markdown | Go 代码 | Markdown |
| **适用** | 领域知识 | 文件操作 | 快速启动 |
| **修改** | 无需重编译 | 需要重编译 | 无需重编译 |

## 🔧 高级技巧

### 1. Skills 版本管理

```bash
# 使用 Git 管理 Skills
skills/
├── v1/
│   ├── go-code-review.md
│   └── security-audit.md
└── v2/
    ├── go-code-review.md  # 更新版本
    └── security-audit.md

# 配置不同版本
SkillsPackageConfig: &types.SkillsPackageConfig{
    Path: "./skills/v2",  // 使用 v2
}
```

### 2. 远程 Skills 加载

```go
// 从 OSS 加载
SkillsPackageConfig: &types.SkillsPackageConfig{
    Path: "oss://my-bucket/skills/",
}

// 从 S3 加载
SkillsPackageConfig: &types.SkillsPackageConfig{
    Path: "s3://my-bucket/skills/",
}

// 从 HTTP 加载
SkillsPackageConfig: &types.SkillsPackageConfig{
    Path: "https://cdn.example.com/skills/",
}
```

### 3. 动态 Skills 注入

```go
// 根据用户角色加载不同 Skills
func CreateAgentForRole(role string) (*agent.Agent, error) {
    skillsPath := fmt.Sprintf("./skills/%s", role)

    config := &types.AgentConfig{
        SkillsPackageConfig: &types.SkillsPackageConfig{
            Path: skillsPath,
        },
    }

    return agent.Create(ctx, config, deps)
}

// 用法：
developerAgent := CreateAgentForRole("developer")
reviewerAgent := CreateAgentForRole("reviewer")
```

### 4. Skills 性能优化

```go
// 启用缓存
SkillsPackageConfig: &types.SkillsPackageConfig{
    Path:         "./skills",
    CacheEnabled: true,
    CacheTTL:     30 * time.Minute,
}

// 预加载常用 Skills
func WarmupSkills(loader *skills.Loader) {
    commonSkills := []string{
        "go-code-review",
        "security-audit",
    }

    for _, name := range commonSkills {
        loader.LoadByName(ctx, name)
    }
}
```

## 🧪 测试 Skills

### 单元测试

```go
func TestSkillLoading(t *testing.T) {
    loader, _ := skills.NewLoader(&types.SkillsPackageConfig{
        Path: "./skills",
    })

    skill, err := loader.LoadByName(ctx, "go-code-review")
    assert.NoError(t, err)
    assert.Equal(t, "go-code-review", skill.Name)
    assert.Contains(t, skill.Content, "错误处理")
}
```

### 集成测试

```go
func TestSkillActivation(t *testing.T) {
    ag := createTestAgent()

    // 测试 keyword 触发
    result, _ := ag.Chat(ctx, "请帮我代码审查")

    // 验证 Skill 被激活
    assert.Contains(t, result.DebugInfo, "go-code-review")
}
```

## 📚 相关资源

- [Skills 核心概念](/docs/content/02.core-concepts/9.skills-system.md)
- [Skills 最佳实践](/docs/content/15.best-practices/skills.md)
- [MCP 高级实战](../mcp-advanced/)

---

**下一步**：创建你自己的 Skills Package，为你的领域注入专业知识！

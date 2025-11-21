---
name: technical-writing
description: 技术文档写作指南，包括 README、API 文档、教程等
allowed-tools: ["Read", "Write"]
triggers:
  - type: keyword
    keywords: ["文档", "documentation", "readme", "写作", "writing"]
  - type: file_pattern
    pattern: "**/*.md"
---

# 技术文档写作指南

## 📝 README 结构

### 必需部分
1. **项目标题和描述**
2. **快速开始** (Quick Start)
3. **安装说明** (Installation)
4. **使用示例** (Usage)
5. **贡献指南** (Contributing)
6. **许可证** (License)

### 推荐结构

```markdown
# 项目名称

简短的项目描述（1-2 句话）

[![Build Status](badge-url)](link)
[![Coverage](badge-url)](link)
[![License](badge-url)](link)

## 特性

- ✅ 特性 1
- ✅ 特性 2
- ✅ 特性 3

## 快速开始

\`\`\`bash
# 安装
npm install package-name

# 使用
import { feature } from 'package-name'
\`\`\`

## 安装

详细的安装步骤...

## 使用指南

### 基本用法

代码示例...

### 高级用法

更复杂的示例...

## API 文档

### `functionName(param)`

参数说明、返回值、示例...

## 贡献

欢迎贡献！请查看 [CONTRIBUTING.md](CONTRIBUTING.md)

## 许可证

MIT License - 详见 [LICENSE](LICENSE)
```

## ✍️ 写作原则

### 1. 清晰简洁
- ✅ 使用主动语态
- ✅ 短句子（< 20 words)
- ✅ 一句话一个观点
- ❌ 避免行话和术语（或解释它们）

**示例：**
```markdown
❌ The utilization of this methodology facilitates the enhancement of performance metrics
✅ This approach improves performance

❌ Upon completion of the installation process, the user should proceed to...
✅ After installing, run...
```

### 2. 结构化内容
- 使用标题层级
- 使用列表和表格
- 添加代码块
- 使用视觉元素（emoji、图表）

### 3. 用户导向
- 从用户角度写作
- 解答"为什么"和"如何做"
- 提供实际例子
- 预见常见问题

## 📖 API 文档模板

```markdown
## `functionName(param1, param2)`

简短描述函数功能。

### 参数

| 名称 | 类型 | 必需 | 描述 |
|------|------|------|------|
| `param1` | `string` | ✅ | 第一个参数的描述 |
| `param2` | `number` | ❌ | 第二个参数（可选） |

### 返回值

`Promise<Result>` - 返回值描述

### 示例

\`\`\`javascript
const result = await functionName('value', 42)
console.log(result)
// Output: { ... }
\`\`\`

### 错误

| 错误类型 | 条件 |
|----------|------|
| `InvalidInputError` | 当 param1 为空 |
| `TimeoutError` | 当操作超时 |

### 另见

- [`relatedFunction`](#relatedfunction)
- [相关概念](#concept)
```

## 🎓 教程写作

### 教程结构
1. **目标** - 读者将学到什么
2. **前置要求** - 需要的知识/工具
3. **步骤** - 分步指导
4. **验证** - 如何确认成功
5. **下一步** - 后续学习建议

### 示例

```markdown
# 构建你的第一个 REST API

## 你将学到
- 如何设置 Express 服务器
- 如何创建 CRUD 端点
- 如何连接数据库

## 前置要求
- Node.js 14+ 已安装
- 基本的 JavaScript 知识
- 已安装 MongoDB

## 步骤

### 1. 创建项目

\`\`\`bash
mkdir my-api && cd my-api
npm init -y
\`\`\`

**解释**: 这创建了新目录和 package.json

### 2. 安装依赖

\`\`\`bash
npm install express mongoose
\`\`\`

[继续其他步骤...]

## 验证

运行 `npm test` 应该显示所有测试通过。

## 下一步

- 添加认证: [查看教程](#auth-tutorial)
- 部署应用: [查看指南](#deploy-guide)
```

## 🎨 格式化技巧

### 代码块

````markdown
```language
code here
```
````

支持的语言: `javascript`, `python`, `go`, `bash`, `json`, `yaml`

### 强调

```markdown
**粗体** - 重要内容
*斜体* - 术语或引用
`代码` - 代码、命令、文件名
> 引用 - 注意事项或引用
```

### 链接

```markdown
[链接文字](url) - 外部链接
[内部链接](#section) - 跳转到章节
[相对链接](./other-file.md) - 本地文件
```

### 表格

```markdown
| 左对齐 | 居中 | 右对齐 |
|:-------|:----:|-------:|
| 内容   | 内容 | 内容   |
```

## ✅ 检查清单

### 写作前
- [ ] 明确目标受众
- [ ] 确定文档类型
- [ ] 列出要涵盖的要点

### 写作中
- [ ] 使用清晰的标题
- [ ] 添加代码示例
- [ ] 包含截图/图表
- [ ] 使用列表和表格

### 写作后
- [ ] 检查拼写和语法
- [ ] 测试所有代码示例
- [ ] 验证所有链接
- [ ] 请他人审阅

## 📚 参考
- [Google Developer Documentation Style Guide](https://developers.google.com/style)
- [Microsoft Writing Style Guide](https://docs.microsoft.com/en-us/style-guide/)

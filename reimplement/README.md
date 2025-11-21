# AgentSDK 从零重新实现计划

> 针对Go熟练者、AI零基础学习者的实施路线图

## 📋 项目概览

**AgentSDK** 是一个企业级AI Agent开发框架：
- **代码规模**: 44,607行Go代码，178个源文件
- **技术栈**: Go 1.24 + PostgreSQL + Docker + OpenTelemetry
- **AI模型**: 支持15+个提供商（Anthropic、OpenAI、DeepSeek等）
- **核心特性**: 三层记忆系统、事件驱动架构、中间件系统、沙箱隔离

## 🎯 总体时间规划

### 必备阶段（最小可用系统）- 8-10周

| 阶段 | 时间 | 文档 | 状态 |
|------|------|------|------|
| Week 1-2 | AI基础速成 | [week01-02-ai-basics.md](week01-02-ai-basics.md) | ⏳ 待开始 |
| Week 3 | 快速搭建骨架 | [week03-skeleton.md](week03-skeleton.md) | ⏳ 待开始 |
| Week 4 | 工具系统 | [week04-tools.md](week04-tools.md) | ⏳ 待开始 |
| Week 5 | Provider实现 | [week05-provider.md](week05-provider.md) | ⏳ 待开始 |
| Week 6-7 | Agent核心 | [week06-07-agent-core.md](week06-07-agent-core.md) | ⏳ 待开始 |
| Week 8-10 | 测试优化 | [week08-10-polish.md](week08-10-polish.md) | ⏳ 待开始 |

### 高级功能（可选）- 额外4-6周
- 中间件系统（洋葱模型）
- 多Agent协作
- 三层记忆系统
- 数据库持久化
- OpenTelemetry可观测性

## 🚀 快速开始

### 立即行动（第1天）

```bash
# 1. 创建项目目录
mkdir -p myagentsdk
cd myagentsdk
go mod init github.com/yourname/myagentsdk

# 2. 创建目录结构
mkdir -p pkg/{types,events,sandbox,store,tools,provider,agent}
mkdir -p examples
mkdir -p test

# 3. 注册Anthropic账号
# 访问 https://console.anthropic.com/
# 获取API Key（免费$5额度）

# 4. 测试API
export ANTHROPIC_API_KEY=sk-ant-xxx
curl https://api.anthropic.com/v1/messages \
  -H "x-api-key: $ANTHROPIC_API_KEY" \
  -H "anthropic-version: 2023-06-01" \
  -H "content-type: application/json" \
  -d '{
    "model": "claude-3-5-sonnet-20241022",
    "max_tokens": 1024,
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

### 开始学习

1. 阅读 [Week 1-2: AI基础速成](week01-02-ai-basics.md)
2. 完成每日任务
3. 记录学习日志（见下方模板）

## 📚 文档结构

```
reimplement/
├── README.md                      # 本文件 - 总览
├── week01-02-ai-basics.md         # Week 1-2: AI基础学习
├── week03-skeleton.md             # Week 3: 搭建骨架（阶段1-4）
├── week04-tools.md                # Week 4: 工具系统（阶段5）
├── week05-provider.md             # Week 5: Provider实现（阶段6）
├── week06-07-agent-core.md        # Week 6-7: Agent核心（阶段7）
├── week08-10-polish.md            # Week 8-10: 测试优化
├── resources.md                   # 学习资源汇总
└── learning-log-template.md       # 学习日志模板
```

## 🎯 你的优势（Go熟练者）

✅ **已掌握的技能**：
- 并发控制（goroutine、channel、sync）
- 接口设计和多态
- 错误处理模式
- HTTP客户端编程
- 文件系统操作
- 命令执行（os/exec）

⚡ **加速点**：
- 类型系统：3-4天（原计划1-2周）
- 事件总线：2-3天（原计划1周）
- 沙箱层：1周（原计划2周）
- 存储层：2-3天（原计划1周）

## 🔥 需要重点学习的新知识

1. **LLM基础概念**
   - Token、Temperature、Context Window
   - Prompt Engineering
   - System Prompt vs User Prompt

2. **工具调用机制**
   - Function Calling / Tool Use
   - JSON Schema定义
   - 多轮对话流程

3. **Agent架构**
   - ReAct模式（Reasoning + Acting）
   - 事件驱动设计
   - 上下文窗口管理

4. **LLM API特性**
   - 流式响应（SSE格式）
   - 消息格式转换
   - 错误处理和重试

## 📊 进度跟踪

### Week 1-2: AI基础 ⏳
- [ ] Day 1: 注册Anthropic账号，成功调用API
- [ ] Day 2-3: 手写100行简单Agent（无框架）
- [ ] Day 4-5: 添加工具调用支持
- [ ] Day 6-7: 理解ReAct框架

### Week 3: 快速骨架 ⏳
- [ ] Day 1-2: 类型系统（Message、Event、Config）
- [ ] Day 3: 事件总线（EventBus）
- [ ] Day 4-5: 沙箱层（Sandbox、LocalFS）
- [ ] Day 6-7: 存储层（Store）

### Week 4: 工具系统 ⏳
- [ ] 工具接口和注册表
- [ ] 工具执行器
- [ ] 3个内置工具（fs_read、fs_write、bash_run）
- [ ] JSON Schema验证

### Week 5: Provider ⏳
- [ ] Provider接口定义
- [ ] Anthropic Provider实现
- [ ] 流式响应处理
- [ ] 消息格式转换

### Week 6-7: Agent核心 ⏳
- [ ] Agent结构和创建流程
- [ ] 消息处理管道
- [ ] 工具执行循环
- [ ] 状态持久化
- [ ] 事件发布

### Week 8-10: 测试优化 ⏳
- [ ] 集成测试
- [ ] 性能优化
- [ ] 文档完善
- [ ] 示例项目

## 📖 学习资源

详见 [resources.md](resources.md)

**必读**：
- [Anthropic Messages API](https://docs.anthropic.com/claude/reference/messages_post)
- [Anthropic Tool Use Guide](https://docs.anthropic.com/claude/docs/tool-use)
- [ReAct论文](https://arxiv.org/abs/2210.03629)

**推荐**：
- [Google Context Engineering白皮书](https://cloud.google.com/blog/products/ai-machine-learning/context-engineering-for-ai-agents)
- [LangChain概念指南](https://python.langchain.com/docs/concepts/)

## 🎓 学习日志

建议使用 [learning-log-template.md](learning-log-template.md) 记录每日学习进度。

**示例**：
```markdown
# 学习日志 - 2025-01-XX

## 今日成就
- ✅ 成功调用Anthropic API
- ✅ 理解了Token概念
- ✅ 完成了第一个简单对话

## 新知识点
1. **Token**: 不是字符！"Hello World" ≈ 2 tokens
2. **Context Window**: Claude有200k tokens限制
3. **消息格式**: messages数组，每条消息有role和content

## 遇到的问题
- API调用返回401错误 → 检查API Key是否正确设置
- 中文token计数不准确 → 中文1个字≈1-2 tokens

## 明天计划
- [ ] 手写第一个简单Agent
- [ ] 实现多轮对话记忆
```

## ⚠️ 常见问题

### Q1: 时间估算准确吗？
**A**: 针对Go熟练者的保守估计。如果你：
- Go经验3年+ → 可能提前1-2周完成
- 每天投入4小时+ → 可能提前2-3周完成

### Q2: 可以跳过某些阶段吗？
**A**: 不建议。阶段有严格依赖关系：
```
类型系统 → 事件总线 → 沙箱 → 存储 → 工具 → Provider → Agent
```

### Q3: 如何验证每个阶段？
**A**: 每个阶段都有：
- ✅ 验收标准
- ✅ Demo代码
- ✅ 单元测试要求

### Q4: 遇到问题怎么办？
**A**:
1. 查看AgentSDK源码 `/home/work/agentsdk/pkg/...`
2. 运行AgentSDK示例 `/home/work/agentsdk/examples/...`
3. 阅读周文档中的"常见坑"部分
4. 对比你的实现和AgentSDK源码

## 🎯 成功标准

### 最小可用系统（Week 7结束）
- [ ] 能够创建Agent并进行对话
- [ ] 支持3个内置工具
- [ ] 流式文本输出正常
- [ ] 工具调用循环正确
- [ ] 事件系统工作正常
- [ ] 状态持久化和恢复
- [ ] 单元测试覆盖率>70%

### 生产级系统（Week 10结束）
- [ ] 中间件系统可扩展
- [ ] 多Provider支持
- [ ] 完整的错误处理
- [ ] 性能基准达标
- [ ] 文档完善
- [ ] 测试覆盖率>80%

## 📞 获取帮助

**AgentSDK资源**：
- 源码：`/home/work/agentsdk/pkg/...`
- 示例：`/home/work/agentsdk/examples/...`
- 文档：`/home/work/agentsdk/docs/content/...`

**官方文档**：
- Anthropic: https://docs.anthropic.com/
- Go语言: https://go.dev/doc/

## 📅 下一步

**今天就开始**：
1. ✅ 创建项目目录
2. ✅ 注册Anthropic账号
3. ✅ 阅读 [Week 1-2: AI基础](week01-02-ai-basics.md)
4. ✅ 完成Day 1任务

祝你学习顺利！这将是一段充满挑战但极具价值的旅程。🚀

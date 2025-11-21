# 学习资源汇总

> 从AI零基础到Agent开发高手的完整学习路径

## 📚 AI基础（Week 1-2必读）

### 官方文档（最重要！）
1. **Anthropic Docs** ⭐⭐⭐⭐⭐
   - [Messages API Reference](https://docs.anthropic.com/claude/reference/messages_post)
   - [Tool Use Guide](https://docs.anthropic.com/claude/docs/tool-use)
   - [Prompt Engineering](https://docs.anthropic.com/claude/docs/prompt-engineering)
   - [Model Overview](https://docs.anthropic.com/claude/docs/models-overview)
   - 时间：6-8小时通读

2. **OpenAI Docs** ⭐⭐⭐⭐
   - [Function Calling](https://platform.openai.com/docs/guides/function-calling)
   - [Prompt Engineering](https://platform.openai.com/docs/guides/prompt-engineering)
   - [Tokenizer Tool](https://platform.openai.com/tokenizer)

### 在线教程
3. **Anthropic Prompt Library** ⭐⭐⭐⭐
   - https://docs.anthropic.com/claude/page/prompts
   - 50+个实用Prompt示例
   - 时间：3-4小时浏览

4. **DeepLearning.AI - ChatGPT Prompt Engineering** ⭐⭐⭐⭐
   - https://www.deeplearning.ai/short-courses/chatgpt-prompt-engineering-for-developers/
   - 免费课程，1-2小时
   - 吴恩达教授主讲

### 实践工具
- [Anthropic Console](https://console.anthropic.com/workbench)
- [OpenAI Playground](https://platform.openai.com/playground)
- [PromptPerfect](https://promptperfect.jina.ai/)

---

## 📖 Agent架构（Week 2必读）

### 核心论文
1. **ReAct: Reasoning and Acting** ⭐⭐⭐⭐⭐
   - [论文链接](https://arxiv.org/abs/2210.03629)
   - 只需阅读：Introduction, Examples, Conclusion
   - 时间：1小时
   - **为什么重要**：AgentSDK的核心循环基于ReAct

2. **Google Context Engineering for AI Agents** ⭐⭐⭐⭐⭐
   - [白皮书](https://cloud.google.com/blog/products/ai-machine-learning/context-engineering-for-ai-agents)
   - AgentSDK的设计蓝图
   - 时间：2-3小时

### 框架文档
3. **LangChain Conceptual Guide** ⭐⭐⭐⭐
   - https://python.langchain.com/docs/concepts/
   - 理解Agent、Tool、Memory等概念
   - 时间：2-3小时

4. **Semantic Kernel Docs** ⭐⭐⭐
   - https://learn.microsoft.com/en-us/semantic-kernel/
   - 微软的Agent框架
   - 时间：1-2小时浏览

---

## 🔧 Go语言（已掌握，参考用）

### 官方资源
1. **Go Tour**
   - https://go.dev/tour/
   - 互动式教程

2. **Effective Go**
   - https://go.dev/doc/effective_go
   - Go最佳实践

3. **Go by Example**
   - https://gobyexample.com/
   - 代码示例库

### 进阶主题
4. **并发编程**
   - [Concurrency in Go](https://www.oreilly.com/library/view/concurrency-in-go/9781491941294/)
   - goroutine、channel深入

5. **设计模式**
   - https://github.com/tmrts/go-patterns
   - Go语言设计模式

---

## 🏗️ 系统设计

### 事件驱动架构
1. **Event-Driven Architecture**
   - [Martin Fowler's Blog](https://martinfowler.com/articles/201701-event-driven.html)
   - 理解事件总线设计

### 微服务设计
2. **Designing Data-Intensive Applications**
   - 《设计数据密集型应用》
   - 第11章：Stream Processing

---

## 🧪 实战资源

### AgentSDK相关
1. **AgentSDK源码** ⭐⭐⭐⭐⭐
   - 路径：`/home/work/agentsdk/pkg/`
   - 重点阅读：
     - `pkg/agent/processor.go` - 核心循环
     - `pkg/events/bus.go` - 事件总线
     - `pkg/provider/anthropic.go` - Provider实现
     - `pkg/tools/executor.go` - 工具执行器

2. **AgentSDK示例** ⭐⭐⭐⭐
   - 路径：`/home/work/agentsdk/examples/`
   - 31个完整示例

3. **AgentSDK文档** ⭐⭐⭐⭐
   - 路径：`/home/work/agentsdk/docs/content/`
   - 完整技术文档

### 开源项目
4. **Anthropic Cookbook**
   - https://github.com/anthropics/anthropic-cookbook
   - 官方示例代码

5. **LangChain**
   - https://github.com/langchain-ai/langchain
   - 最流行的Agent框架（Python）

6. **Semantic Kernel**
   - https://github.com/microsoft/semantic-kernel
   - 微软的Agent框架（C#/.NET）

---

## 🎓 书籍推荐

### AI相关
1. **《Large Language Models》**
   - Hugging Face免费电子书
   - https://huggingface.co/blog/llm

2. **《Prompt Engineering Guide》**
   - https://www.promptingguide.ai/
   - 全面的Prompt工程指南

### Go相关（已掌握）
3. **《Go程序设计语言》**
   - The Go Programming Language
   - Alan A. A. Donovan, Brian W. Kernighan

4. **《Concurrency in Go》**
   - Katherine Cox-Buday
   - 并发编程深入

### 架构相关
5. **《设计数据密集型应用》**
   - Designing Data-Intensive Applications
   - Martin Kleppmann

6. **《微服务设计》**
   - Building Microservices
   - Sam Newman

---

## 🎬 视频教程

### AI基础
1. **Andrej Karpathy - Intro to Large Language Models**
   - https://www.youtube.com/watch?v=zjkBMFhNj_g
   - 1小时，LLM基础入门

2. **DeepLearning.AI - LangChain for LLM App Development**
   - https://www.deeplearning.ai/short-courses/langchain-for-llm-application-development/
   - 免费，1-2小时

### Agent开发
3. **Building AI Agents with Anthropic Claude**
   - Anthropic官方教程
   - https://www.anthropic.com/

---

## 🔬 研究资源

### 重要论文
1. **ReAct** (2022)
   - https://arxiv.org/abs/2210.03629
   - Reasoning + Acting

2. **Toolformer** (2023)
   - https://arxiv.org/abs/2302.04761
   - 教LLM使用工具

3. **MemGPT** (2023)
   - https://arxiv.org/abs/2310.08560
   - 虚拟上下文管理

### 技术博客
4. **Anthropic Blog**
   - https://www.anthropic.com/research
   - Claude技术细节

5. **OpenAI Blog**
   - https://openai.com/blog/
   - GPT最新进展

---

## 🛠️ 开发工具

### API测试
- **curl** - 命令行HTTP客户端
- **Postman** - GUI API测试工具
- **httpie** - 更友好的curl替代品

### 调试工具
- **Delve** - Go调试器
- **dlv debug** - 断点调试

### 性能分析
- **pprof** - Go性能分析
- **go-torch** - 火焰图
- **benchstat** - 基准测试对比

---

## 📊 学习路径建议

### Phase 1: AI基础（Week 1-2）
```
Day 1-2:  Anthropic Docs (Messages API + Tool Use)
Day 3-4:  动手实践（curl + Go调用）
Day 5-6:  Prompt Engineering Guide
Day 7-8:  ReAct论文
Day 9-14: 手写简单Agent
```

### Phase 2: 系统实现（Week 3-7）
```
Week 3:   类型系统 + 事件总线
Week 4:   工具系统
Week 5:   Provider实现
Week 6-7: Agent核心
```

每完成一个模块，立即对比AgentSDK源码。

### Phase 3: 深入优化（Week 8-10）
```
Week 8:   测试完善
Week 9:   性能优化
Week 10:  文档编写
```

---

## 🎯 每日学习计划模板

### Week 1-2（AI基础）
```
上午（1.5小时）：
- 阅读文档/论文
- 做笔记

下午（1小时）：
- 动手实践
- 运行示例代码

晚上（0.5小时）：
- 总结今日学习
- 写学习日志
```

### Week 3-10（系统实现）
```
上午（2小时）：
- 编写代码

下午（1.5小时）：
- 编写测试
- 调试运行

晚上（0.5小时）：
- 对比AgentSDK源码
- 学习改进
```

---

## 🔍 关键概念速查

### AI术语
| 术语 | 定义 | 重要性 |
|------|------|--------|
| **Token** | LLM处理的最小单位 | ⭐⭐⭐⭐⭐ |
| **Context Window** | 模型能处理的最大Token数 | ⭐⭐⭐⭐⭐ |
| **Temperature** | 控制输出随机性 | ⭐⭐⭐⭐ |
| **Tool Calling** | LLM调用外部工具 | ⭐⭐⭐⭐⭐ |
| **ReAct** | 推理+行动循环 | ⭐⭐⭐⭐⭐ |
| **Prompt Engineering** | 优化提示词 | ⭐⭐⭐⭐ |

### 架构术语
| 术语 | 定义 | 重要性 |
|------|------|--------|
| **Event-Driven** | 事件驱动架构 | ⭐⭐⭐⭐⭐ |
| **Pub-Sub** | 发布-订阅模式 | ⭐⭐⭐⭐ |
| **Sandbox** | 沙箱隔离执行 | ⭐⭐⭐⭐ |
| **Middleware** | 中间件 | ⭐⭐⭐ |
| **Persistence** | 状态持久化 | ⭐⭐⭐⭐ |

---

## 💡 学习技巧

### 1. 主动学习
- ❌ 只看文档
- ✅ 边看边写代码

### 2. 对比学习
- ❌ 闭门造车
- ✅ 实现后对比AgentSDK源码

### 3. 测试驱动
- ❌ 代码写完再测试
- ✅ 先写测试再写实现

### 4. 循序渐进
- ❌ 跳过基础直接写Agent
- ✅ 按周计划逐步推进

### 5. 记录总结
- ❌ 学完就忘
- ✅ 每天写学习日志

---

## 🆘 遇到问题时

### 调试顺序
1. **阅读错误信息** - 90%的问题错误信息已经说明
2. **查看日志** - 打印关键变量
3. **单元测试** - 隔离问题
4. **对比源码** - 看AgentSDK怎么做的
5. **搜索问题** - Google/Stack Overflow

### 常见问题资源
- AgentSDK Issues: https://github.com/wordflowlab/agentsdk/issues
- Anthropic Community: https://community.anthropic.com/
- Go Forum: https://forum.golangbridge.org/

---

## 🎉 学习完成后

### 继续深入
1. 实现高级功能（中间件、记忆系统）
2. 贡献开源项目
3. 构建自己的Agent应用
4. 分享学习经验

### 职业发展
- AI Agent开发工程师
- LLM应用工程师
- AI系统架构师

---

**祝你学习顺利！🚀**

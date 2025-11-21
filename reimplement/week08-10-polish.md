# Week 8-10: 测试与优化

> 完善测试、优化性能、编写文档

## 📅 时间规划
- **总时长**: 2-3周
- **目标**: 达到生产可用标准

## 🎯 本周目标
- ✅ 完善单元测试
- ✅ 集成测试覆盖
- ✅ 性能优化
- ✅ 文档完善
- ✅ 示例项目

---

## 📚 Week 8: 测试完善

### 单元测试覆盖

**目标覆盖率**: 80%+

```bash
# 检查测试覆盖率
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

### 关键模块测试

#### 1. EventBus并发测试

```go
func TestEventBusConcurrency(t *testing.T) {
	bus := events.NewEventBus()
	
	// 10个并发订阅者
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ch := bus.Subscribe([]types.ChannelProgress)
			for range ch {
				// 消费事件
			}
		}()
	}
	
	// 并发发布1000个事件
	for i := 0; i < 1000; i++ {
		go bus.EmitProgress(&types.ProgressTextChunkEvent{Delta: "test"})
	}
	
	// 测试race condition
}
```

运行race detector:
```bash
go test -race ./pkg/events/...
```

#### 2. 沙箱安全测试

```go
func TestSandboxSecurity(t *testing.T) {
	testCases := []struct {
		path      string
		shouldErr bool
	}{
		{"test.txt", false},
		{"./test.txt", false},
		{"../etc/passwd", true},
		{"/etc/passwd", true},
		{"../../secret", true},
	}
	
	sb := sandbox.NewLocalSandbox("./workspace", true)
	
	for _, tc := range testCases {
		_, err := sb.FS().Read(context.Background(), tc.path)
		hasErr := (err != nil && strings.Contains(err.Error(), "outside sandbox"))
		
		if tc.shouldErr && !hasErr {
			t.Errorf("Path %s should be rejected", tc.path)
		}
	}
}
```

#### 3. Agent端到端测试

```go
func TestAgentMultiRoundConversation(t *testing.T) {
	agent := createTestAgent(t)
	
	// 第1轮：设置上下文
	resp, _ := agent.Chat(ctx, "我叫Alice")
	
	// 第2轮：测试记忆
	resp, _ := agent.Chat(ctx, "我叫什么名字？")
	assert.Contains(t, resp, "Alice")
	
	// 第3轮：工具调用
	resp, _ := agent.Chat(ctx, "创建hello.txt文件")
	
	// 验证文件存在
	content, _ := os.ReadFile("./workspace/hello.txt")
	assert.NotEmpty(t, content)
}
```

---

## 📚 Week 9: 性能优化

### 性能基准测试

```go
func BenchmarkEventBusEmit(b *testing.B) {
	bus := events.NewEventBus()
	event := &types.ProgressTextChunkEvent{Delta: "test"}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus.EmitProgress(event)
	}
}

func BenchmarkToolExecution(b *testing.B) {
	executor := setupExecutor()
	ctx := context.Background()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		executor.Execute(ctx, types.ToolCall{
			Name: "fs_read",
			Arguments: map[string]interface{}{"path": "test.txt"},
		}, toolCtx)
	}
}
```

运行基准测试：
```bash
go test -bench=. -benchmem ./...
```

### 优化要点

#### 1. 减少内存分配

```go
// 优化前
func (a *Agent) getMessages() []types.Message {
	return a.messages // 返回切片会复制
}

// 优化后
func (a *Agent) getMessages() []types.Message {
	a.mu.RLock()
	defer a.mu.RUnlock()
	
	result := make([]types.Message, len(a.messages))
	copy(result, a.messages)
	return result
}
```

#### 2. 使用sync.Pool

```go
var bufferPool = sync.Pool{
	New: func() interface{} {
		return new(bytes.Buffer)
	},
}

func process() {
	buf := bufferPool.Get().(*bytes.Buffer)
	defer bufferPool.Put(buf)
	buf.Reset()
	
	// 使用buf...
}
```

#### 3. 上下文压缩

```go
func (a *Agent) compressIfNeeded() {
	totalTokens := a.estimateTokens()
	
	if totalTokens > 150000 {
		// 总结前50条消息
		summary := a.summarizeMessages(a.messages[:50])
		
		a.messages = append(
			[]types.Message{{Role: types.RoleUser, Content: summary}},
			a.messages[50:]...,
		)
	}
}
```

---

## 📚 Week 10: 文档与示例

### 编写README

```markdown
# MyAgentSDK

一个轻量级的AI Agent开发框架。

## 特性

- 🚀 简单易用的API
- 🔧 可扩展的工具系统
- 🔒 沙箱安全执行
- 💾 状态持久化
- 📊 事件驱动架构

## 快速开始

​```go
package main

import (
	"context"
	"fmt"
	"github.com/yourname/myagentsdk/pkg/agent"
	"github.com/yourname/myagentsdk/pkg/types"
)

func main() {
	ag, _ := agent.Create(context.Background(), &types.AgentConfig{
		ModelConfig: &types.ModelConfig{
			Provider: "anthropic",
			APIKey:   "sk-ant-xxx",
		},
	}, deps)

	resp, _ := ag.Chat(context.Background(), "Hello!")
	fmt.Println(resp)
}
​```

## 文档

- [快速开始](docs/quickstart.md)
- [核心概念](docs/concepts.md)
- [API参考](docs/api.md)

## 示例

- [简单对话](examples/simple_chat/)
- [工具调用](examples/tool_calling/)
- [流式输出](examples/streaming/)
```

### 创建示例项目

#### examples/simple_chat/main.go

```go
package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	
	"github.com/yourname/myagentsdk/pkg/agent"
	"github.com/yourname/myagentsdk/pkg/types"
)

func main() {
	ag, err := agent.Create(context.Background(), &types.AgentConfig{
		ModelConfig: &types.ModelConfig{
			Provider: "anthropic",
			APIKey:   os.Getenv("ANTHROPIC_API_KEY"),
		},
	}, setupDeps())
	
	if err != nil {
		panic(err)
	}
	
	fmt.Println("Agent已启动！输入'quit'退出")
	scanner := bufio.NewScanner(os.Stdin)
	
	for {
		fmt.Print("\n你: ")
		if !scanner.Scan() {
			break
		}
		
		input := strings.TrimSpace(scanner.Text())
		if input == "quit" {
			break
		}
		
		resp, err := ag.Chat(context.Background(), input)
		if err != nil {
			fmt.Printf("错误: %v\n", err)
			continue
		}
		
		fmt.Printf("\nAgent: %s\n", resp)
	}
}
```

#### examples/streaming/main.go

```go
package main

import (
	"context"
	"fmt"
	
	"github.com/yourname/myagentsdk/pkg/agent"
	"github.com/yourname/myagentsdk/pkg/types"
)

func main() {
	ag, _ := createAgent()
	
	eventCh, _ := ag.StreamChat(context.Background(), "写一篇短文")
	
	for event := range eventCh {
		switch e := event.(type) {
		case *types.ProgressTextChunkEvent:
			fmt.Print(e.Delta)
		case *types.ProgressToolStartEvent:
			fmt.Printf("\n[调用工具: %s]\n", e.ToolName)
		}
	}
}
```

---

## 📚 对比学习

### 查看AgentSDK源码

在完成你的实现后，对比AgentSDK源码：

```bash
cd /home/work/agentsdk

# 对比Agent核心循环
diff your_code/pkg/agent/processor.go pkg/agent/processor.go

# 学习他们的错误处理
cat pkg/agent/agent.go | grep "error"

# 学习他们的并发控制
cat pkg/events/bus.go | grep "sync"
```

### 发现差距

重点对比：
1. **错误处理**: 他们如何优雅处理各种错误？
2. **并发控制**: 锁的粒度如何把握？
3. **接口设计**: 哪些地方可以更灵活？
4. **测试覆盖**: 他们测试了哪些边界情况？

---

## 🎯 Week 8-10 检查清单

### Week 8: 测试
- [ ] 单元测试覆盖率>80%
- [ ] Race detector无报错
- [ ] 边界情况测试完善
- [ ] 集成测试通过

### Week 9: 性能
- [ ] 基准测试建立
- [ ] 内存分配优化
- [ ] 上下文压缩实现
- [ ] 性能满足要求

### Week 10: 文档
- [ ] README完善
- [ ] API文档完成
- [ ] 3个示例项目
- [ ] 代码注释完善

---

## 🎉 最终验收

### 功能验收
- [ ] 能够创建Agent并对话
- [ ] 支持3个内置工具
- [ ] 流式输出正常
- [ ] 工具调用循环正确
- [ ] 事件系统工作正常
- [ ] 状态持久化和恢复

### 质量验收
- [ ] 测试覆盖率>80%
- [ ] 无已知bug
- [ ] 性能满足预期
- [ ] 文档完善
- [ ] 代码风格一致

---

## 🚀 下一步方向

完成基础版本后，可以考虑：

### 高级功能
1. **中间件系统**（1周）
   - 洋葱模型设计
   - Summarization中间件
   - PII脱敏中间件

2. **多Agent协作**（1周）
   - AgentPool
   - SubAgent委派

3. **记忆系统**（2周）
   - Working Memory
   - Semantic Memory
   - Memory Provenance

4. **数据库持久化**（1周）
   - PostgreSQL Session
   - MySQL Session

5. **可观测性**（1周）
   - OpenTelemetry集成
   - Jaeger追踪
   - Prometheus指标

### 多Provider支持
- OpenAI
- DeepSeek
- 智谱GLM

---

## 🎓 学习总结

### 你学到了什么

#### AI方面
- ✅ LLM基础概念（Token、Temperature、Context Window）
- ✅ Prompt Engineering
- ✅ Tool Calling机制
- ✅ ReAct框架
- ✅ 流式响应处理
- ✅ Agent vs Chatbot

#### Go方面
- ✅ 接口设计与多态
- ✅ 并发控制（channel、sync）
- ✅ 事件驱动架构
- ✅ 工厂模式
- ✅ 测试驱动开发

#### 架构方面
- ✅ 分层设计
- ✅ 依赖注入
- ✅ 事件总线模式
- ✅ 沙箱隔离
- ✅ 状态持久化

### 对比原版AgentSDK

| 模块 | 你的实现 | AgentSDK | 差距 |
|------|---------|---------|------|
| 类型系统 | ✅ | ✅ | 基本相同 |
| 事件总线 | ✅ | ✅ + Timeline + Bookmark | 缺少断点恢复 |
| 沙箱 | ✅ Local | ✅ Local + Cloud | 缺少云沙箱 |
| Provider | ✅ Anthropic | ✅ 15+个 | 缺少多Provider |
| 中间件 | ❌ | ✅ 洋葱模型 | 未实现 |
| 记忆系统 | ❌ | ✅ 三层记忆 | 未实现 |

---

## 🎉 恭喜完成！

你已经从AI零基础，成长为能够独立开发Agent框架的开发者！

### 你的成就
- ✅ 8-10周完成完整实现
- ✅ 掌握了AI Agent核心概念
- ✅ 实现了生产可用的框架
- ✅ 具备了继续深入的能力

### 继续学习
1. 阅读AgentSDK完整源码
2. 实现高级功能（中间件、记忆系统）
3. 参与开源项目
4. 构建自己的Agent应用

**祝你在AI Agent领域越走越远！🚀**

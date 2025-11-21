# Week 6-7: Agent核心

> 组装所有组件，实现完整的Agent执行引擎

## 📅 时间规划
- **总时长**: 1.5周
- **目标**: 实现完整的Agent对话循环

## 🎯 本周目标
- ✅ Agent结构定义
- ✅ Agent创建流程
- ✅ 消息处理管道（核心！）
- ✅ 工具执行循环
- ✅ 状态持久化

---

## 📚 Agent核心结构

### pkg/agent/agent.go

```go
package agent

type Agent struct {
	// 基础配置
	id     string
	config *types.AgentConfig
	
	// 核心组件
	eventBus *events.EventBus
	provider provider.Provider
	sandbox  sandbox.Sandbox
	executor *tools.Executor
	store    store.Store
	
	// 状态
	mu        sync.RWMutex
	messages  []types.Message
	stepCount int
}

type Dependencies struct {
	Store           store.Store
	SandboxFactory  sandbox.Factory
	ToolRegistry    *tools.Registry
	ProviderFactory provider.Factory
}
```

---

## 📚 Agent创建

### pkg/agent/create.go

```go
func Create(ctx context.Context, config *types.AgentConfig, deps *Dependencies) (*Agent, error) {
	// 1. 生成ID
	if config.AgentID == "" {
		config.AgentID = generateID()
	}

	// 2. 创建Provider
	provider, err := deps.ProviderFactory.Create(config.ModelConfig)
	if err != nil {
		return nil, err
	}

	// 3. 创建Sandbox
	sandbox, err := deps.SandboxFactory.Create(config.Sandbox)
	if err != nil {
		return nil, err
	}

	// 4. 创建EventBus
	eventBus := events.NewEventBus()

	// 5. 创建Executor
	executor := tools.NewExecutor(deps.ToolRegistry, eventBus)

	// 6. 组装Agent
	agent := &Agent{
		id:       config.AgentID,
		config:   config,
		eventBus: eventBus,
		provider: provider,
		sandbox:  sandbox,
		executor: executor,
		store:    deps.Store,
		messages: make([]types.Message, 0),
	}

	// 7. 加载历史状态
	if err := agent.loadState(ctx); err != nil {
		log.Printf("Failed to load state: %v", err)
	}

	return agent, nil
}
```

---

## 📚 核心循环（最重要！）

### pkg/agent/processor.go

```go
// Chat: 同步对话
func (a *Agent) Chat(ctx context.Context, userInput string) (string, error) {
	// 1. 添加用户消息
	a.mu.Lock()
	a.messages = append(a.messages, types.Message{
		Role:    types.RoleUser,
		Content: userInput,
	})
	a.mu.Unlock()

	// 2. 处理消息
	if err := a.processMessages(ctx); err != nil {
		return "", err
	}

	// 3. 返回最后的assistant回复
	a.mu.RLock()
	defer a.mu.RUnlock()

	for i := len(a.messages) - 1; i >= 0; i-- {
		if a.messages[i].Role == types.RoleAssistant {
			return a.messages[i].Content, nil
		}
	}

	return "", fmt.Errorf("no response")
}

// processMessages: 核心处理循环
func (a *Agent) processMessages(ctx context.Context) error {
	for {
		a.stepCount++

		// 1. 调用LLM
		resp, err := a.callLLM(ctx)
		if err != nil {
			return err
		}

		// 2. 添加assistant消息
		a.mu.Lock()
		a.messages = append(a.messages, resp.Message)
		a.mu.Unlock()

		// 3. 检查是否有工具调用
		if len(resp.Message.ToolCalls) == 0 {
			// 无工具调用，任务完成
			break
		}

		// 4. 执行工具
		if err := a.executeTools(ctx, resp.Message.ToolCalls); err != nil {
			return err
		}

		// 5. 保存状态
		a.saveState(ctx)

		// 继续循环，将工具结果反馈给LLM
	}

	return nil
}

// callLLM: 调用模型
func (a *Agent) callLLM(ctx context.Context) (*provider.ChatResponse, error) {
	a.mu.RLock()
	messages := make([]types.Message, len(a.messages))
	copy(messages, a.messages)
	a.mu.RUnlock()

	// 构造工具定义
	toolDefs := a.buildToolDefinitions()

	// 调用Provider
	resp, err := a.provider.Chat(ctx, &provider.ChatRequest{
		Messages:     messages,
		Tools:        toolDefs,
		MaxTokens:    4096,
		SystemPrompt: "You are a helpful assistant.",
	})

	return resp, err
}

// executeTools: 执行工具
func (a *Agent) executeTools(ctx context.Context, toolCalls []types.ToolCall) error {
	for _, tc := range toolCalls {
		// 创建工具上下文
		toolCtx := &tools.ToolContext{
			AgentID: a.id,
			Sandbox: a.sandbox,
			Emit: func(event types.AgentEvent) {
				a.eventBus.EmitProgress(event)
			},
		}

		// 执行工具
		result, err := a.executor.Execute(ctx, tc, toolCtx)

		// 构造结果消息
		var content string
		if err != nil {
			content = fmt.Sprintf("Error: %v", err)
		} else {
			resultJSON, _ := json.Marshal(result)
			content = string(resultJSON)
		}

		// 添加tool消息
		a.mu.Lock()
		a.messages = append(a.messages, types.Message{
			Role:       types.RoleTool,
			Content:    content,
			ToolCallID: tc.ID,
		})
		a.mu.Unlock()
	}

	return nil
}
```

---

## 📚 流式接口

### pkg/agent/streaming.go

```go
// StreamChat: 流式对话
func (a *Agent) StreamChat(ctx context.Context, userInput string) (<-chan types.AgentEvent, error) {
	ch := make(chan types.AgentEvent, 100)

	go func() {
		defer close(ch)

		// 订阅Progress事件
		eventCh := a.eventBus.Subscribe([]types.AgentChannel{types.ChannelProgress})

		// 启动处理
		go func() {
			a.mu.Lock()
			a.messages = append(a.messages, types.Message{
				Role:    types.RoleUser,
				Content: userInput,
			})
			a.mu.Unlock()

			a.processMessages(ctx)
		}()

		// 转发事件
		for event := range eventCh {
			ch <- event.Event
		}
	}()

	return ch, nil
}
```

---

## 📚 状态持久化

### pkg/agent/persistence.go

```go
func (a *Agent) saveState(ctx context.Context) error {
	a.mu.RLock()
	messages := make([]types.Message, len(a.messages))
	copy(messages, a.messages)
	a.mu.RUnlock()

	return a.store.SaveMessages(ctx, a.id, messages)
}

func (a *Agent) loadState(ctx context.Context) error {
	messages, err := a.store.LoadMessages(ctx, a.id)
	if err != nil {
		return err
	}

	a.mu.Lock()
	a.messages = messages
	a.mu.Unlock()

	return nil
}
```

---

## 📚 集成测试

### test/agent_test.go

```go
func TestAgentE2E(t *testing.T) {
	// 创建依赖
	registry := tools.NewRegistry()
	builtin.RegisterAll(registry)

	store, _ := store.NewJSONStore("./test_data")
	defer os.RemoveAll("./test_data")

	deps := &agent.Dependencies{
		Store:           store,
		SandboxFactory:  sandbox.NewFactory(),
		ToolRegistry:    registry,
		ProviderFactory: provider.NewFactory(),
	}

	// 创建Agent
	ag, err := agent.Create(context.Background(), &types.AgentConfig{
		ModelConfig: &types.ModelConfig{
			Provider: "anthropic",
			APIKey:   os.Getenv("ANTHROPIC_API_KEY"),
		},
		Sandbox: &types.SandboxConfig{
			Kind:    types.SandboxKindLocal,
			WorkDir: "./workspace",
		},
	}, deps)

	if err != nil {
		t.Fatalf("Create agent failed: %v", err)
	}

	// 测试简单对话
	resp, err := ag.Chat(context.Background(), "Hello!")
	if err != nil {
		t.Fatalf("Chat failed: %v", err)
	}
	fmt.Printf("Response: %s\n", resp)

	// 测试工具调用
	resp, err = ag.Chat(context.Background(), "创建一个test.txt文件，内容是Hello")
	if err != nil {
		t.Fatalf("Chat failed: %v", err)
	}

	// 验证文件确实创建了
	content, _ := os.ReadFile("./workspace/test.txt")
	if string(content) != "Hello" {
		t.Errorf("File content mismatch")
	}
}
```

---

## 🎯 Week 6-7 检查清单

- [ ] Agent结构定义完成
- [ ] Agent创建流程正常
- [ ] 核心消息处理循环正确
- [ ] 工具调用循环工作正常
- [ ] 状态持久化和恢复
- [ ] 集成测试通过
- [ ] 流式接口正常

---

## 🎉 恭喜！

完成Week 6-7后，你已经实现了一个**最小可用的AgentSDK**！

### 你的成果
- ✅ 完整的类型系统
- ✅ 事件驱动架构
- ✅ 沙箱执行环境
- ✅ 状态持久化
- ✅ 工具系统
- ✅ LLM Provider
- ✅ Agent核心循环

### 下一步

继续前往：[Week 8-10: 测试与优化](week08-10-polish.md)

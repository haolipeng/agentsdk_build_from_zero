# Week 4: 工具系统

> 实现可扩展的工具注册表和执行器

## 📅 时间规划
- **总时长**: 1周
- **目标**: 完成工具系统，实现3个内置工具

## 🎯 本周目标
- ✅ 工具接口和注册表
- ✅ 工具执行器
- ✅ 3个内置工具（fs_read、fs_write、bash_run）
- ✅ JSON Schema验证

---

## 📚 Day 1-2: 工具接口与注册表

### pkg/tools/interface.go

```go
package tools

import "context"

type Tool interface {
	Name() string
	Description() string
	InputSchema() map[string]interface{}
	Execute(ctx context.Context, input map[string]interface{}, tc *ToolContext) (interface{}, error)
}

type ToolContext struct {
	AgentID string
	Sandbox sandbox.Sandbox
	Emit    func(event types.AgentEvent)
}
```

### pkg/tools/registry.go

```go
package tools

type ToolFactory func(config map[string]interface{}) (Tool, error)

type Registry struct {
	factories map[string]ToolFactory
}

func NewRegistry() *Registry {
	return &Registry{
		factories: make(map[string]ToolFactory),
	}
}

func (r *Registry) Register(name string, factory ToolFactory) {
	r.factories[name] = factory
}

func (r *Registry) Create(name string, config map[string]interface{}) (Tool, error) {
	factory, ok := r.factories[name]
	if !ok {
		return nil, fmt.Errorf("tool not found: %s", name)
	}
	return factory(config)
}

func (r *Registry) List() []string {
	names := make([]string, 0, len(r.factories))
	for name := range r.factories {
		names = append(names, name)
	}
	return names
}
```

---

## 📚 Day 3-4: 内置工具实现

### pkg/tools/builtin/fs_read.go

```go
package builtin

type FSReadTool struct{}

func (t *FSReadTool) Name() string {
	return "fs_read"
}

func (t *FSReadTool) Description() string {
	return "读取文件内容"
}

func (t *FSReadTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type":        "string",
				"description": "文件路径",
			},
		},
		"required": []string{"path"},
	}
}

func (t *FSReadTool) Execute(ctx context.Context, input map[string]interface{}, tc *ToolContext) (interface{}, error) {
	path := input["path"].(string)
	
	content, err := tc.Sandbox.FS().Read(ctx, path)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"content": content,
	}, nil
}
```

### pkg/tools/builtin/bash_run.go

```go
package builtin

type BashRunTool struct{}

func (t *BashRunTool) Name() string {
	return "bash_run"
}

func (t *BashRunTool) Description() string {
	return "执行bash命令"
}

func (t *BashRunTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"command": map[string]interface{}{
				"type":        "string",
				"description": "要执行的bash命令",
			},
		},
		"required": []string{"command"},
	}
}

func (t *BashRunTool) Execute(ctx context.Context, input map[string]interface{}, tc *ToolContext) (interface{}, error) {
	command := input["command"].(string)
	
	result, err := tc.Sandbox.Exec(ctx, command)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"stdout":    result.Stdout,
		"stderr":    result.Stderr,
		"exit_code": result.ExitCode,
	}, nil
}
```

---

## 📚 Day 5-6: 工具执行器

### pkg/tools/executor.go

```go
package tools

type Executor struct {
	registry *Registry
	eventBus *events.EventBus
}

func NewExecutor(registry *Registry, eventBus *events.EventBus) *Executor {
	return &Executor{
		registry: registry,
		eventBus: eventBus,
	}
}

func (e *Executor) Execute(ctx context.Context, call types.ToolCall, tc *ToolContext) (interface{}, error) {
	// 创建工具实例
	tool, err := e.registry.Create(call.Name, nil)
	if err != nil {
		return nil, err
	}

	// 发布开始事件
	e.eventBus.EmitProgress(&types.ProgressToolStartEvent{
		ToolName:  call.Name,
		Arguments: call.Arguments,
	})

	// 执行工具
	result, err := tool.Execute(ctx, call.Arguments, tc)

	// 发布结束事件（简化版）
	// ...

	return result, err
}
```

---

## 📚 Day 7: 集成测试

### 测试完整工具流程

```go
func TestToolExecution(t *testing.T) {
	// 创建依赖
	registry := tools.NewRegistry()
	builtin.RegisterAll(registry)
	
	bus := events.NewEventBus()
	executor := tools.NewExecutor(registry, bus)
	
	sb := sandbox.NewLocalSandbox("./test_workspace", true)
	
	// 准备测试文件
	sb.FS().Write(context.Background(), "test.txt", "Hello World")
	
	// 执行工具
	result, err := executor.Execute(context.Background(), types.ToolCall{
		Name: "fs_read",
		Arguments: map[string]interface{}{
			"path": "test.txt",
		},
	}, &tools.ToolContext{
		Sandbox: sb,
	})
	
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	
	content := result.(map[string]interface{})["content"].(string)
	if content != "Hello World" {
		t.Errorf("Expected 'Hello World', got '%s'", content)
	}
}
```

---

## 🎯 Week 4 检查清单

- [ ] 工具接口定义完成
- [ ] 工具注册表工作正常
- [ ] 3个内置工具实现完成
- [ ] 工具执行器能发布事件
- [ ] 集成测试通过

**下一步**: [Week 5: Provider实现](week05-provider.md)

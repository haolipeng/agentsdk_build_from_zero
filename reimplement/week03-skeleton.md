# Week 3: 快速搭建骨架

> 利用Go优势，快速完成阶段1-4（类型系统、事件总线、沙箱、存储）

## 📅 时间规划

- **总时长**: 1周（7天）
- **目标**: 完成AgentSDK的基础架构层

## 🎯 本周目标

- ✅ Day 1-2: 类型系统（Message、Event、Config）
- ✅ Day 3: 事件总线（EventBus）
- ✅ Day 4-5: 沙箱层（Sandbox、LocalFS）
- ✅ Day 6-7: 存储层（Store）

---

## 📚 Day 1-2: 类型系统

### 创建项目结构

```bash
mkdir -p myagentsdk
cd myagentsdk
go mod init github.com/yourname/myagentsdk

mkdir -p pkg/{types,events,sandbox,store,tools,provider,agent}
mkdir -p examples
mkdir -p test
```

### 实现核心类型

#### pkg/types/message.go

```go
package types

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
	RoleSystem    Role = "system"
)

type Message struct {
	Role       Role
	Content    string
	ToolCalls  []ToolCall
	ToolCallID string // 用于tool消息
}

type ToolCall struct {
	ID        string
	Name      string
	Arguments map[string]interface{}
}

type ToolResult struct {
	ToolCallID string
	Content    string
	IsError    bool
}
```

#### pkg/types/events.go

```go
package types

type AgentChannel string

const (
	ChannelProgress AgentChannel = "progress"
	ChannelControl  AgentChannel = "control"
	ChannelMonitor  AgentChannel = "monitor"
)

type AgentEvent interface {
	Channel() AgentChannel
	EventType() string
}

// Progress事件
type ProgressTextChunkEvent struct {
	Step  int
	Delta string
}

func (e *ProgressTextChunkEvent) Channel() AgentChannel { return ChannelProgress }
func (e *ProgressTextChunkEvent) EventType() string     { return "progress.text_chunk" }

type ProgressToolStartEvent struct {
	ToolName string
	Arguments map[string]interface{}
}

func (e *ProgressToolStartEvent) Channel() AgentChannel { return ChannelProgress }
func (e *ProgressToolStartEvent) EventType() string     { return "progress.tool_start" }

// Monitor事件
type MonitorTokenUsageEvent struct {
	InputTokens  int
	OutputTokens int
}

func (e *MonitorTokenUsageEvent) Channel() AgentChannel { return ChannelMonitor }
func (e *MonitorTokenUsageEvent) EventType() string     { return "monitor.token_usage" }

// 事件封装
type AgentEventEnvelope struct {
	Cursor  int64
	Event   AgentEvent
	AgentID string
}
```

#### pkg/types/config.go

```go
package types

type AgentConfig struct {
	AgentID     string
	TemplateID  string
	ModelConfig *ModelConfig
	Sandbox     *SandboxConfig
}

type ModelConfig struct {
	Provider string
	Model    string
	APIKey   string
}

type SandboxConfig struct {
	Kind            SandboxKind
	WorkDir         string
	EnforceBoundary bool
}

type SandboxKind string

const (
	SandboxKindLocal SandboxKind = "local"
	SandboxKindMock  SandboxKind = "mock"
)
```

### 测试

创建 `pkg/types/message_test.go`:

```go
package types

import (
	"encoding/json"
	"testing"
)

func TestMessageSerialization(t *testing.T) {
	msg := Message{
		Role:    RoleUser,
		Content: "Hello",
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("Failed to marshal: %v", err)
	}

	var decoded Message
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if decoded.Role != RoleUser || decoded.Content != "Hello" {
		t.Errorf("Decoded incorrectly: %+v", decoded)
	}
}
```

运行测试：
```bash
go test ./pkg/types/...
```

### Day 1-2 检查清单
- [ ] 类型定义完成
- [ ] 测试通过
- [ ] 能够序列化/反序列化

---

## 📚 Day 3: 事件总线

### 实现EventBus

#### pkg/events/bus.go

```go
package events

import (
	"sync"
	"github.com/yourname/myagentsdk/pkg/types"
)

type EventBus struct {
	mu     sync.RWMutex
	cursor int64

	progressSubs map[string]chan types.AgentEventEnvelope
	controlSubs  map[string]chan types.AgentEventEnvelope
	monitorSubs  map[string]chan types.AgentEventEnvelope
}

func NewEventBus() *EventBus {
	return &EventBus{
		progressSubs: make(map[string]chan types.AgentEventEnvelope),
		controlSubs:  make(map[string]chan types.AgentEventEnvelope),
		monitorSubs:  make(map[string]chan types.AgentEventEnvelope),
	}
}

func (eb *EventBus) EmitProgress(event types.AgentEvent) {
	eb.emit(types.ChannelProgress, event)
}

func (eb *EventBus) EmitMonitor(event types.AgentEvent) {
	eb.emit(types.ChannelMonitor, event)
}

func (eb *EventBus) emit(channel types.AgentChannel, event types.AgentEvent) {
	eb.mu.Lock()
	eb.cursor++
	envelope := types.AgentEventEnvelope{
		Cursor: eb.cursor,
		Event:  event,
	}
	eb.mu.Unlock()

	// 根据通道分发
	var subs map[string]chan types.AgentEventEnvelope
	eb.mu.RLock()
	switch channel {
	case types.ChannelProgress:
		subs = eb.progressSubs
	case types.ChannelMonitor:
		subs = eb.monitorSubs
	}
	eb.mu.RUnlock()

	// 非阻塞发送
	for _, ch := range subs {
		select {
		case ch <- envelope:
		default:
			// 订阅者处理慢，跳过
		}
	}
}

func (eb *EventBus) Subscribe(channels []types.AgentChannel) <-chan types.AgentEventEnvelope {
	ch := make(chan types.AgentEventEnvelope, 100)
	subID := generateID()

	eb.mu.Lock()
	defer eb.mu.Unlock()

	for _, channel := range channels {
		switch channel {
		case types.ChannelProgress:
			eb.progressSubs[subID] = ch
		case types.ChannelMonitor:
			eb.monitorSubs[subID] = ch
		}
	}

	return ch
}

func generateID() string {
	// 简单实现，生产环境用uuid
	return fmt.Sprintf("sub_%d", time.Now().UnixNano())
}
```

### 测试

```go
func TestEventBus(t *testing.T) {
	bus := NewEventBus()

	// 订阅Progress事件
	ch := bus.Subscribe([]types.AgentChannel{types.ChannelProgress})

	// 发布事件
	go func() {
		bus.EmitProgress(&types.ProgressTextChunkEvent{
			Step:  1,
			Delta: "Hello",
		})
	}()

	// 接收事件
	event := <-ch
	if event.Cursor != 1 {
		t.Errorf("Expected cursor 1, got %d", event.Cursor)
	}
}
```

### Day 3 检查清单
- [ ] EventBus实现完成
- [ ] 支持订阅和发布
- [ ] 并发测试通过（go test -race）

---

## 📚 Day 4-5: 沙箱层

### 沙箱接口

#### pkg/sandbox/interface.go

```go
package sandbox

import "context"

type Sandbox interface {
	Kind() string
	WorkDir() string
	FS() SandboxFS
	Exec(ctx context.Context, cmd string) (*ExecResult, error)
	Dispose() error
}

type SandboxFS interface {
	Resolve(path string) string
	IsInside(path string) bool
	Read(ctx context.Context, path string) (string, error)
	Write(ctx context.Context, path string, content string) error
}

type ExecResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}
```

### 本地沙箱实现

#### pkg/sandbox/local.go

```go
package sandbox

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
)

type LocalSandbox struct {
	workDir         string
	enforceBoundary bool
	fs              *LocalFS
}

func NewLocalSandbox(workDir string, enforceBoundary bool) *LocalSandbox {
	absWorkDir, _ := filepath.Abs(workDir)
	return &LocalSandbox{
		workDir:         absWorkDir,
		enforceBoundary: enforceBoundary,
		fs: &LocalFS{
			workDir:         absWorkDir,
			enforceBoundary: enforceBoundary,
		},
	}
}

func (sb *LocalSandbox) Kind() string {
	return "local"
}

func (sb *LocalSandbox) WorkDir() string {
	return sb.workDir
}

func (sb *LocalSandbox) FS() SandboxFS {
	return sb.fs
}

func (sb *LocalSandbox) Exec(ctx context.Context, command string) (*ExecResult, error) {
	cmd := exec.CommandContext(ctx, "bash", "-c", command)
	cmd.Dir = sb.workDir

	stdout, _ := cmd.Output()
	stderr := []byte{}
	
	exitCode := 0
	if err := cmd.Wait(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
			stderr = exitErr.Stderr
		}
	}

	return &ExecResult{
		Stdout:   string(stdout),
		Stderr:   string(stderr),
		ExitCode: exitCode,
	}, nil
}

func (sb *LocalSandbox) Dispose() error {
	return nil
}
```

#### pkg/sandbox/local_fs.go

```go
package sandbox

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type LocalFS struct {
	workDir         string
	enforceBoundary bool
}

func (fs *LocalFS) Resolve(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(fs.workDir, path)
}

func (fs *LocalFS) IsInside(path string) bool {
	absPath, _ := filepath.Abs(fs.Resolve(path))
	return strings.HasPrefix(absPath, fs.workDir)
}

func (fs *LocalFS) Read(ctx context.Context, path string) (string, error) {
	absPath := fs.Resolve(path)
	
	if fs.enforceBoundary && !fs.IsInside(absPath) {
		return "", fmt.Errorf("path outside sandbox: %s", path)
	}

	content, err := os.ReadFile(absPath)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

func (fs *LocalFS) Write(ctx context.Context, path string, content string) error {
	absPath := fs.Resolve(path)
	
	if fs.enforceBoundary && !fs.IsInside(absPath) {
		return fmt.Errorf("path outside sandbox: %s", path)
	}

	return os.WriteFile(absPath, []byte(content), 0644)
}
```

### 测试沙箱安全性

```go
func TestSandboxBoundary(t *testing.T) {
	sb := NewLocalSandbox("./test_workspace", true)
	fs := sb.FS()

	// 正常路径
	_, err := fs.Read(context.Background(), "test.txt")
	// 应该返回文件不存在错误，而不是边界错误

	// 越界路径
	_, err = fs.Read(context.Background(), "../etc/passwd")
	if err == nil || !strings.Contains(err.Error(), "outside sandbox") {
		t.Errorf("Should reject path outside sandbox")
	}
}
```

### Day 4-5 检查清单
- [ ] Sandbox接口定义完成
- [ ] LocalSandbox实现完成
- [ ] 边界保护测试通过
- [ ] 命令执行正常

---

## 📚 Day 6-7: 存储层

### 存储接口

#### pkg/store/interface.go

```go
package store

import (
	"context"
	"github.com/yourname/myagentsdk/pkg/types"
)

type Store interface {
	SaveMessages(ctx context.Context, agentID string, messages []types.Message) error
	LoadMessages(ctx context.Context, agentID string) ([]types.Message, error)
	
	SaveConfig(ctx context.Context, agentID string, config *types.AgentConfig) error
	LoadConfig(ctx context.Context, agentID string) (*types.AgentConfig, error)
}
```

### JSON文件存储

#### pkg/store/json.go

```go
package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type JSONStore struct {
	mu      sync.Mutex
	baseDir string
}

func NewJSONStore(baseDir string) (*JSONStore, error) {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, err
	}

	return &JSONStore{
		baseDir: baseDir,
	}, nil
}

func (s *JSONStore) SaveMessages(ctx context.Context, agentID string, messages []types.Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	agentDir := filepath.Join(s.baseDir, agentID)
	os.MkdirAll(agentDir, 0755)

	path := filepath.Join(agentDir, "messages.json")

	// 原子写入：先写临时文件，再rename
	tmpPath := path + ".tmp"
	data, _ := json.MarshalIndent(messages, "", "  ")
	
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}

	return os.Rename(tmpPath, path)
}

func (s *JSONStore) LoadMessages(ctx context.Context, agentID string) ([]types.Message, error) {
	path := filepath.Join(s.baseDir, agentID, "messages.json")

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []types.Message{}, nil // 新Agent，返回空
		}
		return nil, err
	}

	var messages []types.Message
	if err := json.Unmarshal(data, &messages); err != nil {
		return nil, err
	}

	return messages, nil
}

func (s *JSONStore) SaveConfig(ctx context.Context, agentID string, config *types.AgentConfig) error {
	// 类似SaveMessages实现
	return nil
}

func (s *JSONStore) LoadConfig(ctx context.Context, agentID string) (*types.AgentConfig, error) {
	// 类似LoadMessages实现
	return nil, nil
}
```

### 测试

```go
func TestJSONStore(t *testing.T) {
	store, _ := NewJSONStore("./test_store")
	defer os.RemoveAll("./test_store")

	agentID := "test_agent"
	messages := []types.Message{
		{Role: types.RoleUser, Content: "Hello"},
		{Role: types.RoleAssistant, Content: "Hi!"},
	}

	// 保存
	err := store.SaveMessages(context.Background(), agentID, messages)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// 加载
	loaded, err := store.LoadMessages(context.Background(), agentID)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if len(loaded) != 2 {
		t.Errorf("Expected 2 messages, got %d", len(loaded))
	}
}
```

### Day 6-7 检查清单
- [ ] Store接口定义
- [ ] JSONStore实现完成
- [ ] 原子写入测试通过
- [ ] 并发安全测试通过

---

## 🎯 Week 3 总结

### 完成的模块
1. ✅ 类型系统（Message、Event、Config）
2. ✅ 事件总线（EventBus）
3. ✅ 沙箱层（Sandbox、LocalFS）
4. ✅ 存储层（JSONStore）

### 项目结构

```
myagentsdk/
├── pkg/
│   ├── types/
│   │   ├── message.go
│   │   ├── events.go
│   │   └── config.go
│   ├── events/
│   │   └── bus.go
│   ├── sandbox/
│   │   ├── interface.go
│   │   ├── local.go
│   │   └── local_fs.go
│   └── store/
│       ├── interface.go
│       └── json.go
├── examples/
└── go.mod
```

### 验收标准
- [ ] 所有测试通过（go test ./...）
- [ ] 无race condition（go test -race ./...）
- [ ] 代码有基本注释
- [ ] 能够运行简单Demo

### 下一步

继续前往：[Week 4: 工具系统](week04-tools.md)

---

**Week 3完成！🎉**

你已经完成了AgentSDK的基础架构层。接下来将实现工具系统，这是Agent的核心能力之一。

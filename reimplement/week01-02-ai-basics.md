# Week 1-2: AI基础速成

> 从AI零基础到掌握Agent开发核心概念

## 📅 时间规划

- **总时长**: 1-2周（10-14天）
- **每天投入**: 2-3小时
- **目标**: 掌握LLM基础、Prompt Engineering、Tool Calling、ReAct框架

## 🎯 学习目标

### Week 1: LLM基础与实践
- ✅ 理解Token、Temperature、Context Window等核心概念
- ✅ 掌握Prompt Engineering基本技巧  
- ✅ 能够调用Anthropic API进行对话
- ✅ 手写一个100行的简单Agent

### Week 2: Tool Calling与Agent架构
- ✅ 理解工具调用机制
- ✅ 实现工具调用循环
- ✅ 学习ReAct框架
- ✅ 理解事件驱动架构

---

## 📚 Day 1: LLM核心概念 + API调用

### 今日目标
- ✅ 注册Anthropic账号，获取API Key
- ✅ 理解Token、Temperature、Context Window
- ✅ 成功调用一次Anthropic API

### 实践任务（3小时）

#### 任务1: 注册并测试API（1小时）

```bash
# 1. 注册Anthropic账号
# 访问 https://console.anthropic.com/
# 获取API Key（免费$5额度）

# 2. 设置环境变量
export ANTHROPIC_API_KEY=sk-ant-xxx

# 3. 测试API调用
curl https://api.anthropic.com/v1/messages \
  -H "x-api-key: $ANTHROPIC_API_KEY" \
  -H "anthropic-version: 2023-06-01" \
  -H "content-type: application/json" \
  -d '{
    "model": "claude-3-5-sonnet-20241022",
    "max_tokens": 1024,
    "messages": [
      {"role": "user", "content": "Explain AI agents in 3 sentences"}
    ]
  }'
```

#### 任务2: 用Go调用API（2小时）

创建 `examples/day01_hello_claude.go`:

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type APIRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	Messages  []Message `json:"messages"`
}

type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type APIResponse struct {
	ID      string         `json:"id"`
	Type    string         `json:"type"`
	Role    string         `json:"role"`
	Content []ContentBlock `json:"content"`
	Model   string         `json:"model"`
	Usage   struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

func callClaude(prompt string) (string, error) {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("ANTHROPIC_API_KEY not set")
	}

	req := APIRequest{
		Model:     "claude-3-5-sonnet-20241022",
		MaxTokens: 1024,
		Messages: []Message{
			{Role: "user", Content: prompt},
		},
	}

	reqBody, _ := json.Marshal(req)

	httpReq, _ := http.NewRequest("POST",
		"https://api.anthropic.com/v1/messages",
		bytes.NewReader(reqBody))
	httpReq.Header.Set("x-api-key", apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	httpReq.Header.Set("content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("API error: %s", string(body))
	}

	var apiResp APIResponse
	json.Unmarshal(body, &apiResp)

	fmt.Printf("[Token Usage] Input: %d, Output: %d\n",
		apiResp.Usage.InputTokens,
		apiResp.Usage.OutputTokens)

	return apiResp.Content[0].Text, nil
}

func main() {
	response, err := callClaude("Hello! What are you?")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Claude: %s\n", response)
}
```

运行：
```bash
go run examples/day01_hello_claude.go
```

### 今日检查清单
- [ ] 成功注册Anthropic账号
- [ ] curl调用API成功
- [ ] Go程序调用API成功
- [ ] 理解了Token计数原理

---

## 📚 Day 2-3: 手写简单Agent（多轮对话）

### 今日目标
- ✅ 实现消息历史累积
- ✅ 支持多轮对话
- ✅ 理解上下文窗口管理

### 实践任务：创建SimpleAgent

创建 `examples/day02_simple_agent.go`:

```go
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type SimpleAgent struct {
	apiKey   string
	messages []Message
}

func NewSimpleAgent() *SimpleAgent {
	return &SimpleAgent{
		apiKey:   os.Getenv("ANTHROPIC_API_KEY"),
		messages: make([]Message, 0),
	}
}

func (a *SimpleAgent) Chat(userInput string) (string, error) {
	// 1. 添加用户消息
	a.messages = append(a.messages, Message{
		Role:    "user",
		Content: userInput,
	})

	// 2. 调用API
	reqBody, _ := json.Marshal(map[string]interface{}{
		"model":      "claude-3-5-sonnet-20241022",
		"max_tokens": 1024,
		"messages":   a.messages,
	})

	httpReq, _ := http.NewRequest("POST",
		"https://api.anthropic.com/v1/messages",
		bytes.NewReader(reqBody))
	httpReq.Header.Set("x-api-key", a.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	httpReq.Header.Set("content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	json.Unmarshal(body, &result)

	assistantMsg := result.Content[0].Text

	// 3. 添加assistant消息到历史
	a.messages = append(a.messages, Message{
		Role:    "assistant",
		Content: assistantMsg,
	})

	// 4. 打印Token使用情况
	totalTokens := result.Usage.InputTokens + result.Usage.OutputTokens
	fmt.Printf("[Tokens] Input: %d, Output: %d, Total: %d, History: %d messages\n",
		result.Usage.InputTokens,
		result.Usage.OutputTokens,
		totalTokens,
		len(a.messages))

	return assistantMsg, nil
}

func (a *SimpleAgent) PrintHistory() {
	fmt.Println("\n=== 对话历史 ===")
	for i, msg := range a.messages {
		content := msg.Content
		if len(content) > 100 {
			content = content[:100] + "..."
		}
		fmt.Printf("[%d] %s: %s\n", i+1, msg.Role, content)
	}
	fmt.Println("================\n")
}

func main() {
	agent := NewSimpleAgent()

	fmt.Println("SimpleAgent已启动！输入'quit'退出，'history'查看历史")
	fmt.Println("=" * 50)

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\n你: ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if input == "quit" {
			fmt.Println("再见！")
			break
		}

		if input == "history" {
			agent.PrintHistory()
			continue
		}

		response, err := agent.Chat(input)
		if err != nil {
			fmt.Printf("错误: %v\n", err)
			continue
		}

		fmt.Printf("\nClaude: %s\n", response)
	}
}
```

### 测试对话记忆

运行并测试：
```bash
go run examples/day02_simple_agent.go
```

测试对话：
```
你: 我叫Alice
Claude: 你好Alice！很高兴认识你...

你: 我叫什么名字？
Claude: 你叫Alice...

你: history
=== 对话历史 ===
[1] user: 我叫Alice
[2] assistant: 你好Alice！很高兴认识你...
[3] user: 我叫什么名字？
[4] assistant: 你叫Alice...
================
```

### 今日检查清单
- [ ] SimpleAgent能够进行多轮对话
- [ ] 消息历史正确累积
- [ ] Agent能"记住"之前的对话
- [ ] 理解了消息历史的重要性

---

## 📚 Day 4-5: Tool Calling（工具调用）

### 今日目标
- ✅ 理解Function Calling机制
- ✅ 定义工具Schema
- ✅ 实现工具调用循环

### 核心概念

**工具调用流程**：
```
1. 用户: "北京天气如何？"
   ↓
2. LLM: 需要调用 get_weather(city="北京")
   返回: tool_use block
   ↓
3. 你的代码: 执行工具，获取 {"temp": 15, "condition": "晴"}
   ↓
4. 你的代码: 将结果发回LLM
   ↓
5. LLM: "北京今天15度，天气晴朗"
```

### 实践任务：实现工具调用

创建 `examples/day04_tool_calling.go`:

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type Message struct {
	Role    string        `json:"role"`
	Content interface{}   `json:"content"` // 可以是string或[]ContentBlock
}

type ContentBlock struct {
	Type  string                 `json:"type"`
	ID    string                 `json:"id,omitempty"`
	Name  string                 `json:"name,omitempty"`
	Input map[string]interface{} `json:"input,omitempty"`
	Text  string                 `json:"text,omitempty"`
	ToolUseID string              `json:"tool_use_id,omitempty"`
	Content   string              `json:"content,omitempty"`
}

type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"input_schema"`
}

// 模拟天气工具
func getWeather(city string) map[string]interface{} {
	fmt.Printf("[Tool Execution] get_weather(city=%s)\n", city)
	return map[string]interface{}{
		"city":        city,
		"temperature": 15,
		"condition":   "晴",
		"humidity":    "60%",
	}
}

// 模拟时间工具
func getCurrentTime() map[string]interface{} {
	fmt.Println("[Tool Execution] get_current_time()")
	return map[string]interface{}{
		"time": time.Now().Format("2006-01-02 15:04:05"),
		"timezone": "Asia/Shanghai",
	}
}

func executeTool(name string, input map[string]interface{}) interface{} {
	switch name {
	case "get_weather":
		city := input["city"].(string)
		return getWeather(city)
	case "get_current_time":
		return getCurrentTime()
	default:
		return map[string]string{"error": "Unknown tool"}
	}
}

func callClaudeWithTools(messages []Message, tools []Tool) ([]ContentBlock, error) {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	
	reqBody, _ := json.Marshal(map[string]interface{}{
		"model":      "claude-3-5-sonnet-20241022",
		"max_tokens": 1024,
		"messages":   messages,
		"tools":      tools,
	})

	httpReq, _ := http.NewRequest("POST",
		"https://api.anthropic.com/v1/messages",
		bytes.NewReader(reqBody))
	httpReq.Header.Set("x-api-key", apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	httpReq.Header.Set("content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Content []ContentBlock `json:"content"`
		StopReason string      `json:"stop_reason"`
	}
	json.Unmarshal(body, &result)

	fmt.Printf("[LLM] Stop Reason: %s, Content Blocks: %d\n", 
		result.StopReason, len(result.Content))

	return result.Content, nil
}

func main() {
	// 定义工具Schema
	tools := []Tool{
		{
			Name:        "get_weather",
			Description: "获取指定城市的天气信息",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"city": map[string]interface{}{
						"type":        "string",
						"description": "城市名称，例如：北京、上海",
					},
				},
				"required": []string{"city"},
			},
		},
		{
			Name:        "get_current_time",
			Description: "获取当前时间",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
	}

	messages := []Message{
		{
			Role:    "user",
			Content: "北京天气如何？现在几点了？",
		},
	}

	fmt.Println("=== 工具调用演示 ===\n")

	// 第一轮：LLM决定调用工具
	content, _ := callClaudeWithTools(messages, tools)

	// 添加assistant消息
	messages = append(messages, Message{
		Role:    "assistant",
		Content: content,
	})

	// 执行工具调用
	var toolResults []ContentBlock
	for _, block := range content {
		if block.Type == "tool_use" {
			fmt.Printf("\n[LLM决策] 调用工具: %s\n", block.Name)
			fmt.Printf("[参数] %v\n", block.Input)
			
			result := executeTool(block.Name, block.Input)
			resultJSON, _ := json.Marshal(result)
			
			toolResults = append(toolResults, ContentBlock{
				Type:      "tool_result",
				ToolUseID: block.ID,
				Content:   string(resultJSON),
			})
		}
	}

	// 第二轮：发送工具结果
	if len(toolResults) > 0 {
		messages = append(messages, Message{
			Role:    "user",
			Content: toolResults,
		})

		fmt.Println("\n[反馈工具结果给LLM]")
		finalContent, _ := callClaudeWithTools(messages, tools)

		for _, block := range finalContent {
			if block.Type == "text" {
				fmt.Printf("\n=== 最终回复 ===\n%s\n", block.Text)
			}
		}
	}
}
```

运行：
```bash
go run examples/day04_tool_calling.go
```

预期输出：
```
=== 工具调用演示 ===

[LLM] Stop Reason: tool_use, Content Blocks: 3

[LLM决策] 调用工具: get_weather
[参数] map[city:北京]
[Tool Execution] get_weather(city=北京)

[LLM决策] 调用工具: get_current_time
[参数] map[]
[Tool Execution] get_current_time()

[反馈工具结果给LLM]
[LLM] Stop Reason: end_turn, Content Blocks: 1

=== 最终回复 ===
北京今天天气晴，气温15度，湿度60%。现在时间是2025-01-18 14:30:00（北京时间）。
```

### 今日检查清单
- [ ] 理解了工具Schema的定义
- [ ] 能够解析tool_use块
- [ ] 实现了工具执行
- [ ] 完成了完整的工具调用循环

---

## 📚 Day 6-7: ReAct框架与Agent循环

### 今日目标
- ✅ 学习ReAct论文核心思想
- ✅ 实现ReAct循环
- ✅ 理解Agent与Chatbot的区别

### ReAct框架

**ReAct = Reasoning (推理) + Acting (行动)**

**循环流程**：
```
loop {
    Thought: LLM思考下一步做什么
    Action: 决定是否调用工具
    Observation: 工具执行结果
    
    if (任务完成) {
        Final Answer: 返回最终答案
        break
    }
}
```

### 实践：完整的Agent循环

创建 `examples/day06_react_agent.go`:

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type AgentWithTools struct {
	apiKey   string
	messages []interface{}
	tools    []Tool
	stepCount int
}

func NewAgent() *AgentWithTools {
	return &AgentWithTools{
		apiKey: os.Getenv("ANTHROPIC_API_KEY"),
		messages: make([]interface{}, 0),
		tools: []Tool{
			{
				Name:        "read_file",
				Description: "读取文件内容",
				InputSchema: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"path": map[string]string{
							"type":        "string",
							"description": "文件路径",
						},
					},
					"required": []string{"path"},
				},
			},
		},
	}
}

func (a *AgentWithTools) Run(userInput string) (string, error) {
	// 添加用户消息
	a.messages = append(a.messages, map[string]interface{}{
		"role":    "user",
		"content": userInput,
	})

	fmt.Println("\n=== Agent开始工作 ===")

	// ReAct循环
	for {
		a.stepCount++
		fmt.Printf("\n--- Step %d ---\n", a.stepCount)

		// 调用LLM
		content, stopReason, err := a.callLLM()
		if err != nil {
			return "", err
		}

		fmt.Printf("[LLM] Stop Reason: %s\n", stopReason)

		// 添加assistant消息
		a.messages = append(a.messages, map[string]interface{}{
			"role":    "assistant",
			"content": content,
		})

		// 检查是否有工具调用
		hasToolUse := false
		var toolResults []map[string]interface{}

		for _, block := range content {
			blockMap := block.(map[string]interface{})
			if blockMap["type"] == "tool_use" {
				hasToolUse = true
				
				toolName := blockMap["name"].(string)
				toolInput := blockMap["input"].(map[string]interface{})
				toolID := blockMap["id"].(string)

				fmt.Printf("[Action] 调用工具: %s(%v)\n", toolName, toolInput)

				// 执行工具
				result := a.executeTool(toolName, toolInput)
				fmt.Printf("[Observation] %v\n", result)

				// 收集工具结果
				resultJSON, _ := json.Marshal(result)
				toolResults = append(toolResults, map[string]interface{}{
					"type":        "tool_result",
					"tool_use_id": toolID,
					"content":     string(resultJSON),
				})
			} else if blockMap["type"] == "text" {
				fmt.Printf("[Thought] %s\n", blockMap["text"])
			}
		}

		// 如果没有工具调用，说明任务完成
		if !hasToolUse {
			fmt.Println("\n=== Agent完成任务 ===")
			
			// 提取最终答案
			for _, block := range content {
				blockMap := block.(map[string]interface{})
				if blockMap["type"] == "text" {
					return blockMap["text"].(string), nil
				}
			}
			break
		}

		// 添加工具结果消息
		a.messages = append(a.messages, map[string]interface{}{
			"role":    "user",
			"content": toolResults,
		})

		// 继续循环
	}

	return "", nil
}

func (a *AgentWithTools) callLLM() ([]interface{}, string, error) {
	reqBody, _ := json.Marshal(map[string]interface{}{
		"model":      "claude-3-5-sonnet-20241022",
		"max_tokens": 1024,
		"messages":   a.messages,
		"tools":      a.tools,
	})

	httpReq, _ := http.NewRequest("POST",
		"https://api.anthropic.com/v1/messages",
		bytes.NewReader(reqBody))
	httpReq.Header.Set("x-api-key", a.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	httpReq.Header.Set("content-type", "application/json")

	client := &http.Client{}
	resp, _ := client.Do(httpReq)
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Content    []interface{} `json:"content"`
		StopReason string        `json:"stop_reason"`
	}
	json.Unmarshal(body, &result)

	return result.Content, result.StopReason, nil
}

func (a *AgentWithTools) executeTool(name string, input map[string]interface{}) interface{} {
	switch name {
	case "read_file":
		path := input["path"].(string)
		content, err := os.ReadFile(path)
		if err != nil {
			return map[string]string{"error": err.Error()}
		}
		return map[string]string{"content": string(content)}
	default:
		return map[string]string{"error": "Unknown tool"}
	}
}

func main() {
	agent := NewAgent()

	// 测试任务
	result, err := agent.Run("请读取README.md文件，并告诉我这个项目是做什么的")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("\n=== 最终答案 ===\n%s\n", result)
}
```

### Agent vs Chatbot对比

| 特性 | Chatbot | Agent |
|------|---------|-------|
| 对话 | ✅ 多轮对话 | ✅ 多轮对话 |
| 工具 | ❌ 无工具能力 | ✅ 可调用外部工具 |
| 规划 | ❌ 被动响应 | ✅ 主动规划步骤 |
| 记忆 | ✅ 对话历史 | ✅ 对话历史 + 工作记忆 |
| 决策 | ❌ 直接回答 | ✅ 思考->行动->观察循环 |

### 今日检查清单
- [ ] 理解了ReAct框架
- [ ] 实现了完整的Agent循环
- [ ] 能区分Agent和Chatbot
- [ ] 理解了Thought-Action-Observation模式

---

## 📚 Day 8-10: 流式响应与事件驱动

### 今日目标
- ✅ 实现SSE流式响应
- ✅ 理解事件驱动架构
- ✅ 实现进度追踪

### 流式响应（SSE格式）

**为什么需要流式？**
- 实时反馈，用户体验更好
- 减少首字节时间
- 长文本生成不卡顿

**SSE格式示例**：
```
data: {"type":"message_start","message":{"id":"msg_123"}}

data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}

data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hello"}}

data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":" World"}}

data: {"type":"content_block_stop","index":0}

data: {"type":"message_delta","delta":{"stop_reason":"end_turn"}}

data: {"type":"message_stop"}
```

### 实践：实现流式Agent

创建 `examples/day08_streaming.go`:

```go
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func streamClaude(prompt string) error {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")

	reqBody, _ := json.Marshal(map[string]interface{}{
		"model":      "claude-3-5-sonnet-20241022",
		"max_tokens": 1024,
		"stream":     true, // 开启流式
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	})

	httpReq, _ := http.NewRequest("POST",
		"https://api.anthropic.com/v1/messages",
		bytes.NewReader(reqBody))
	httpReq.Header.Set("x-api-key", apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	httpReq.Header.Set("content-type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 逐行解析SSE流
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()

		// SSE格式：data: {...}
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")

		var event map[string]interface{}
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			continue
		}

		eventType := event["type"].(string)

		switch eventType {
		case "content_block_delta":
			delta := event["delta"].(map[string]interface{})
			if delta["type"] == "text_delta" {
				text := delta["text"].(string)
				fmt.Print(text) // 实时输出
			}
		case "message_stop":
			fmt.Println() // 换行
			return nil
		}
	}

	return scanner.Err()
}

func main() {
	fmt.Println("=== 流式响应演示 ===\n")
	fmt.Print("Claude: ")
	
	streamClaude("用100字介绍Go语言的优势")
}
```

运行：
```bash
go run examples/day08_streaming.go
```

你会看到文字逐字输出，而不是一次性显示。

### 事件驱动架构

**为什么AgentSDK使用事件？**
1. **进度追踪**：实时知道Agent在做什么
2. **人机协作**：工具执行前请求批准
3. **审计日志**：记录所有决策和操作
4. **流式输出**：文本逐字显示

**三通道设计**：
```
Progress通道: 实时进度（文本流、工具开始/结束）
Control通道: 人机交互（工具审批请求）
Monitor通道: 治理审计（状态变更、Token统计、错误）
```

### 今日检查清单
- [ ] 实现了SSE流式解析
- [ ] 理解了事件驱动架构的优势
- [ ] 了解了AgentSDK的三通道设计

---

## 📚 Day 11-14: 总结与实战

### 今日目标
- ✅ 回顾所有知识点
- ✅ 阅读AgentSDK源码
- ✅ 对比自己的实现

### 知识点总结

#### 1. LLM基础
- ✅ Token: 计费和窗口的单位
- ✅ Temperature: 控制随机性
- ✅ Context Window: 最大处理长度
- ✅ System Prompt: 定义AI角色

#### 2. 工具调用
- ✅ JSON Schema定义工具
- ✅ tool_use块解析
- ✅ 工具结果反馈
- ✅ 多轮对话循环

#### 3. ReAct框架
- ✅ Thought: 思考
- ✅ Action: 调用工具
- ✅ Observation: 观察结果
- ✅ Final Answer: 最终答案

#### 4. 流式响应
- ✅ SSE格式解析
- ✅ 逐字输出
- ✅ 事件驱动架构

### 对比学习：查看AgentSDK源码

```bash
cd /home/work/agentsdk

# 查看Provider接口
cat pkg/provider/interface.go

# 查看Anthropic实现
cat pkg/provider/anthropic.go

# 查看Agent核心循环
cat pkg/agent/processor.go

# 查看工具系统
cat pkg/tools/executor.go
```

**对比要点**：
1. 他们如何处理消息格式转换？
2. 工具Schema如何定义？
3. 流式响应如何解析？
4. 错误如何处理？

### 实战任务：扩展你的Agent

选择以下任务之一：

**任务1：添加新工具**
```go
// 实现一个计算器工具
{
    Name: "calculate",
    Description: "执行数学计算",
    InputSchema: map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{
            "expression": map[string]string{
                "type": "string",
                "description": "数学表达式，例如：2+3*4",
            },
        },
    },
}
```

**任务2：实现上下文压缩**
```go
func (a *Agent) compressHistory() {
    if a.totalTokens() > 150000 {
        // 总结前50条消息
        summary := a.summarize(a.messages[:50])
        a.messages = append(
            []Message{{Role: "user", Content: summary}},
            a.messages[50:]...,
        )
    }
}
```

**任务3：添加流式输出**
- 修改你的Agent，支持流式返回
- 逐字打印文本

### Week 1-2 总结检查清单

- [ ] 能独立调用Anthropic API
- [ ] 实现了多轮对话Agent
- [ ] 实现了工具调用循环
- [ ] 理解了ReAct框架
- [ ] 能解析SSE流式响应
- [ ] 阅读了部分AgentSDK源码
- [ ] 完成了至少一个扩展任务

---

## 🎯 Week 1-2 成果验收

### 必须完成的代码
1. ✅ `day01_hello_claude.go` - API调用
2. ✅ `day02_simple_agent.go` - 多轮对话
3. ✅ `day04_tool_calling.go` - 工具调用
4. ✅ `day06_react_agent.go` - ReAct循环
5. ✅ `day08_streaming.go` - 流式响应

### 知识点自测

**问题1**：Token和字符的区别是什么？
<details>
<summary>答案</summary>
Token是LLM处理的最小单位，不等于字符。英文1个词≈1-2 tokens，中文1个字≈1-2 tokens。
</details>

**问题2**：工具调用是LLM直接执行函数吗？
<details>
<summary>答案</summary>
不是！LLM只返回JSON（工具名+参数），你的代码负责解析和执行。
</details>

**问题3**：为什么需要消息历史？
<details>
<summary>答案</summary>
LLM是无状态的，每次调用都需要完整的对话历史才能"记住"之前的内容。
</details>

**问题4**：ReAct的三个步骤是什么？
<details>
<summary>答案</summary>
Thought（思考）→ Action（行动/调用工具）→ Observation（观察结果）
</details>

### 下一步

完成Week 1-2后，你已经掌握了AI Agent的核心概念！

继续前往：[Week 3: 快速搭建骨架](week03-skeleton.md)

---

## 📚 推荐阅读

### 必读文档
- [Anthropic Messages API](https://docs.anthropic.com/claude/reference/messages_post)
- [Tool Use Guide](https://docs.anthropic.com/claude/docs/tool-use)
- [Prompt Engineering](https://docs.anthropic.com/claude/docs/prompt-engineering)

### 进阶阅读
- [ReAct论文](https://arxiv.org/abs/2210.03629) - 只读Introduction
- [Google Context Engineering](https://cloud.google.com/blog/products/ai-machine-learning/context-engineering-for-ai-agents)

### 实战资源
- [Anthropic Cookbook](https://github.com/anthropics/anthropic-cookbook)
- [AgentSDK Examples](/home/work/agentsdk/examples/)

---

**恭喜你完成Week 1-2！🎉**

你已经从AI零基础成长为能够开发简单Agent的开发者。接下来我们将利用Go优势，快速搭建完整的AgentSDK骨架！

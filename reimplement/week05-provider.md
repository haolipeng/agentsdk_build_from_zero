# Week 5: Provider实现

> 实现Anthropic Provider，支持同步和流式调用

## 📅 时间规划
- **总时长**: 1周
- **目标**: 完成Provider抽象层和Anthropic实现

## 🎯 本周目标
- ✅ Provider接口定义
- ✅ Anthropic Provider实现
- ✅ 消息格式转换
- ✅ 流式响应处理

---

## 📚 Provider接口

### pkg/provider/interface.go

```go
package provider

type Provider interface {
	Name() string
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
	Stream(ctx context.Context, req *ChatRequest) (<-chan StreamChunk, error)
}

type ChatRequest struct {
	Messages     []types.Message
	Tools        []ToolDefinition
	MaxTokens    int
	Temperature  float64
	SystemPrompt string
}

type ChatResponse struct {
	Message    types.Message
	StopReason string
	Usage      TokenUsage
}

type TokenUsage struct {
	InputTokens  int
	OutputTokens int
}

type StreamChunk struct {
	Type     string
	Delta    string
	ToolCall *types.ToolCall
}

type ToolDefinition struct {
	Name        string
	Description string
	InputSchema map[string]interface{}
}
```

---

## 📚 Anthropic实现

### 关键难点：消息格式转换

**AgentSDK格式**：
```go
Message{
    Role: "assistant",
    ToolCalls: []ToolCall{{Name: "get_weather", ...}}
}
```

**Anthropic格式**：
```json
{
  "role": "assistant",
  "content": [
    {"type": "text", "text": "..."},
    {"type": "tool_use", "id": "...", "name": "get_weather", "input": {...}}
  ]
}
```

### pkg/provider/anthropic.go

```go
package provider

type AnthropicProvider struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

func NewAnthropicProvider(apiKey string) *AnthropicProvider {
	return &AnthropicProvider{
		apiKey:  apiKey,
		baseURL: "https://api.anthropic.com",
		client:  &http.Client{Timeout: 60 * time.Second},
	}
}

// 消息格式转换
func convertToAnthropicMessages(messages []types.Message) []map[string]interface{} {
	result := make([]map[string]interface{}, 0)
	
	for _, msg := range messages {
		if msg.Role == types.RoleSystem {
			continue // System prompt单独处理
		}

		content := make([]map[string]interface{}, 0)

		// 文本内容
		if msg.Content != "" {
			content = append(content, map[string]interface{}{
				"type": "text",
				"text": msg.Content,
			})
		}

		// 工具调用
		for _, tc := range msg.ToolCalls {
			content = append(content, map[string]interface{}{
				"type":  "tool_use",
				"id":    tc.ID,
				"name":  tc.Name,
				"input": tc.Arguments,
			})
		}

		// Tool结果
		if msg.Role == types.RoleTool {
			content = []map[string]interface{}{
				{
					"type":        "tool_result",
					"tool_use_id": msg.ToolCallID,
					"content":     msg.Content,
				},
			}
		}

		result = append(result, map[string]interface{}{
			"role":    string(msg.Role),
			"content": content,
		})
	}

	return result
}

func (p *AnthropicProvider) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	apiReq := map[string]interface{}{
		"model":      "claude-3-5-sonnet-20241022",
		"max_tokens": req.MaxTokens,
		"messages":   convertToAnthropicMessages(req.Messages),
	}

	if req.SystemPrompt != "" {
		apiReq["system"] = req.SystemPrompt
	}

	if len(req.Tools) > 0 {
		apiReq["tools"] = convertTools(req.Tools)
	}

	// HTTP调用...
	// 解析响应...
	// 转换回AgentSDK格式...
}
```

---

## 📚 流式响应

### pkg/provider/anthropic_stream.go

```go
func (p *AnthropicProvider) Stream(ctx context.Context, req *ChatRequest) (<-chan StreamChunk, error) {
	ch := make(chan StreamChunk, 100)

	go func() {
		defer close(ch)

		// 构造请求
		apiReq := map[string]interface{}{
			"model":      "claude-3-5-sonnet-20241022",
			"max_tokens": req.MaxTokens,
			"messages":   convertToAnthropicMessages(req.Messages),
			"stream":     true, // 开启流式
		}

		reqBody, _ := json.Marshal(apiReq)
		httpReq, _ := http.NewRequestWithContext(ctx, "POST",
			p.baseURL+"/v1/messages",
			bytes.NewReader(reqBody))
		httpReq.Header.Set("x-api-key", p.apiKey)
		httpReq.Header.Set("anthropic-version", "2023-06-01")
		httpReq.Header.Set("content-type", "application/json")

		resp, _ := p.client.Do(httpReq)
		defer resp.Body.Close()

		// 解析SSE流
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}

			data := strings.TrimPrefix(line, "data: ")
			
			var event map[string]interface{}
			json.Unmarshal([]byte(data), &event)

			switch event["type"].(string) {
			case "content_block_delta":
				delta := event["delta"].(map[string]interface{})
				if delta["type"] == "text_delta" {
					ch <- StreamChunk{
						Type:  "text",
						Delta: delta["text"].(string),
					}
				}
			case "message_stop":
				return
			}
		}
	}()

	return ch, nil
}
```

---

## 🎯 Week 5 检查清单

- [ ] Provider接口定义完成
- [ ] Anthropic同步调用正常
- [ ] 消息格式转换正确
- [ ] 流式响应解析正常
- [ ] 工具调用格式正确

**下一步**: [Week 6-7: Agent核心](week06-07-agent-core.md)

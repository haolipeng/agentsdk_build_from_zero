# 使用 ANTHROPIC_AUTH_TOKEN 指南

> 如果你已经有 `ANTHROPIC_AUTH_TOKEN` 环境变量，本指南告诉你如何配置

## 🔍 背景

Anthropic 官方标准环境变量名是 `ANTHROPIC_API_KEY`，但如果你使用的是其他工具（如Claude CLI等），可能已经设置了 `ANTHROPIC_AUTH_TOKEN`。

**好消息**: 两者可以兼容使用！

## ✅ 快速设置（推荐）

### 方法1: 使用设置脚本（最简单）

```bash
# 进入 reimplement 目录
cd /home/work/agentsdk/reimplement

# 运行设置脚本
source setup_env.sh
```

脚本会自动：
1. ✅ 检测 `ANTHROPIC_AUTH_TOKEN`
2. ✅ 自动设置 `ANTHROPIC_API_KEY=$ANTHROPIC_AUTH_TOKEN`
3. ✅ 验证格式
4. ✅ 显示确认信息

### 方法2: 手动设置环境变量

```bash
# 如果你已经有 ANTHROPIC_AUTH_TOKEN
export ANTHROPIC_API_KEY=$ANTHROPIC_AUTH_TOKEN

# 验证
echo $ANTHROPIC_API_KEY
```

### 方法3: 在 ~/.bashrc 中永久设置

编辑 `~/.bashrc` 或 `~/.zshrc`：

```bash
# 添加这一行
export ANTHROPIC_API_KEY=$ANTHROPIC_AUTH_TOKEN

# 或者如果你想保持灵活性
if [ -n "$ANTHROPIC_AUTH_TOKEN" ] && [ -z "$ANTHROPIC_API_KEY" ]; then
    export ANTHROPIC_API_KEY=$ANTHROPIC_AUTH_TOKEN
fi
```

然后重新加载：
```bash
source ~/.bashrc  # 或 source ~/.zshrc
```

## 🔧 代码级别兼容

### 使用辅助函数（推荐）

在你的Go代码中使用 `helper.go` 提供的函数：

```go
// 复制 helper.go 中的 GetAnthropicAPIKey 函数到你的项目

func main() {
    apiKey, err := GetAnthropicAPIKey()
    if err != nil {
        log.Fatal(err)
    }

    // 使用 apiKey...
}
```

### 修改示例代码

将学习文档中的所有示例代码：

```go
// 原来
apiKey := os.Getenv("ANTHROPIC_API_KEY")

// 改为
apiKey := os.Getenv("ANTHROPIC_AUTH_TOKEN")
```

或使用兼容写法：

```go
apiKey := os.Getenv("ANTHROPIC_API_KEY")
if apiKey == "" {
    apiKey = os.Getenv("ANTHROPIC_AUTH_TOKEN")
}
if apiKey == "" {
    log.Fatal("需要设置 ANTHROPIC_API_KEY 或 ANTHROPIC_AUTH_TOKEN")
}
```

## 🧪 测试验证

### 验证环境变量

```bash
# 测试1: 检查变量是否设置
env | grep ANTHROPIC

# 应该看到:
# ANTHROPIC_AUTH_TOKEN=sk-ant-xxx
# ANTHROPIC_API_KEY=sk-ant-xxx
```

### 测试 API 调用

```bash
# 使用 curl 测试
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

如果返回正常的JSON响应（而不是401错误），说明API Key有效！

### 测试 helper.go

```bash
cd /home/work/agentsdk/reimplement

# 运行辅助函数测试
go run helper.go

# 应该看到:
# [INFO] 使用 ANTHROPIC_AUTH_TOKEN 作为 API Key
# ✅ API Key 已加载: sk-ant-api03-...
```

## 📚 更新学习文档

### Week 1-2 代码示例修改

找到 `week01-02-ai-basics.md` 中的所有示例代码，将：

```go
apiKey := os.Getenv("ANTHROPIC_API_KEY")
```

统一改为：

```go
apiKey, err := GetAnthropicAPIKey()  // 使用辅助函数
if err != nil {
    log.Fatal(err)
}
```

### 创建你的项目模板

```bash
mkdir -p ~/myagentsdk
cd ~/myagentsdk

# 复制辅助函数
cp /home/work/agentsdk/reimplement/helper.go .

# 创建第一个示例
cat > day01_hello_claude.go << 'EOF'
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
)

// 复制 helper.go 中的 GetAnthropicAPIKey 函数到这里
// ... (省略，完整代码见 helper.go)

func callClaude(apiKey, prompt string) (string, error) {
    reqBody, _ := json.Marshal(map[string]interface{}{
        "model":      "claude-3-5-sonnet-20241022",
        "max_tokens": 1024,
        "messages": []map[string]string{
            {"role": "user", "content": prompt},
        },
    })

    req, _ := http.NewRequest("POST",
        "https://api.anthropic.com/v1/messages",
        bytes.NewReader(reqBody))
    req.Header.Set("x-api-key", apiKey)
    req.Header.Set("anthropic-version", "2023-06-01")
    req.Header.Set("content-type", "application/json")

    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    body, _ := io.ReadAll(resp.Body)

    var result struct {
        Content []struct {
            Text string `json:"text"`
        } `json:"content"`
    }
    json.Unmarshal(body, &result)

    return result.Content[0].Text, nil
}

func main() {
    apiKey, err := GetAnthropicAPIKey()
    if err != nil {
        fmt.Printf("错误: %v\n", err)
        return
    }

    response, err := callClaude(apiKey, "Hello!")
    if err != nil {
        fmt.Printf("调用失败: %v\n", err)
        return
    }

    fmt.Printf("Claude: %s\n", response)
}
EOF

# 运行测试
go run day01_hello_claude.go
```

## ⚠️ 常见问题

### Q1: 我设置了 ANTHROPIC_AUTH_TOKEN，但还是提示找不到 API Key？

**A**: 检查：
1. 环境变量是否在当前shell会话中生效
   ```bash
   echo $ANTHROPIC_AUTH_TOKEN
   ```
2. 是否运行了 `source setup_env.sh`
3. 代码中是否使用了兼容的读取方式

### Q2: API Key 格式警告是什么意思？

**A**: Anthropic 的 API Key 格式是 `sk-ant-api03-xxx`，以 `sk-ant-` 开头。如果你的token不是这个格式，可能是：
- 不是 Anthropic 的 API Key
- 格式错误
- 是其他服务的 token

### Q3: 能不能两个变量都不设置，改用配置文件？

**A**: 可以！在后续的实现中，你可以从配置文件读取：

```go
type Config struct {
    AnthropicAPIKey string `yaml:"anthropic_api_key"`
}

// 从配置文件加载
func loadConfig() (*Config, error) {
    data, _ := os.ReadFile("config.yaml")
    var cfg Config
    yaml.Unmarshal(data, &cfg)
    return &cfg, nil
}
```

## 🎯 总结

| 方法 | 优点 | 缺点 |
|------|------|------|
| **方法1: 使用脚本** | 最简单，一键设置 | 每次新shell需要重新运行 |
| **方法2: ~/.bashrc** | 永久生效，自动加载 | 需要修改配置文件 |
| **方法3: 代码兼容** | 最灵活，支持两种变量 | 需要修改所有示例代码 |

**推荐**:
- 开发阶段：使用**方法1**（脚本），快速方便
- 长期使用：使用**方法2**（~/.bashrc），自动生效
- 生产环境：使用**方法3**（代码兼容）+ 配置文件

---

## 📞 需要帮助？

如果还有问题，检查：
1. ✅ `echo $ANTHROPIC_AUTH_TOKEN` 是否有输出
2. ✅ API Key 是否以 `sk-ant-` 开头
3. ✅ 是否运行了 `source setup_env.sh`
4. ✅ 使用 curl 测试 API 是否可用

**现在开始学习吧！** 🚀

运行 `source setup_env.sh` 后，就可以按照 `week01-02-ai-basics.md` 开始Day 1的学习了！

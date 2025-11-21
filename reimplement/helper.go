package main

import (
	"fmt"
	"os"
)

// GetAnthropicAPIKey 获取 Anthropic API Key
// 支持 ANTHROPIC_API_KEY 和 ANTHROPIC_AUTH_TOKEN 两种环境变量
func GetAnthropicAPIKey() (string, error) {
	// 优先使用 ANTHROPIC_API_KEY（官方标准）
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	
	// 如果没有，尝试 ANTHROPIC_AUTH_TOKEN
	if apiKey == "" {
		apiKey = os.Getenv("ANTHROPIC_AUTH_TOKEN")
		if apiKey != "" {
			fmt.Println("[INFO] 使用 ANTHROPIC_AUTH_TOKEN 作为 API Key")
		}
	}
	
	if apiKey == "" {
		return "", fmt.Errorf("未找到 API Key，请设置 ANTHROPIC_API_KEY 或 ANTHROPIC_AUTH_TOKEN 环境变量")
	}
	
	// 验证格式（Anthropic API Key 以 sk-ant- 开头）
	if len(apiKey) < 10 || apiKey[:7] != "sk-ant-" {
		fmt.Printf("[WARN] API Key 格式可能不正确（应以 sk-ant- 开头），当前: %s...\n", apiKey[:min(10, len(apiKey))])
	}
	
	return apiKey, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// 使用示例
func main() {
	apiKey, err := GetAnthropicAPIKey()
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		fmt.Println("\n设置方法:")
		fmt.Println("  export ANTHROPIC_AUTH_TOKEN=sk-ant-xxx")
		fmt.Println("或")
		fmt.Println("  export ANTHROPIC_API_KEY=sk-ant-xxx")
		os.Exit(1)
	}
	
	fmt.Printf("✅ API Key 已加载: %s...\n", apiKey[:20])
}

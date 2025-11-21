package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/wordflowlab/agentsdk/pkg/agent"
	"github.com/wordflowlab/agentsdk/pkg/provider"
	"github.com/wordflowlab/agentsdk/pkg/sandbox"
	"github.com/wordflowlab/agentsdk/pkg/store"
	"github.com/wordflowlab/agentsdk/pkg/tools"
	"github.com/wordflowlab/agentsdk/pkg/tools/builtin"
	"github.com/wordflowlab/agentsdk/pkg/types"
)

const (
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorCyan   = "\033[36m"
	colorYellow = "\033[33m"
)

func main() {
	fmt.Printf("%s╔═══════════════════════════════════════════════════════════╗%s\n", colorCyan, colorReset)
	fmt.Printf("%s║   AgentSDK - Skills Package Advanced Demo               ║%s\n", colorCyan, colorReset)
	fmt.Printf("%s║   Demonstrates professional Skills integration           ║%s\n", colorCyan, colorReset)
	fmt.Printf("%s╚═══════════════════════════════════════════════════════════╝%s\n\n", colorCyan, colorReset)

	// Check API key
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		log.Fatal("Error: ANTHROPIC_API_KEY environment variable is required")
	}

	ctx := context.Background()

	// Create tool registry
	toolRegistry := tools.NewRegistry()
	builtin.RegisterAll(toolRegistry)

	// Create dependencies
	deps := createDependencies(toolRegistry)

	// Create agent with Skills
	agentConfig := &types.AgentConfig{
		AgentID:    "skills-demo-agent",
		TemplateID: "code-assistant",
		ModelConfig: &types.ModelConfig{
			Provider: "anthropic",
			Model:    "claude-sonnet-4-5",
			APIKey:   apiKey,
		},
		Sandbox: &types.SandboxConfig{
			Kind:    types.SandboxKindLocal,
			WorkDir: "./workspace",
		},
		SkillsPackageConfig: &types.SkillsPackageConfig{
			Path: "../skills-package/skills",
		},
	}

	ag, err := agent.Create(ctx, agentConfig, deps)
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}
	defer ag.Close()

	printSuccess("✓ Agent created with Skills Package loaded")
	fmt.Println()

	// Run demonstrations
	scenarios := []struct {
		name        string
		prompt      string
		skillName   string
		description string
	}{
		{
			name:        "Go Code Review",
			skillName:   "go-code-review",
			description: "Review Go code with best practices",
			prompt: `请审查以下 Go 代码，检查错误处理、并发安全和性能问题：

` + "```go" + `
func GetUser(id string) (*User, error) {
    query := fmt.Sprintf("SELECT * FROM users WHERE id = '%s'", id)
    row := db.QueryRow(query)

    var user User
    err := row.Scan(&user.ID, &user.Name)

    return &user, err
}

type Counter struct {
    count int
}

func (c *Counter) Increment() {
    c.count++
}
` + "```",
		},
		{
			name:        "Security Audit",
			skillName:   "security-audit",
			description: "Identify security vulnerabilities",
			prompt: `请对以下代码进行安全审计，重点检查 OWASP Top 10 相关问题：

` + "```go" + `
func HandleUpload(w http.ResponseWriter, r *http.Request) {
    file, header, _ := r.FormFile("file")
    defer file.Close()

    filename := header.Filename
    dst, _ := os.Create("./uploads/" + filename)
    defer dst.Close()

    io.Copy(dst, file)
    fmt.Fprintf(w, "File uploaded: %s", filename)
}
` + "```",
		},
		{
			name:        "Technical Writing",
			skillName:   "technical-writing",
			description: "Create professional documentation",
			prompt: `请为一个 HTTP 中间件函数编写完整的 API 文档，包括：
1. 函数描述
2. 参数说明
3. 使用示例
4. 注意事项

函数签名: func RateLimitMiddleware(limit int, window time.Duration) func(http.Handler) http.Handler`,
		},
	}

	for i, scenario := range scenarios {
		printSection(fmt.Sprintf("Demo %d: %s", i+1, scenario.name))
		printInfo(fmt.Sprintf("Skill: %s", scenario.skillName))
		printInfo(fmt.Sprintf("Description: %s", scenario.description))
		fmt.Println()
		printInfo("Prompt:")
		fmt.Println(scenario.prompt)
		fmt.Println()

		// Chat with agent
		result, err := ag.Chat(ctx, scenario.prompt)
		if err != nil {
			printError(fmt.Sprintf("✗ Failed: %v", err))
			continue
		}

		fmt.Println()
		printSuccess(fmt.Sprintf("✓ Status: %s", result.Status))
		fmt.Println()
		printInfo("Response:")
		fmt.Println(result.Text)
		fmt.Println()
		fmt.Println(strings.Repeat("=", 60))
		fmt.Println()
	}

	printSuccess("\n✓ All demonstrations completed!")
}

func createDependencies(toolRegistry *tools.Registry) *agent.Dependencies {
	// Store
	jsonStore, err := store.NewJSONStore("./.agentsdk-skills")
	if err != nil {
		log.Fatalf("Failed to create store: %v", err)
	}

	// Template Registry
	templateRegistry := agent.NewTemplateRegistry()
	templateRegistry.Register(&types.AgentTemplateDefinition{
		ID:    "code-assistant",
		Model: "claude-sonnet-4-5",
		SystemPrompt: `You are an expert software engineering assistant with deep knowledge of:

- Code quality and best practices
- Security auditing and OWASP Top 10
- Technical documentation writing

When reviewing code or answering questions, always:
1. Be specific and actionable
2. Provide clear examples
3. Explain the "why" behind recommendations
4. Prioritize security and correctness

You have access to professional Skills that provide detailed guidelines.
Leverage these Skills to give comprehensive, expert-level advice.`,
		Tools: []interface{}{},
	})

	return &agent.Dependencies{
		Store:            jsonStore,
		SandboxFactory:   sandbox.NewFactory(),
		ToolRegistry:     toolRegistry,
		ProviderFactory:  &provider.AnthropicFactory{},
		TemplateRegistry: templateRegistry,
	}
}

// Utility functions
func printSection(title string) {
	fmt.Printf("\n%s=== %s ===%s\n", colorCyan, title, colorReset)
}

func printInfo(msg string) {
	fmt.Printf("%s%s%s\n", colorYellow, msg, colorReset)
}

func printSuccess(msg string) {
	fmt.Printf("%s%s%s\n", colorGreen, msg, colorReset)
}

func printError(msg string) {
	fmt.Printf("\033[31m%s\033[0m\n", msg)
}

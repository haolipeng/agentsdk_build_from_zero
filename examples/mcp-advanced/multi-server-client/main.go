package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/wordflowlab/agentsdk/pkg/agent"
	"github.com/wordflowlab/agentsdk/pkg/provider"
	"github.com/wordflowlab/agentsdk/pkg/sandbox"
	"github.com/wordflowlab/agentsdk/pkg/store"
	"github.com/wordflowlab/agentsdk/pkg/tools"
	"github.com/wordflowlab/agentsdk/pkg/tools/builtin"
	"github.com/wordflowlab/agentsdk/pkg/tools/mcp"
	"github.com/wordflowlab/agentsdk/pkg/types"
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
)

// MultiServerDemo demonstrates advanced MCP Server integration
type MultiServerDemo struct {
	ctx          context.Context
	cancel       context.CancelFunc
	agent        *agent.Agent
	mcpManager   *mcp.MCPManager
	toolRegistry *tools.Registry
	servers      []ServerConfig
	healthTicker *time.Ticker
	wg           sync.WaitGroup
}

// ServerConfig holds MCP server configuration
type ServerConfig struct {
	ID          string
	Endpoint    string
	Description string
	Required    bool
	RetryCount  int
	Timeout     time.Duration
}

// NewMultiServerDemo creates a new demo instance
func NewMultiServerDemo() *MultiServerDemo {
	ctx, cancel := context.WithCancel(context.Background())

	return &MultiServerDemo{
		ctx:          ctx,
		cancel:       cancel,
		healthTicker: time.NewTicker(30 * time.Second),
		servers: []ServerConfig{
			{
				ID:          "database",
				Endpoint:    getEnvOrDefault("DB_MCP_ENDPOINT", "http://localhost:8080/mcp"),
				Description: "Database operations (SQLite)",
				Required:    false, // Non-critical server
				RetryCount:  3,
				Timeout:     10 * time.Second,
			},
			{
				ID:          "github",
				Endpoint:    getEnvOrDefault("GITHUB_MCP_ENDPOINT", "http://localhost:8081/mcp"),
				Description: "GitHub API integration",
				Required:    false,
				RetryCount:  3,
				Timeout:     15 * time.Second,
			},
		},
	}
}

// Initialize sets up the agent and MCP servers
func (d *MultiServerDemo) Initialize() error {
	printSection("Initialization")

	// 1. Create tool registry
	d.toolRegistry = tools.NewRegistry()
	builtin.RegisterAll(d.toolRegistry)
	printInfo("✓ Built-in tools registered")

	// 2. Create MCP Manager
	d.mcpManager = mcp.NewMCPManager(d.toolRegistry)
	printInfo("✓ MCP Manager created")

	// 3. Add and connect MCP servers concurrently
	if err := d.setupMCPServers(); err != nil {
		return fmt.Errorf("failed to setup MCP servers: %w", err)
	}

	// 4. Create Agent
	if err := d.createAgent(); err != nil {
		return fmt.Errorf("failed to create agent: %w", err)
	}

	// 5. Start health monitoring
	d.startHealthMonitoring()

	printSuccess("✓ Initialization complete")
	return nil
}

// setupMCPServers adds and connects to all MCP servers with error handling
func (d *MultiServerDemo) setupMCPServers() error {
	printSubSection("Setting up MCP Servers")

	var (
		mu          sync.Mutex
		wg          sync.WaitGroup
		errors      []error
		connected   []string
		failed      []string
	)

	// Connect to servers concurrently
	for _, serverCfg := range d.servers {
		wg.Add(1)
		go func(cfg ServerConfig) {
			defer wg.Done()

			printInfo(fmt.Sprintf("Connecting to %s (%s)...", cfg.ID, cfg.Endpoint))

			// Add server
			_, err := d.mcpManager.AddServer(&mcp.MCPServerConfig{
				ServerID: cfg.ID,
				Endpoint: cfg.Endpoint,
			})

			if err != nil {
				mu.Lock()
				errors = append(errors, fmt.Errorf("%s: %w", cfg.ID, err))
				failed = append(failed, cfg.ID)
				mu.Unlock()
				printError(fmt.Sprintf("✗ Failed to add %s: %v", cfg.ID, err))
				return
			}

			// Connect with retry
			ctx, cancel := context.WithTimeout(d.ctx, cfg.Timeout)
			defer cancel()

			err = d.retryConnect(ctx, cfg.ID, cfg.RetryCount)

			mu.Lock()
			if err != nil {
				errors = append(errors, fmt.Errorf("%s: %w", cfg.ID, err))
				failed = append(failed, cfg.ID)
				printError(fmt.Sprintf("✗ Failed to connect to %s: %v", cfg.ID, err))
			} else {
				connected = append(connected, cfg.ID)
				server := d.mcpManager.GetServer(cfg.ID)
				if server != nil {
					toolCount := server.GetToolCount()
					printSuccess(fmt.Sprintf("✓ Connected to %s (%d tools)", cfg.ID, toolCount))
				}
			}
			mu.Unlock()
		}(serverCfg)
	}

	wg.Wait()

	// Print summary
	fmt.Println()
	printInfo(fmt.Sprintf("Connected servers: %d/%d", len(connected), len(d.servers)))
	if len(connected) > 0 {
		for _, id := range connected {
			printSuccess(fmt.Sprintf("  ✓ %s", id))
		}
	}
	if len(failed) > 0 {
		for _, id := range failed {
			printWarning(fmt.Sprintf("  ✗ %s (will continue without it)", id))
		}
	}

	// Check if any required servers failed
	for _, cfg := range d.servers {
		if cfg.Required {
			for _, failedID := range failed {
				if failedID == cfg.ID {
					return fmt.Errorf("required server %s failed to connect", cfg.ID)
				}
			}
		}
	}

	return nil
}

// retryConnect attempts to connect with exponential backoff
func (d *MultiServerDemo) retryConnect(ctx context.Context, serverID string, maxRetries int) error {
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		err := d.mcpManager.ConnectServer(ctx, serverID)
		if err == nil {
			return nil
		}

		lastErr = err

		if i < maxRetries-1 {
			delay := time.Duration(i+1) * time.Second
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
				// Retry
			}
		}
	}

	return fmt.Errorf("max retries exceeded: %w", lastErr)
}

// createAgent creates the agent with all available tools
func (d *MultiServerDemo) createAgent() error {
	printSubSection("Creating Agent")

	deps := d.createDependencies()

	agentConfig := &types.AgentConfig{
		AgentID:    "multi-server-agent",
		TemplateID: "assistant",
		ModelConfig: &types.ModelConfig{
			Provider: "anthropic",
			Model:    "claude-sonnet-4-5",
			APIKey:   os.Getenv("ANTHROPIC_API_KEY"),
		},
		Sandbox: &types.SandboxConfig{
			Kind:    types.SandboxKindLocal,
			WorkDir: "./workspace",
		},
	}

	ag, err := agent.Create(d.ctx, agentConfig, deps)
	if err != nil {
		return err
	}

	d.agent = ag
	printSuccess(fmt.Sprintf("✓ Agent created: %s", ag.ID()))

	// List all available tools
	allTools := d.toolRegistry.List()
	printInfo(fmt.Sprintf("Total available tools: %d", len(allTools)))

	return nil
}

// createDependencies creates agent dependencies
func (d *MultiServerDemo) createDependencies() *agent.Dependencies {
	// Store
	jsonStore, err := store.NewJSONStore("./.agentsdk-multi")
	if err != nil {
		log.Fatalf("Failed to create store: %v", err)
	}

	// Template Registry
	templateRegistry := agent.NewTemplateRegistry()
	templateRegistry.Register(&types.AgentTemplateDefinition{
		ID:    "assistant",
		Model: "claude-sonnet-4-5",
		SystemPrompt: `You are a helpful assistant with access to multiple tool servers:

- **Database Server**: Query and manage SQLite databases
- **GitHub Server**: Interact with GitHub repositories, issues, and pull requests
- **File System**: Built-in file operations

You can use these tools together to accomplish complex tasks.
For example, you can query a database and create a GitHub issue based on the results.`,
		Tools: []interface{}{}, // Use all available tools
	})

	return &agent.Dependencies{
		Store:            jsonStore,
		SandboxFactory:   sandbox.NewFactory(),
		ToolRegistry:     d.toolRegistry,
		ProviderFactory:  &provider.AnthropicFactory{},
		TemplateRegistry: templateRegistry,
	}
}

// startHealthMonitoring starts background health checks
func (d *MultiServerDemo) startHealthMonitoring() {
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()

		for {
			select {
			case <-d.ctx.Done():
				return
			case <-d.healthTicker.C:
				d.checkHealth()
			}
		}
	}()
}

// checkHealth performs health checks on all servers
func (d *MultiServerDemo) checkHealth() {
	serverCount := d.mcpManager.GetServerCount()
	toolCount := d.mcpManager.GetTotalToolCount()

	printInfo(fmt.Sprintf("Health Check: %d servers, %d tools", serverCount, toolCount))
}

// RunDemo runs the demonstration
func (d *MultiServerDemo) RunDemo() error {
	printSection("Running Demonstrations")

	// Subscribe to agent events
	eventCh := d.agent.Subscribe([]types.AgentChannel{types.ChannelProgress}, nil)
	go d.handleEvents(eventCh)

	// Demo scenarios
	scenarios := []struct {
		name   string
		prompt string
	}{
		{
			name:   "Database Query",
			prompt: "请查询数据库中所有用户的信息，并告诉我一共有多少用户",
		},
		{
			name:   "GitHub Integration",
			prompt: "请查询 golang/go 仓库的基本信息，包括 star 数量和最近更新时间",
		},
		{
			name:   "Cross-Server Task",
			prompt: "请查询数据库中的用户数据，然后将统计结果保存到一个文件中",
		},
		{
			name:   "Complex Analysis",
			prompt: "搜索 GitHub 上最流行的 5 个 Go 语言项目，并将结果以表格形式保存到 popular_go_projects.md 文件",
		},
	}

	for i, scenario := range scenarios {
		printSubSection(fmt.Sprintf("Demo %d: %s", i+1, scenario.name))
		printInfo(fmt.Sprintf("Prompt: %s", scenario.prompt))
		fmt.Println()

		result, err := d.agent.Chat(d.ctx, scenario.prompt)
		if err != nil {
			printError(fmt.Sprintf("✗ Failed: %v", err))
			continue
		}

		fmt.Println()
		printSuccess(fmt.Sprintf("✓ Status: %s", result.Status))
		printInfo(fmt.Sprintf("Result: %s", result.Text))
		fmt.Println()

		// Pause between demos
		if i < len(scenarios)-1 {
			time.Sleep(2 * time.Second)
		}
	}

	return nil
}

// handleEvents processes agent events
func (d *MultiServerDemo) handleEvents(eventCh <-chan types.Envelope) {
	for envelope := range eventCh {
		if evt, ok := envelope.Event.(types.EventType); ok {
			switch e := evt.(type) {
			case *types.ProgressTextChunkEvent:
				fmt.Print(e.Delta)
			case *types.ProgressToolStartEvent:
				printToolCall(e.Call.Name)
			case *types.ProgressToolResultEvent:
				printToolResult(e.Call.Name, e.Result.IsError)
			case *types.ProgressToolErrorEvent:
				printError(fmt.Sprintf("[Tool Error] %s: %s", e.Call.Name, e.Error))
			}
		}
	}
}

// Close cleans up resources
func (d *MultiServerDemo) Close() {
	printSection("Shutting Down")

	d.cancel()
	d.healthTicker.Stop()

	if d.agent != nil {
		d.agent.Close()
		printInfo("✓ Agent closed")
	}

	d.wg.Wait()
	printSuccess("✓ Shutdown complete")
}

// Utility functions
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func printSection(title string) {
	fmt.Printf("\n%s=== %s ===%s\n\n", colorCyan, title, colorReset)
}

func printSubSection(title string) {
	fmt.Printf("\n%s--- %s ---%s\n", colorBlue, title, colorReset)
}

func printInfo(msg string) {
	fmt.Printf("%s%s%s\n", colorBlue, msg, colorReset)
}

func printSuccess(msg string) {
	fmt.Printf("%s%s%s\n", colorGreen, msg, colorReset)
}

func printWarning(msg string) {
	fmt.Printf("%s%s%s\n", colorYellow, msg, colorReset)
}

func printError(msg string) {
	fmt.Printf("%s%s%s\n", colorRed, msg, colorReset)
}

func printToolCall(toolName string) {
	fmt.Printf("\n%s[Tool] %s%s\n", colorPurple, toolName, colorReset)
}

func printToolResult(toolName string, isError bool) {
	if isError {
		fmt.Printf("%s[Tool Error] %s failed%s\n", colorRed, toolName, colorReset)
	} else {
		fmt.Printf("%s[Tool Success] %s completed%s\n", colorGreen, toolName, colorReset)
	}
}

func main() {
	fmt.Printf("%s╔════════════════════════════════════════════════════════╗%s\n", colorCyan, colorReset)
	fmt.Printf("%s║   AgentSDK - Multi-Server MCP Integration Demo       ║%s\n", colorCyan, colorReset)
	fmt.Printf("%s║   Demonstrates advanced MCP server management         ║%s\n", colorCyan, colorReset)
	fmt.Printf("%s╚════════════════════════════════════════════════════════╝%s\n\n", colorCyan, colorReset)

	// Check prerequisites
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		printError("Error: ANTHROPIC_API_KEY environment variable is required")
		printInfo("Get your API key at: https://console.anthropic.com/")
		os.Exit(1)
	}

	// Create demo
	demo := NewMultiServerDemo()
	defer demo.Close()

	// Setup signal handling for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigCh
		printWarning("\nReceived interrupt signal, shutting down...")
		demo.Close()
		os.Exit(0)
	}()

	// Initialize
	if err := demo.Initialize(); err != nil {
		printError(fmt.Sprintf("Initialization failed: %v", err))
		printWarning("Tip: Make sure MCP servers are running:")
		printInfo("  Terminal 1: cd examples/mcp-advanced/database-server && go run main.go")
		printInfo("  Terminal 2: cd examples/mcp-advanced/github-server && go run main.go")
		os.Exit(1)
	}

	// Run demonstrations
	if err := demo.RunDemo(); err != nil {
		printError(fmt.Sprintf("Demo failed: %v", err))
		os.Exit(1)
	}

	printSection("Demo Complete")
	printSuccess("All demonstrations completed successfully!")
	printInfo("\nPress Ctrl+C to exit")

	// Keep running for health monitoring
	select {}
}

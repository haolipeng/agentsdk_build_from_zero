package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// GitHubServer is a MCP server that provides GitHub API operations
type GitHubServer struct {
	token      string
	httpClient *http.Client
}

// NewGitHubServer creates a new GitHub MCP server
func NewGitHubServer(token string) *GitHubServer {
	return &GitHubServer{
		token: token,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// HandleMCP handles MCP requests
func (s *GitHubServer) HandleMCP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req JSONRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.sendError(w, nil, -32700, "Parse error")
		return
	}

	log.Printf("Received request: %s", req.Method)

	var response JSONRPCResponse
	response.JSONRPC = "2.0"
	response.ID = req.ID

	switch req.Method {
	case "tools/list":
		response.Result = s.getToolsList()
	case "tools/call":
		result, err := s.callTool(r.Context(), req.Params)
		if err != nil {
			response.Error = &RPCError{
				Code:    -32603,
				Message: err.Error(),
			}
		} else {
			response.Result = result
		}
	default:
		response.Error = &RPCError{
			Code:    -32601,
			Message: "Method not found",
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// getToolsList returns available GitHub tools
func (s *GitHubServer) getToolsList() map[string]interface{} {
	return map[string]interface{}{
		"tools": []map[string]interface{}{
			{
				"name":        "github_get_repo",
				"description": "Get information about a GitHub repository",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"owner": map[string]interface{}{
							"type":        "string",
							"description": "Repository owner (username or organization)",
						},
						"repo": map[string]interface{}{
							"type":        "string",
							"description": "Repository name",
						},
					},
					"required": []string{"owner", "repo"},
				},
			},
			{
				"name":        "github_list_issues",
				"description": "List issues for a repository",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"owner": map[string]interface{}{
							"type":        "string",
							"description": "Repository owner",
						},
						"repo": map[string]interface{}{
							"type":        "string",
							"description": "Repository name",
						},
						"state": map[string]interface{}{
							"type":        "string",
							"description": "Issue state: open, closed, or all",
							"enum":        []string{"open", "closed", "all"},
							"default":     "open",
						},
						"limit": map[string]interface{}{
							"type":        "integer",
							"description": "Maximum number of issues to return",
							"default":     10,
						},
					},
					"required": []string{"owner", "repo"},
				},
			},
			{
				"name":        "github_create_issue",
				"description": "Create a new issue in a repository",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"owner": map[string]interface{}{
							"type":        "string",
							"description": "Repository owner",
						},
						"repo": map[string]interface{}{
							"type":        "string",
							"description": "Repository name",
						},
						"title": map[string]interface{}{
							"type":        "string",
							"description": "Issue title",
						},
						"body": map[string]interface{}{
							"type":        "string",
							"description": "Issue body/description",
						},
						"labels": map[string]interface{}{
							"type":        "array",
							"description": "Labels to add to the issue",
							"items":       map[string]interface{}{"type": "string"},
						},
					},
					"required": []string{"owner", "repo", "title"},
				},
			},
			{
				"name":        "github_list_prs",
				"description": "List pull requests for a repository",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"owner": map[string]interface{}{
							"type":        "string",
							"description": "Repository owner",
						},
						"repo": map[string]interface{}{
							"type":        "string",
							"description": "Repository name",
						},
						"state": map[string]interface{}{
							"type":        "string",
							"description": "PR state: open, closed, or all",
							"enum":        []string{"open", "closed", "all"},
							"default":     "open",
						},
						"limit": map[string]interface{}{
							"type":        "integer",
							"description": "Maximum number of PRs to return",
							"default":     10,
						},
					},
					"required": []string{"owner", "repo"},
				},
			},
			{
				"name":        "github_search_repos",
				"description": "Search for repositories on GitHub",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"query": map[string]interface{}{
							"type":        "string",
							"description": "Search query (e.g., 'language:go stars:>1000')",
						},
						"sort": map[string]interface{}{
							"type":        "string",
							"description": "Sort field: stars, forks, updated",
							"enum":        []string{"stars", "forks", "updated"},
							"default":     "stars",
						},
						"limit": map[string]interface{}{
							"type":        "integer",
							"description": "Maximum number of results",
							"default":     10,
						},
					},
					"required": []string{"query"},
				},
			},
			{
				"name":        "github_get_file",
				"description": "Get contents of a file from a repository",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"owner": map[string]interface{}{
							"type":        "string",
							"description": "Repository owner",
						},
						"repo": map[string]interface{}{
							"type":        "string",
							"description": "Repository name",
						},
						"path": map[string]interface{}{
							"type":        "string",
							"description": "File path in the repository",
						},
						"ref": map[string]interface{}{
							"type":        "string",
							"description": "Branch, tag, or commit SHA (default: main branch)",
						},
					},
					"required": []string{"owner", "repo", "path"},
				},
			},
		},
	}
}

// callTool executes a GitHub tool
func (s *GitHubServer) callTool(ctx context.Context, params map[string]interface{}) (map[string]interface{}, error) {
	toolName, ok := params["name"].(string)
	if !ok {
		return nil, fmt.Errorf("tool name is required")
	}

	args, _ := params["arguments"].(map[string]interface{})

	switch toolName {
	case "github_get_repo":
		return s.getRepository(ctx, args)
	case "github_list_issues":
		return s.listIssues(ctx, args)
	case "github_create_issue":
		return s.createIssue(ctx, args)
	case "github_list_prs":
		return s.listPullRequests(ctx, args)
	case "github_search_repos":
		return s.searchRepositories(ctx, args)
	case "github_get_file":
		return s.getFile(ctx, args)
	default:
		return nil, fmt.Errorf("unknown tool: %s", toolName)
	}
}

// makeGitHubRequest makes an authenticated request to GitHub API
func (s *GitHubServer) makeGitHubRequest(ctx context.Context, method, url string, body interface{}) (map[string]interface{}, error) {
	var reqBody []byte
	var err error

	if body != nil {
		reqBody, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request: %w", err)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(string(reqBody)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if s.token != "" {
		req.Header.Set("Authorization", "Bearer "+s.token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errResp)
		return nil, fmt.Errorf("GitHub API error (%d): %v", resp.StatusCode, errResp["message"])
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

// getRepository gets repository information
func (s *GitHubServer) getRepository(ctx context.Context, args map[string]interface{}) (map[string]interface{}, error) {
	owner := getString(args, "owner")
	repo := getString(args, "repo")

	if owner == "" || repo == "" {
		return nil, fmt.Errorf("owner and repo are required")
	}

	url := fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo)
	return s.makeGitHubRequest(ctx, "GET", url, nil)
}

// listIssues lists repository issues
func (s *GitHubServer) listIssues(ctx context.Context, args map[string]interface{}) (map[string]interface{}, error) {
	owner := getString(args, "owner")
	repo := getString(args, "repo")
	state := getString(args, "state")
	if state == "" {
		state = "open"
	}
	limit := getInt(args, "limit", 10)

	if owner == "" || repo == "" {
		return nil, fmt.Errorf("owner and repo are required")
	}

	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues?state=%s&per_page=%d", owner, repo, state, limit)
	result, err := s.makeGitHubRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	// The result is an array, wrap it
	return map[string]interface{}{
		"issues": result,
		"count":  len(result),
	}, nil
}

// createIssue creates a new issue
func (s *GitHubServer) createIssue(ctx context.Context, args map[string]interface{}) (map[string]interface{}, error) {
	owner := getString(args, "owner")
	repo := getString(args, "repo")
	title := getString(args, "title")
	body := getString(args, "body")

	if owner == "" || repo == "" || title == "" {
		return nil, fmt.Errorf("owner, repo, and title are required")
	}

	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues", owner, repo)
	payload := map[string]interface{}{
		"title": title,
	}
	if body != "" {
		payload["body"] = body
	}
	if labels, ok := args["labels"].([]interface{}); ok && len(labels) > 0 {
		payload["labels"] = labels
	}

	return s.makeGitHubRequest(ctx, "POST", url, payload)
}

// listPullRequests lists pull requests
func (s *GitHubServer) listPullRequests(ctx context.Context, args map[string]interface{}) (map[string]interface{}, error) {
	owner := getString(args, "owner")
	repo := getString(args, "repo")
	state := getString(args, "state")
	if state == "" {
		state = "open"
	}
	limit := getInt(args, "limit", 10)

	if owner == "" || repo == "" {
		return nil, fmt.Errorf("owner and repo are required")
	}

	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/pulls?state=%s&per_page=%d", owner, repo, state, limit)
	result, err := s.makeGitHubRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"pull_requests": result,
		"count":         len(result),
	}, nil
}

// searchRepositories searches for repositories
func (s *GitHubServer) searchRepositories(ctx context.Context, args map[string]interface{}) (map[string]interface{}, error) {
	query := getString(args, "query")
	sort := getString(args, "sort")
	if sort == "" {
		sort = "stars"
	}
	limit := getInt(args, "limit", 10)

	if query == "" {
		return nil, fmt.Errorf("query is required")
	}

	url := fmt.Sprintf("https://api.github.com/search/repositories?q=%s&sort=%s&per_page=%d", query, sort, limit)
	return s.makeGitHubRequest(ctx, "GET", url, nil)
}

// getFile gets file contents from a repository
func (s *GitHubServer) getFile(ctx context.Context, args map[string]interface{}) (map[string]interface{}, error) {
	owner := getString(args, "owner")
	repo := getString(args, "repo")
	path := getString(args, "path")
	ref := getString(args, "ref")

	if owner == "" || repo == "" || path == "" {
		return nil, fmt.Errorf("owner, repo, and path are required")
	}

	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s", owner, repo, path)
	if ref != "" {
		url += "?ref=" + ref
	}

	return s.makeGitHubRequest(ctx, "GET", url, nil)
}

// Helper functions
func getString(args map[string]interface{}, key string) string {
	if val, ok := args[key].(string); ok {
		return val
	}
	return ""
}

func getInt(args map[string]interface{}, key string, defaultVal int) int {
	if val, ok := args[key].(float64); ok {
		return int(val)
	}
	return defaultVal
}

// JSON-RPC types (same as database server)
type JSONRPCRequest struct {
	JSONRPC string                 `json:"jsonrpc"`
	ID      interface{}            `json:"id"`
	Method  string                 `json:"method"`
	Params  map[string]interface{} `json:"params,omitempty"`
}

type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (s *GitHubServer) sendError(w http.ResponseWriter, id interface{}, code int, message string) {
	response := JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &RPCError{
			Code:    code,
			Message: message,
		},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	// Get GitHub token from environment
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		log.Println("⚠️  Warning: GITHUB_TOKEN not set. API rate limits will be very restrictive.")
		log.Println("   Get a token at: https://github.com/settings/tokens")
	}

	server := NewGitHubServer(token)

	http.HandleFunc("/mcp", server.HandleMCP)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("🚀 GitHub MCP Server starting on port %s", port)
	log.Printf("🔑 GitHub Token: %s", maskToken(token))
	log.Printf("🔧 Available tools: github_get_repo, github_list_issues, github_create_issue, github_list_prs, github_search_repos, github_get_file")
	log.Printf("\nExample request:")
	log.Printf(`curl -X POST http://localhost:%s/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'`, port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func maskToken(token string) string {
	if token == "" {
		return "(not set)"
	}
	if len(token) <= 8 {
		return "****"
	}
	return token[:4] + "****" + token[len(token)-4:]
}

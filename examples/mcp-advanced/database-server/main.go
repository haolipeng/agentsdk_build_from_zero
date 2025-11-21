package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

// JSONRPCRequest represents a JSON-RPC 2.0 request
type JSONRPCRequest struct {
	JSONRPC string                 `json:"jsonrpc"`
	ID      interface{}            `json:"id"`
	Method  string                 `json:"method"`
	Params  map[string]interface{} `json:"params,omitempty"`
}

// JSONRPCResponse represents a JSON-RPC 2.0 response
type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
}

// RPCError represents a JSON-RPC error
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// DatabaseServer is a MCP server that provides database operations
type DatabaseServer struct {
	db     *sql.DB
	dbPath string
}

// NewDatabaseServer creates a new database server
func NewDatabaseServer(dbPath string) (*DatabaseServer, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Create demo table if not exists
	if err := createDemoTable(db); err != nil {
		return nil, fmt.Errorf("failed to create demo table: %w", err)
	}

	return &DatabaseServer{
		db:     db,
		dbPath: dbPath,
	}, nil
}

// createDemoTable creates a demo table with sample data
func createDemoTable(db *sql.DB) error {
	// Create users table
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT UNIQUE NOT NULL,
			age INTEGER,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	// Insert sample data if table is empty
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count == 0 {
		_, err = db.Exec(`
			INSERT INTO users (name, email, age) VALUES
			('Alice', 'alice@example.com', 28),
			('Bob', 'bob@example.com', 32),
			('Charlie', 'charlie@example.com', 25),
			('Diana', 'diana@example.com', 30)
		`)
	}

	// Create products table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS products (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			price REAL NOT NULL,
			stock INTEGER DEFAULT 0,
			category TEXT
		)
	`)
	if err != nil {
		return err
	}

	// Insert sample products
	db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
	if count == 0 {
		_, err = db.Exec(`
			INSERT INTO products (name, price, stock, category) VALUES
			('Laptop', 999.99, 50, 'Electronics'),
			('Mouse', 29.99, 200, 'Electronics'),
			('Keyboard', 79.99, 150, 'Electronics'),
			('Desk Chair', 299.99, 30, 'Furniture'),
			('Standing Desk', 599.99, 20, 'Furniture')
		`)
	}

	return err
}

// Close closes the database connection
func (s *DatabaseServer) Close() error {
	return s.db.Close()
}

// HandleMCP handles MCP requests
func (s *DatabaseServer) HandleMCP(w http.ResponseWriter, r *http.Request) {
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
		result, err := s.callTool(req.Params)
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

// getToolsList returns the list of available tools
func (s *DatabaseServer) getToolsList() map[string]interface{} {
	return map[string]interface{}{
		"tools": []map[string]interface{}{
			{
				"name":        "db_query",
				"description": "Execute a SELECT query on the database and return results",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"query": map[string]interface{}{
							"type":        "string",
							"description": "SQL SELECT query to execute",
						},
					},
					"required": []string{"query"},
				},
			},
			{
				"name":        "db_execute",
				"description": "Execute an INSERT, UPDATE, or DELETE query",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"query": map[string]interface{}{
							"type":        "string",
							"description": "SQL query to execute (INSERT, UPDATE, DELETE)",
						},
					},
					"required": []string{"query"},
				},
			},
			{
				"name":        "db_list_tables",
				"description": "List all tables in the database",
				"inputSchema": map[string]interface{}{
					"type":       "object",
					"properties": map[string]interface{}{},
				},
			},
			{
				"name":        "db_describe_table",
				"description": "Get the schema of a specific table",
				"inputSchema": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"table": map[string]interface{}{
							"type":        "string",
							"description": "Name of the table to describe",
						},
					},
					"required": []string{"table"},
				},
			},
		},
	}
}

// callTool executes a tool call
func (s *DatabaseServer) callTool(params map[string]interface{}) (map[string]interface{}, error) {
	toolName, ok := params["name"].(string)
	if !ok {
		return nil, fmt.Errorf("tool name is required")
	}

	args, _ := params["arguments"].(map[string]interface{})

	switch toolName {
	case "db_query":
		return s.executeQuery(args)
	case "db_execute":
		return s.executeCommand(args)
	case "db_list_tables":
		return s.listTables()
	case "db_describe_table":
		return s.describeTable(args)
	default:
		return nil, fmt.Errorf("unknown tool: %s", toolName)
	}
}

// executeQuery executes a SELECT query
func (s *DatabaseServer) executeQuery(args map[string]interface{}) (map[string]interface{}, error) {
	query, ok := args["query"].(string)
	if !ok {
		return nil, fmt.Errorf("query parameter is required")
	}

	// Security: Ensure it's a SELECT query
	if !strings.HasPrefix(strings.TrimSpace(strings.ToUpper(query)), "SELECT") {
		return nil, fmt.Errorf("only SELECT queries are allowed in db_query")
	}

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	// Get column names
	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	// Prepare result
	var results []map[string]interface{}
	for rows.Next() {
		// Create a slice of interface{}'s to hold the values
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		// Create a map for this row
		row := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			// Convert []byte to string
			if b, ok := val.([]byte); ok {
				val = string(b)
			}
			row[col] = val
		}
		results = append(results, row)
	}

	return map[string]interface{}{
		"rows":  results,
		"count": len(results),
	}, nil
}

// executeCommand executes INSERT, UPDATE, or DELETE
func (s *DatabaseServer) executeCommand(args map[string]interface{}) (map[string]interface{}, error) {
	query, ok := args["query"].(string)
	if !ok {
		return nil, fmt.Errorf("query parameter is required")
	}

	// Security: Ensure it's not a SELECT query
	queryUpper := strings.TrimSpace(strings.ToUpper(query))
	if strings.HasPrefix(queryUpper, "SELECT") {
		return nil, fmt.Errorf("SELECT queries should use db_query tool")
	}

	// Only allow INSERT, UPDATE, DELETE
	allowed := false
	for _, prefix := range []string{"INSERT", "UPDATE", "DELETE"} {
		if strings.HasPrefix(queryUpper, prefix) {
			allowed = true
			break
		}
	}
	if !allowed {
		return nil, fmt.Errorf("only INSERT, UPDATE, DELETE queries are allowed")
	}

	result, err := s.db.Exec(query)
	if err != nil {
		return nil, fmt.Errorf("execution failed: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	lastInsertID, _ := result.LastInsertId()

	return map[string]interface{}{
		"rows_affected":  rowsAffected,
		"last_insert_id": lastInsertID,
		"success":        true,
	}, nil
}

// listTables lists all tables in the database
func (s *DatabaseServer) listTables() (map[string]interface{}, error) {
	rows, err := s.db.Query("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("failed to list tables: %w", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tables = append(tables, name)
	}

	return map[string]interface{}{
		"tables": tables,
		"count":  len(tables),
	}, nil
}

// describeTable describes a table schema
func (s *DatabaseServer) describeTable(args map[string]interface{}) (map[string]interface{}, error) {
	tableName, ok := args["table"].(string)
	if !ok {
		return nil, fmt.Errorf("table parameter is required")
	}

	rows, err := s.db.Query(fmt.Sprintf("PRAGMA table_info(%s)", tableName))
	if err != nil {
		return nil, fmt.Errorf("failed to describe table: %w", err)
	}
	defer rows.Close()

	var columns []map[string]interface{}
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var dfltValue interface{}

		if err := rows.Scan(&cid, &name, &colType, &notNull, &dfltValue, &pk); err != nil {
			return nil, err
		}

		columns = append(columns, map[string]interface{}{
			"name":          name,
			"type":          colType,
			"not_null":      notNull == 1,
			"primary_key":   pk == 1,
			"default_value": dfltValue,
		})
	}

	if len(columns) == 0 {
		return nil, fmt.Errorf("table not found: %s", tableName)
	}

	return map[string]interface{}{
		"table":   tableName,
		"columns": columns,
	}, nil
}

// sendError sends an error response
func (s *DatabaseServer) sendError(w http.ResponseWriter, id interface{}, code int, message string) {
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
	// Get database path from environment or use default
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./demo.db"
	}

	// Create server
	server, err := NewDatabaseServer(dbPath)
	if err != nil {
		log.Fatalf("Failed to create database server: %v", err)
	}
	defer server.Close()

	// Setup HTTP server
	http.HandleFunc("/mcp", server.HandleMCP)

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Database MCP Server starting on port %s", port)
	log.Printf("📁 Database: %s", dbPath)
	log.Printf("🔧 Available tools: db_query, db_execute, db_list_tables, db_describe_table")
	log.Printf("\nExample request:")
	log.Printf(`curl -X POST http://localhost:%s/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'`, port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

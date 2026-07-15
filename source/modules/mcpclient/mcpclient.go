package mcpclient

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sync"
)

// MCPClient communicates with an MCP server via stdio JSON-RPC 2.0.
type MCPClient struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Scanner
	mu     sync.Mutex
	nextID int
}

// Request is a JSON-RPC 2.0 request.
type Request struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int         `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// Response is a JSON-RPC 2.0 response.
type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *ResponseError  `json:"error,omitempty"`
}

// ResponseError is a JSON-RPC 2.0 error.
type ResponseError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ToolCallParams are the params for tools/call.
type ToolCallParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments,omitempty"`
}

// ToolResult is the result of a tool call.
type ToolResult struct {
	Content []ToolContent `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

// ToolContent is a content block in a tool result.
type ToolContent struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// NewMCPClient creates a new client that will spawn the given executable.
func NewMCPClient(execPath string) *MCPClient {
	return &MCPClient{
		cmd: exec.Command(execPath),
	}
}

// Start launches the MCP server process and connects stdio.
func (c *MCPClient) Start(ctx context.Context) error {
	c.stdin, _ = c.cmd.StdinPipe()

	stdoutPipe, err := c.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe: %w", err)
	}
	c.stdout = bufio.NewScanner(stdoutPipe)
	// Increase scan buffer for large JSON-RPC responses (up to 10MB)
	c.stdout.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

	if err := c.cmd.Start(); err != nil {
		return fmt.Errorf("start MCP: %w", err)
	}

	// Send initialize request
	_, err = c.sendRequest(ctx, "initialize", map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]interface{}{},
		"clientInfo": map[string]interface{}{
			"name":    "yanxipro",
			"version": "0.1.0",
		},
	})
	return err
}

// Stop terminates the MCP server process.
func (c *MCPClient) Stop() error {
	if c.cmd != nil && c.cmd.Process != nil {
		return c.cmd.Process.Kill()
	}
	return nil
}

// ListTools returns the list of available MCP tools.
func (c *MCPClient) ListTools(ctx context.Context) ([]map[string]interface{}, error) {
	result, err := c.sendRequest(ctx, "tools/list", nil)
	if err != nil {
		return nil, err
	}
	var listResult struct {
		Tools []map[string]interface{} `json:"tools"`
	}
	if err := json.Unmarshal(result, &listResult); err != nil {
		return nil, fmt.Errorf("parse tools/list: %w", err)
	}
	return listResult.Tools, nil
}

// CallTool invokes an MCP tool by name and returns its result.
func (c *MCPClient) CallTool(ctx context.Context, name string, arguments map[string]interface{}) (json.RawMessage, error) {
	return c.sendRequest(ctx, "tools/call", ToolCallParams{
		Name:      name,
		Arguments: arguments,
	})
}

// ListToolsRaw returns tools list as interface{} (convenience method).
func (c *MCPClient) ListToolsRaw() ([]interface{}, error) {
	tools, err := c.ListTools(context.Background())
	if err != nil {
		return nil, err
	}
	result := make([]interface{}, len(tools))
	for i, t := range tools {
		result[i] = t
	}
	return result, nil
}

// CallToolRaw calls a tool returning raw interface{} (convenience method).
func (c *MCPClient) CallToolRaw(name string, args map[string]interface{}) (interface{}, error) {
	raw, err := c.CallTool(context.Background(), name, args)
	if err != nil {
		return nil, err
	}
	var result interface{}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// sendRequest sends a JSON-RPC request and waits for the response.
func (c *MCPClient) sendRequest(ctx context.Context, method string, params interface{}) (json.RawMessage, error) {
	c.mu.Lock()
	c.nextID++
	id := c.nextID
	c.mu.Unlock()

	req := Request{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}

	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	if _, err := c.stdin.Write(data); err != nil {
		return nil, fmt.Errorf("write request: %w", err)
	}
	if _, err := c.stdin.Write([]byte("\n")); err != nil {
		return nil, fmt.Errorf("write newline: %w", err)
	}

	// Read response lines until we find matching ID
	for c.stdout.Scan() {
		line := c.stdout.Text()
		var resp Response
		if err := json.Unmarshal([]byte(line), &resp); err != nil {
			continue
		}
		if resp.ID != id {
			continue
		}
		if resp.Error != nil {
			return nil, fmt.Errorf("MCP error: %s", resp.Error.Message)
		}
		return resp.Result, nil
	}
	if err := c.stdout.Err(); err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	return nil, fmt.Errorf("MCP server closed connection")
}

// Connect starts the MCP client with default settings (convenience for app.go).
func (c *MCPClient) Connect() error {
	return c.Start(context.Background())
}

// Handler is the exported module entry point (yanxi-single convention).
var Handler = handler

func handler(d map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"result": "mcpclient module loaded"}
}

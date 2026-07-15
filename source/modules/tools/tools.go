// Package tools implements agent-callable tools.
package tools

import (
	"context"
	"fmt"
	"strings"

	"yanxipro/source/modules/config"
	"yanxipro/source/modules/permission"
)

// Tool defines an agent-callable tool.
type Tool struct {
	Name        string                                          `json:"name"`
	Description string                                          `json:"description"`
	Parameters  map[string]interface{}                          `json:"parameters"`
	Run         func(ctx context.Context, args map[string]interface{}) (interface{}, error) `json:"-"`
}

// ToolSet manages available tools.
type ToolSet struct {
	tools []Tool
}

// New creates a ToolSet with all default tools.
func New(permSvc permission.Service, cfg *config.Config) *ToolSet {
	ts := &ToolSet{}
	ts.Register(NewBashTool(permSvc))
	ts.Register(NewReadTool(permSvc))
	ts.Register(NewWriteTool(permSvc, cfg))
	ts.Register(NewEditTool(permSvc, cfg))
	ts.Register(NewGrepTool())
	ts.Register(NewGlobTool())
	ts.Register(NewLsTool())
	ts.Register(NewFetchTool())
	ts.Register(NewViewTool())
	return ts
}

// Register adds a tool.
func (ts *ToolSet) Register(t Tool) {
	ts.tools = append(ts.tools, t)
}

// List returns registered tools.
func (ts *ToolSet) List() []Tool {
	return ts.tools
}

// Get finds a tool by name.
func (ts *ToolSet) Get(name string) (Tool, bool) {
	for _, t := range ts.tools {
		if t.Name == name {
			return t, true
		}
	}
	return Tool{}, false
}

// toolArgs extracts a string argument from args with a default.
func toolArgs(args map[string]interface{}, key string, def string) string {
	if v, ok := args[key]; ok {
		return fmt.Sprintf("%v", v)
	}
	return def
}

// buildToolSchema creates a JSON schema map for a tool parameter.
func buildToolSchema(properties map[string]interface{}, required []string) map[string]interface{} {
	return map[string]interface{}{
		"type":       "object",
		"properties": properties,
		"required":   required,
	}
}

// filePathSchema returns a common "file_path" parameter schema.
func filePathSchema() map[string]interface{} {
	return map[string]interface{}{
		"type":        "string",
		"description": "Absolute or relative path to the file",
	}
}

// contentSchema returns a common "content" parameter schema.
func contentSchema() map[string]interface{} {
	return map[string]interface{}{
		"type":        "string",
		"description": "Content to write",
	}
}

// resolvedPath resolves a path relative to the working directory.
func resolvedPath(path string) string {
	if strings.HasPrefix(path, "/") || strings.Contains(path, ":\\") {
		return path
	}
	wd := config.WorkingDirectory()
	if wd != "" {
		return wd + "/" + path
	}
	return path
}

// Handler is the exported module entry point (yanxi-single convention).
var Handler = handler

func handler(d map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"result": "tools module loaded"}
}

package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"yanxipro/source/modules/config"
	"yanxipro/source/modules/permission"
)

const writeToolName = "Write"

// NewWriteTool creates a tool for writing files.
func NewWriteTool(perm permission.Service, cfg *config.Config) Tool {
	return Tool{
		Name:        writeToolName,
		Description: "Write content to a file. Creates parent directories if they don't exist.",
		Parameters: buildToolSchema(map[string]interface{}{
			"file_path": filePathSchema(),
			"content":   contentSchema(),
		}, []string{"file_path", "content"}),
		Run: func(ctx context.Context, args map[string]interface{}) (interface{}, error) {
			path := resolvedPath(toolArgs(args, "file_path", ""))
			content := toolArgs(args, "content", "")

			if path == "" {
				return map[string]string{"error": "file_path required"}, nil
			}

			allowed := perm.Request(permission.CreatePermissionRequest{
				ToolName:    writeToolName,
				Description: fmt.Sprintf("Write: %s (%d chars)", filepath.Base(path), len(content)),
				Path:        path,
				Action:      "write",
			})
			if !allowed {
				return map[string]string{"error": "permission denied"}, nil
			}

			// Check if path exists to read old content
			oldContent := ""
			if data, err := os.ReadFile(path); err == nil {
				oldContent = string(data)
			}

			// Create parent directories
			dir := filepath.Dir(path)
			if err := os.MkdirAll(dir, 0755); err != nil {
				return map[string]string{"error": fmt.Sprintf("create dir: %v", err)}, nil
			}

			// Write file
			if err := os.WriteFile(path, []byte(content), 0644); err != nil {
				return map[string]string{"error": err.Error()}, nil
			}

			return map[string]interface{}{
				"status":      "written",
				"file_path":   path,
				"old_content": oldContent,
			}, nil
		},
	}
}

const editToolName = "Edit"

// NewEditTool creates a tool for search-and-replace file editing.
func NewEditTool(perm permission.Service, cfg *config.Config) Tool {
	return Tool{
		Name:        editToolName,
		Description: "Perform search-and-replace edits on a file. Matches exact text and replaces it.",
		Parameters: buildToolSchema(map[string]interface{}{
			"file_path": filePathSchema(),
			"old": map[string]interface{}{
				"type":        "string",
				"description": "Text to search for (must match exactly once)",
			},
			"new": map[string]interface{}{
				"type":        "string",
				"description": "Replacement text",
			},
		}, []string{"file_path", "old", "new"}),
		Run: func(ctx context.Context, args map[string]interface{}) (interface{}, error) {
			path := resolvedPath(toolArgs(args, "file_path", ""))
			oldText := toolArgs(args, "old", "")
			newText := toolArgs(args, "new", "")

			if path == "" || oldText == "" {
				return map[string]string{"error": "file_path and old are required"}, nil
			}

			allowed := perm.Request(permission.CreatePermissionRequest{
				ToolName:    editToolName,
				Description: fmt.Sprintf("Edit: %s", filepath.Base(path)),
				Path:        path,
				Action:      "edit",
			})
			if !allowed {
				return map[string]string{"error": "permission denied"}, nil
			}

			data, err := os.ReadFile(path)
			if err != nil {
				return map[string]string{"error": err.Error()}, nil
			}

			content := string(data)
			count := 0

			// Check for exact match
			if strings.Count(content, oldText) != 1 {
				return map[string]interface{}{
					"error": fmt.Sprintf("old text matches %d times (expected exactly 1). Use Write tool instead.", count),
				}, nil
			}

			newContent := strings.Replace(content, oldText, newText, 1)

			if err := os.WriteFile(path, []byte(newContent), 0644); err != nil {
				return map[string]string{"error": err.Error()}, nil
			}

			return map[string]interface{}{
				"status":    "edited",
				"file_path": path,
			}, nil
		},
	}
}

// strings.Count is already used in the edit tool directly, but we need the import
var _ = filepath.Base

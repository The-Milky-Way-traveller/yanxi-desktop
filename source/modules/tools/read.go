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

const readToolName = "Read"

// NewReadTool creates a tool for reading files.
func NewReadTool(perm permission.Service) Tool {
	return Tool{
		Name:        readToolName,
		Description: "Read the contents of a file. Supports limiting output to a specific line range.",
		Parameters: buildToolSchema(map[string]interface{}{
			"file_path": filePathSchema(),
			"offset": map[string]interface{}{
				"type":        "integer",
				"description": "Line number to start from (0-indexed)",
			},
			"limit": map[string]interface{}{
				"type":        "integer",
				"description": "Maximum number of lines to return",
			},
		}, []string{"file_path"}),
		Run: func(ctx context.Context, args map[string]interface{}) (interface{}, error) {
			path := resolvedPath(toolArgs(args, "file_path", ""))
			if path == "" {
				return map[string]string{"error": "file_path required"}, nil
			}

			// Check permission
			allowed := perm.Request(permission.CreatePermissionRequest{
				ToolName:    readToolName,
				Description: fmt.Sprintf("Read: %s", path),
				Path:        path,
				Action:      "read",
			})
			if !allowed {
				return map[string]string{"error": "permission denied"}, nil
			}

			data, err := os.ReadFile(path)
			if err != nil {
				return map[string]string{"error": err.Error()}, nil
			}

			lines := strings.Split(string(data), "\n")
			totalLines := len(lines)

			offset := 0
			if v, ok := args["offset"].(float64); ok {
				offset = int(v)
			}
			limit := totalLines
			if v, ok := args["limit"].(float64); ok {
				limit = int(v)
			}
			if offset > totalLines {
				offset = totalLines
			}
			if offset+limit > totalLines {
				limit = totalLines - offset
			}

			selected := lines[offset : offset+limit]
			content := strings.Join(selected, "\n")

			return map[string]interface{}{
				"content":      content,
				"total_lines":  totalLines,
				"offset":       offset,
				"returned":     len(selected),
				"file_path":    path,
			}, nil
		},
	}
}

// fileSafetyCheck verifies the path is within the working directory.
func fileSafetyCheck(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	wd := config.WorkingDirectory()
	if wd == "" {
		return nil
	}
	absWd, err := filepath.Abs(wd)
	if err != nil {
		return nil
	}
	if !strings.HasPrefix(abs, absWd) {
		return fmt.Errorf("path %s is outside working directory %s", path, wd)
	}
	return nil
}

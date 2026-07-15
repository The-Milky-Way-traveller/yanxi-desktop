package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const grepToolName = "Grep"

// NewGrepTool creates a tool for text search.
func NewGrepTool() Tool {
	return Tool{
		Name:        grepToolName,
		Description: "Search files for a pattern. Uses ripgrep if available, otherwise falls back to a simple file search.",
		Parameters: buildToolSchema(map[string]interface{}{
			"pattern": map[string]interface{}{
				"type":        "string",
				"description": "Regular expression or text to search for",
			},
			"path": map[string]interface{}{
				"type":        "string",
				"description": "Directory to search (default: working directory)",
			},
			"include": map[string]interface{}{
				"type":        "string",
				"description": "File glob pattern to include (e.g. *.go)",
			},
		}, []string{"pattern"}),
		Run: func(ctx context.Context, args map[string]interface{}) (interface{}, error) {
			pattern := toolArgs(args, "pattern", "")
			if pattern == "" {
				return map[string]string{"error": "pattern required"}, nil
			}

			searchPath := resolvedPath(toolArgs(args, "path", ""))
			if searchPath == "" {
				searchPath = "."
			}

			include := toolArgs(args, "include", "")

			// Try ripgrep first
			result, err := searchWithRipgrep(ctx, searchPath, pattern, include)
			if err == nil {
				return result, nil
			}

			// Fall back to basic search
			return searchFiles(searchPath, pattern, include)
		},
	}
}

func searchWithRipgrep(ctx context.Context, searchPath, pattern, include string) (interface{}, error) {
	rgPath := "rg"
	if runtime.GOOS == "windows" {
		rgPath = "rg.exe"
	}
	if _, err := exec.LookPath(rgPath); err != nil {
		return nil, fmt.Errorf("ripgrep not found: %w", err)
	}

	args := []string{"--json", "-n", pattern, searchPath}
	if include != "" {
		args = append(args, "-g", include)
	}

	cmd := exec.CommandContext(ctx, rgPath, args...)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && len(exitErr.Stderr) > 0 {
			return nil, fmt.Errorf("rg error: %s", string(exitErr.Stderr))
		}
		// rg returns exit code 1 when no matches
		if len(output) == 0 {
			return map[string]interface{}{
				"pattern": pattern,
				"results": []string{},
				"total":   0,
			}, nil
		}
	}

	lines := strings.Split(string(output), "\n")
	var results []map[string]interface{}
	for _, line := range lines {
		if line == "" {
			continue
		}
		var entry map[string]interface{}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}
		if data, ok := entry["data"].(map[string]interface{}); ok {
			if text, ok := data["text"].(map[string]interface{}); ok {
				results = append(results, map[string]interface{}{
					"path":     data["path"],
					"lines":    text["line_number"],
					"content":  text["text"],
				})
			}
		}
	}
	if len(results) > 200 {
		results = results[:200]
	}

	return map[string]interface{}{
		"pattern": pattern,
		"results": results,
		"total":   len(results),
	}, nil
}

func searchFiles(searchPath, pattern, include string) (interface{}, error) {
	var results []map[string]interface{}

	err := filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if include != "" {
			match, _ := filepath.Match(include, info.Name())
			if !match {
				return nil
			}
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			if strings.Contains(line, pattern) {
				results = append(results, map[string]interface{}{
					"path":    path,
					"lines":   i + 1,
					"content": line,
				})
				if len(results) >= 100 {
					return fmt.Errorf("hit limit")
				}
			}
		}
		return nil
	})
	_ = err // limit hit is fine

	return map[string]interface{}{
		"pattern": pattern,
		"results": results,
		"total":   len(results),
	}, nil
}

package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

const globToolName = "Glob"

// NewGlobTool creates a tool for file pattern matching.
func NewGlobTool() Tool {
	return Tool{
		Name:        globToolName,
		Description: "List files matching a glob pattern (e.g., **/*.go, src/**/*.ts).",
		Parameters: buildToolSchema(map[string]interface{}{
			"pattern": map[string]interface{}{
				"type":        "string",
				"description": "Glob pattern (supports ** for recursive)",
			},
			"path": map[string]interface{}{
				"type":        "string",
				"description": "Directory to search in (default: working directory)",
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

			var results []string
			fullPattern := filepath.Join(searchPath, pattern)

			err := filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return nil
				}
				if info.IsDir() {
					// Skip hidden dirs
					if strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
						return filepath.SkipDir
					}
					return nil
				}
				match, err := filepath.Match(fullPattern, path)
				if err != nil {
					return nil
				}
				// Also try matching just the base name
				if !match {
					match, _ = filepath.Match(pattern, info.Name())
				}
				if !match {
					match, _ = filepath.Match(pattern, path)
				}
				if match {
					rel, _ := filepath.Rel(searchPath, path)
					results = append(results, rel)
				}
				return nil
			})
			_ = err

			if len(results) > 500 {
				results = results[:500]
			}

			return map[string]interface{}{
				"pattern": pattern,
				"files":   results,
				"total":   len(results),
			}, nil
		},
	}
}

const lsToolName = "LS"

// NewLsTool creates a tool for directory listing.
func NewLsTool() Tool {
	return Tool{
		Name:        lsToolName,
		Description: "List files and directories, showing file sizes and types in a tree-like structure.",
		Parameters: buildToolSchema(map[string]interface{}{
			"path": map[string]interface{}{
				"type":        "string",
				"description": "Directory to list (default: working directory)",
			},
			"depth": map[string]interface{}{
				"type":        "integer",
				"description": "Maximum recursion depth (default 2)",
			},
		}, []string{}),
		Run: func(ctx context.Context, args map[string]interface{}) (interface{}, error) {
			path := resolvedPath(toolArgs(args, "path", ""))
			if path == "" {
				path = "."
			}

			depth := 2
			if v, ok := args["depth"].(float64); ok {
				depth = int(v)
			}

			var entries []map[string]interface{}
			err := walkDir(path, "", depth, &entries)
			if err != nil {
				return map[string]string{"error": err.Error()}, nil
			}

			return map[string]interface{}{
				"path":    path,
				"entries": entries,
				"total":   len(entries),
			}, nil
		},
	}
}

type dirEntry struct {
	Name  string
	IsDir bool
	Size  int64
}

func walkDir(root, prefix string, maxDepth int, entries *[]map[string]interface{}) error {
	if maxDepth < 0 {
		return nil
	}
	dir, err := os.Open(root)
	if err != nil {
		return err
	}
	defer dir.Close()

	infos, err := dir.Readdir(-1)
	if err != nil {
		return err
	}

	for _, info := range infos {
		if strings.HasPrefix(info.Name(), ".") {
			continue
		}
		entry := map[string]interface{}{
			"name":  info.Name(),
			"size":  info.Size(),
			"is_dir": info.IsDir(),
		}
		*entries = append(*entries, entry)

		if info.IsDir() && maxDepth > 0 {
			subPath := filepath.Join(root, info.Name())
			if err := walkDir(subPath, prefix+"  ", maxDepth-1, entries); err != nil {
				// Continue even if a subdirectory fails
				continue
			}
		}
	}
	return nil
}

// viewToolName is handled by the Read tool
func NewViewTool() Tool {
	return NewReadTool(nil) // View reuses Read but may be called without permission in some agents
}

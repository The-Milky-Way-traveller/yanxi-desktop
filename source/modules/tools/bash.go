package tools

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"time"

	"yanxipro/source/modules/permission"
)

const bashToolName = "Bash"

// NewBashTool creates a tool for executing shell commands.
func NewBashTool(perm permission.Service) Tool {
	return Tool{
		Name:        bashToolName,
		Description: "Execute a shell command and get the output. Use quotes for multi-word arguments.",
		Parameters: buildToolSchema(map[string]interface{}{
			"command": map[string]interface{}{
				"type":        "string",
				"description": "The shell command to execute",
			},
			"timeout": map[string]interface{}{
				"type":        "integer",
				"description": "Timeout in milliseconds (default 30000)",
			},
		}, []string{"command"}),
		Run: func(ctx context.Context, args map[string]interface{}) (interface{}, error) {
			command := toolArgs(args, "command", "")
			if command == "" {
				return map[string]string{"error": "command required"}, nil
			}

			// Check permission
			allowed := perm.Request(permission.CreatePermissionRequest{
				ToolName:    bashToolName,
				Description: fmt.Sprintf("Run: %s", command[:min(len(command), 100)]),
				Action:      command,
			})
			if !allowed {
				return map[string]string{"error": "permission denied"}, nil
			}

			timeoutMs := 30000
			if v, ok := args["timeout"].(float64); ok {
				timeoutMs = int(v)
			}
			timeout := time.Duration(timeoutMs) * time.Millisecond
			if timeout > 5*time.Minute {
				timeout = 5 * time.Minute
			}

			ctx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			// Choose shell
			var cmd *exec.Cmd
			if runtime.GOOS == "windows" {
				cmd = exec.CommandContext(ctx, "powershell", "-Command", command)
			} else {
				shell := "bash"
				if s := toolArgs(args, "shell", ""); s != "" {
					shell = s
				}
				cmd = exec.CommandContext(ctx, shell, "-c", command)
			}

			output, err := cmd.CombinedOutput()
			exitCode := 0
			if err != nil {
				if exitErr, ok := err.(*exec.ExitError); ok {
					exitCode = exitErr.ExitCode()
				}
			}

			result := string(output)
			if len(result) > 50000 {
				result = result[:50000] + "\n... (truncated)"
			}

			return map[string]interface{}{
				"stdout":     result,
				"exit_code":  exitCode,
			}, nil
		},
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// unused line removed
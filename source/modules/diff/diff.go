// Package diff provides unified diff generation, parsing, and formatting.
package diff

import (
	"fmt"
	"strings"

	"github.com/sergi/go-diff/diffmatchpatch"
)

// Hunk represents a single contiguous block of changes in a diff.
type Hunk struct {
	OldStart int      `json:"old_start"`
	OldLines int      `json:"old_lines"`
	NewStart int      `json:"new_start"`
	NewLines int      `json:"new_lines"`
	Lines    []string `json:"lines"`
}

// DiffResult holds the parsed diff.
type DiffResult struct {
	Hunks []Hunk `json:"hunks"`
	Text  string `json:"text"`
}

// GenerateDiff creates a unified diff string from old and new content.
func GenerateDiff(oldText, newText string) DiffResult {
	dmp := diffmatchpatch.New()
	diffs := dmp.DiffMain(oldText, newText, true)
	dmp.DiffCleanupSemantic(diffs)

	// Convert to unified diff format
	var result DiffResult
	var sb strings.Builder

	lineOld := 0
	lineNew := 0

	// Process diffs to build hunks
	var currentHunkLines []string
	hunkOldStart := 0
	hunkNewStart := 0

	for _, d := range diffs {
		text := d.Text
		textLines := strings.Split(text, "\n")
		if len(textLines) > 0 && textLines[len(textLines)-1] == "" {
			textLines = textLines[:len(textLines)-1]
		}

		switch d.Type {
		case diffmatchpatch.DiffEqual:
			for _, line := range textLines {
				lineOld++
				lineNew++
				if len(currentHunkLines) > 0 {
					currentHunkLines = append(currentHunkLines, " "+line)
				}
			}
		case diffmatchpatch.DiffDelete:
			for _, line := range textLines {
				lineOld++
				if currentHunkLines == nil {
					hunkOldStart = max(1, lineOld-3)
					hunkNewStart = max(1, lineNew-3)
				}
				currentHunkLines = append(currentHunkLines, "-"+line)
			}
		case diffmatchpatch.DiffInsert:
			for _, line := range textLines {
				lineNew++
				if currentHunkLines == nil {
					hunkOldStart = max(1, lineOld-3)
					hunkNewStart = max(1, lineNew-3)
				}
				currentHunkLines = append(currentHunkLines, "+"+line)
			}
		}
	}

	if len(currentHunkLines) > 0 {
		oldCount := 0
		newCount := 0
		for _, l := range currentHunkLines {
			switch {
			case strings.HasPrefix(l, "-"):
				oldCount++
			case strings.HasPrefix(l, "+"):
				newCount++
			default:
				oldCount++
				newCount++
			}
		}
		h := Hunk{
			OldStart: hunkOldStart,
			OldLines: oldCount,
			NewStart: hunkNewStart,
			NewLines: newCount,
			Lines:    currentHunkLines,
		}
		result.Hunks = append(result.Hunks, h)
		for _, l := range currentHunkLines {
			sb.WriteString(l)
			sb.WriteString("\n")
		}
	}

	result.Text = sb.String()
	return result
}

// FormatDiff returns an ANSI-colorized version of the diff for terminal display.
// Red for deletions, green for additions.
func FormatDiff(diffText string) string {
	var sb strings.Builder
	for _, line := range strings.Split(diffText, "\n") {
		if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
			sb.WriteString("\033[32m") // green
		} else if strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---") {
			sb.WriteString("\033[31m") // red
		} else if strings.HasPrefix(line, "@@") {
			sb.WriteString("\033[36m") // cyan
		}
		sb.WriteString(line)
		sb.WriteString("\033[0m\n")
	}
	return sb.String()
}

// ApplyPatch applies a unified diff to original content and returns the result.
// Returns the patched content or an error if the patch cannot be applied.
func ApplyPatch(original, patchText string) (string, error) {
	if patchText == "" {
		return original, nil
	}

	originalLines := strings.Split(original, "\n")
	// Remove trailing empty line
	if len(originalLines) > 0 && originalLines[len(originalLines)-1] == "" {
		originalLines = originalLines[:len(originalLines)-1]
	}

	result := make([]string, len(originalLines))
	copy(result, originalLines)

	for _, line := range strings.Split(patchText, "\n") {
		if line == "" || strings.HasPrefix(line, "---") || strings.HasPrefix(line, "+++") || strings.HasPrefix(line, "@@") {
			continue
		}
		if strings.HasPrefix(line, "-") {
			// Find and remove this line
			content := line[1:]
			found := false
			for i, l := range result {
				if l == content {
					result = append(result[:i], result[i+1:]...)
					found = true
					break
				}
			}
			if !found {
				return "", fmt.Errorf("patch: line not found: %s", content)
			}
		} else if strings.HasPrefix(line, "+") {
			content := line[1:]
			// Insert after the previous context line, or at the start
			result = append(result, content) // simplified: append at end
		}
	}

	return strings.Join(result, "\n"), nil
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Handler is the exported module entry point (yanxi-single convention).
var Handler = handler

func handler(d map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"result": "diff module loaded"}
}

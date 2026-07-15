package tools

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"
)

const fetchToolName = "Fetch"

// NewFetchTool creates a tool for fetching URLs.
func NewFetchTool() Tool {
	return Tool{
		Name:        fetchToolName,
		Description: "Fetch a URL and return its content as text. Supports HTTP/HTTPS.",
		Parameters: buildToolSchema(map[string]interface{}{
			"url": map[string]interface{}{
				"type":        "string",
				"description": "URL to fetch (http:// or https://)",
			},
			"max_length": map[string]interface{}{
				"type":        "integer",
				"description": "Maximum response length in characters (default 10000)",
			},
		}, []string{"url"}),
		Run: func(ctx context.Context, args map[string]interface{}) (interface{}, error) {
			url := toolArgs(args, "url", "")
			if url == "" {
				return map[string]string{"error": "url required"}, nil
			}

			maxLength := 10000
			if v, ok := args["max_length"].(float64); ok {
				maxLength = int(v)
			}

			client := &http.Client{Timeout: 30 * time.Second}
			req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
			if err != nil {
				return map[string]string{"error": err.Error()}, nil
			}
			req.Header.Set("User-Agent", "yanxipro/1.0")

			resp, err := client.Do(req)
			if err != nil {
				return map[string]string{"error": err.Error()}, nil
			}
			defer resp.Body.Close()

			contentType := resp.Header.Get("Content-Type")

			body, err := io.ReadAll(io.LimitReader(resp.Body, int64(maxLength+1000)))
			if err != nil {
				return map[string]string{"error": err.Error()}, nil
			}

			content := string(body)
			if len(content) > maxLength {
				content = content[:maxLength] + "\n... (truncated)"
			}

			// Simple HTML-to-text conversion if HTML
			if strings.Contains(contentType, "text/html") {
				content = stripHTML(content)
			}

			return map[string]interface{}{
				"url":          url,
				"status_code":  resp.StatusCode,
				"content_type": contentType,
				"content":      content,
			}, nil
		},
	}
}

// stripHTML performs a simple HTML-to-text conversion.
func stripHTML(html string) string {
	var result strings.Builder
	inTag := false
	inEntity := false
	for _, r := range html {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case inTag:
			continue
		case r == '&':
			inEntity = true
		case r == ';' && inEntity:
			inEntity = false
			result.WriteRune(' ')
		case inEntity:
			continue
		default:
			result.WriteRune(r)
		}
	}

	// Collapse whitespace
	text := result.String()
	lines := strings.Split(text, "\n")
	var clean []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			clean = append(clean, trimmed)
		}
	}
	return strings.Join(clean, "\n")
}

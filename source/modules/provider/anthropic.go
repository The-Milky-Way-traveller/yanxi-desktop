package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"yanxipro/source/modules/models"
)

// AnthropicProvider implements the Provider interface for Anthropic's API.
type AnthropicProvider struct {
	apiKey string
	client *http.Client
}

// NewAnthropicProvider creates a new Anthropic provider.
func NewAnthropicProvider(apiKey string) *AnthropicProvider {
	return &AnthropicProvider{
		apiKey: apiKey,
		client: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

func (a *AnthropicProvider) Name() string { return "anthropic" }

type anthropicRequest struct {
	Model         string               `json:"model"`
	System        string               `json:"system,omitempty"`
	MaxTokens     int64                `json:"max_tokens"`
	Messages      []anthropicMessage   `json:"messages"`
	Stream        bool                 `json:"stream"`
	Tools         []anthropicTool      `json:"tools,omitempty"`
	Thinking      *anthropicThinking   `json:"thinking,omitempty"`
}

type anthropicMessage struct {
	Role    string             `json:"role"`
	Content []anthropicBlock   `json:"content"`
}

type anthropicBlock struct {
	Type   string          `json:"type"`
	Text   string          `json:"text,omitempty"`
	ID     string          `json:"id,omitempty"`
	Name   string          `json:"name,omitempty"`
	Input  json.RawMessage `json:"input,omitempty"`
	Source *struct {
		Type      string `json:"type"`
		MediaType string `json:"media_type"`
		Data      string `json:"data"`
	} `json:"source,omitempty"`
}

type anthropicTool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"input_schema"`
}

type anthropicThinking struct {
	Type          string `json:"type"`
	BudgetTokens  int    `json:"budget_tokens"`
}

type anthropicResponse struct {
	ID         string               `json:"id"`
	Type       string               `json:"type"`
	Role       string               `json:"role"`
	Content    []anthropicRespBlock  `json:"content"`
	StopReason string               `json:"stop_reason"`
	Usage      *anthropicUsage       `json:"usage"`
}

type anthropicRespBlock struct {
	Type  string          `json:"type"`
	Text  string          `json:"text,omitempty"`
	ID    string          `json:"id,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`
}

type anthropicStreamChunk struct {
	Type          string               `json:"type"`
	Index         int                  `json:"index"`
	Delta         *anthropicDelta      `json:"delta,omitempty"`
	ContentBlock  *anthropicRespBlock  `json:"content_block,omitempty"`
	Message       *anthropicResponse   `json:"message,omitempty"`
	Usage         *anthropicUsage      `json:"usage,omitempty"`
}

type anthropicDelta struct {
	Type        string `json:"type"`
	Text        string `json:"text,omitempty"`
	PartialJSON string `json:"partial_json,omitempty"`
	StopReason  string `json:"stop_reason,omitempty"`
}

type anthropicUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	CacheInput   int `json:"cache_creation_input_tokens"`
	CacheOutput  int `json:"cache_read_input_tokens"`
}

const anthropicAPIBase = "https://api.anthropic.com/v1"

func (a *AnthropicProvider) Chat(ctx context.Context, model models.Model, systemPrompt string, messages []Message, tools []ToolDefinition) (*ProviderResponse, error) {
	req := a.buildRequest(model, systemPrompt, messages, tools, false)
	body, _ := json.Marshal(req)

	httpReq, _ := http.NewRequestWithContext(ctx, "POST", anthropicAPIBase+"/messages", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", a.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	resp, err := a.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Anthropic API %d: %s", resp.StatusCode, string(respBody))
	}

	var result anthropicResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}

	var content strings.Builder
	for _, block := range result.Content {
		if block.Type == "text" {
			content.WriteString(block.Text)
		}
	}

	r := &ProviderResponse{Content: content.String()}
	if result.Usage != nil {
		r.Usage = Usage{
			InputTokens:  result.Usage.InputTokens,
			OutputTokens: result.Usage.OutputTokens,
		}
	}
	return r, nil
}

func (a *AnthropicProvider) StreamChat(ctx context.Context, model models.Model, systemPrompt string, messages []Message, tools []ToolDefinition) (<-chan ProviderEvent, error) {
	req := a.buildRequest(model, systemPrompt, messages, tools, true)
	body, _ := json.Marshal(req)

	httpReq, _ := http.NewRequestWithContext(ctx, "POST", anthropicAPIBase+"/messages", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", a.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	httpResp, err := a.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send: %w", err)
	}

	eventCh := make(chan ProviderEvent, 64)

	go func() {
		defer httpResp.Body.Close()
		defer close(eventCh)

		if httpResp.StatusCode != 200 {
			respBody, _ := io.ReadAll(httpResp.Body)
			eventCh <- ProviderEvent{Type: EventTypeError, Error: fmt.Errorf("Anthropic %d: %s", httpResp.StatusCode, string(respBody))}
			return
		}

		scanner := bufio.NewScanner(httpResp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

		var usage Usage

		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			data := strings.TrimPrefix(line, "data: ")

			var chunk anthropicStreamChunk
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				continue
			}

			switch chunk.Type {
			case "content_block_delta":
				if chunk.Delta != nil && chunk.Delta.Text != "" {
					eventCh <- ProviderEvent{Type: EventTypeChunk, Content: chunk.Delta.Text}
				}
				if chunk.Delta != nil && chunk.Delta.PartialJSON != "" {
					// Tool use partial JSON
				}
			case "content_block_start":
				if chunk.ContentBlock != nil && chunk.ContentBlock.Type == "tool_use" {
					eventCh <- ProviderEvent{
						Type: EventTypeToolUse,
						ToolUse: &ToolUse{
							ID:   chunk.ContentBlock.ID,
							Name: chunk.ContentBlock.Name,
						},
					}
				}
			case "message_delta":
				if chunk.Usage != nil {
					usage = Usage{
						InputTokens:  chunk.Usage.InputTokens,
						OutputTokens: chunk.Usage.OutputTokens,
					}
				}
			case "message_stop":
				eventCh <- ProviderEvent{Type: EventTypeDone, Usage: &usage}
				return
			}
		}

		if err := scanner.Err(); err != nil {
			eventCh <- ProviderEvent{Type: EventTypeError, Error: fmt.Errorf("stream: %w", err)}
		}
	}()

	return eventCh, nil
}

func (a *AnthropicProvider) buildRequest(model models.Model, systemPrompt string, messages []Message, tools []ToolDefinition, stream bool) anthropicRequest {
	req := anthropicRequest{
		Model:     model.APIModel,
		MaxTokens: model.DefaultMaxTokens,
		Stream:    stream,
	}

	if systemPrompt != "" {
		req.System = systemPrompt
	}
	if model.CanReason && model.Provider == models.ProviderAnthropic {
		thinkingTokens := model.DefaultMaxTokens / 2
		if thinkingTokens > 64000 {
			thinkingTokens = 64000
		}
		req.Thinking = &anthropicThinking{
			Type:         "enabled",
			BudgetTokens: int(thinkingTokens),
		}
		req.MaxTokens = model.DefaultMaxTokens
	}

	for _, t := range tools {
		req.Tools = append(req.Tools, anthropicTool{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: t.InputSchema,
		})
	}

	// Convert messages
	var anthropicMsgs []anthropicMessage
	for _, m := range messages {
		blocks := []anthropicBlock{{Type: "text", Text: m.Content}}
		if m.ToolUseID != "" {
			blocks = []anthropicBlock{{
				Type: "tool_result",
				Text: m.Content,
				ID:   m.ToolUseID,
			}}
		}
		anthropicMsgs = append(anthropicMsgs, anthropicMessage{
			Role:    m.Role,
			Content: blocks,
		})
	}
	req.Messages = anthropicMsgs

	return req
}

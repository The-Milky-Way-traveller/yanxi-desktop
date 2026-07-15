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

// OpenAIProvider implements the Provider interface for OpenAI-compatible APIs.
type OpenAIProvider struct {
	apiKey  string
	baseURL string
	client  *http.Client
	name    string
}

// NewOpenAIProvider creates a new OpenAI-compatible provider.
func NewOpenAIProvider(p models.ModelProvider, apiKey string) *OpenAIProvider {
	return &OpenAIProvider{
		apiKey:  apiKey,
		baseURL: resolveBaseURL(p),
		name:    string(p),
		client: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

func (o *OpenAIProvider) Name() string { return o.name }

// openAIRequest is the request body for the OpenAI chat completions API.
type openAIRequest struct {
	Model       string             `json:"model"`
	Messages    []openAIMessage    `json:"messages"`
	System      string             `json:"system,omitempty"`
	MaxTokens   int64              `json:"max_tokens,omitempty"`
	Stream      bool               `json:"stream,omitempty"`
	Tools       []openAITool       `json:"tools,omitempty"`
	Temperature float64            `json:"temperature,omitempty"`
}

type openAIMessage struct {
	Role       string          `json:"role"`
	Content    string          `json:"content,omitempty"`
	ToolCallID string          `json:"tool_call_id,omitempty"`
	ToolCalls  []openAIToolCall `json:"tool_calls,omitempty"`
}

type openAITool struct {
	Type     string       `json:"type"`
	Function openAIFunc   `json:"function"`
}

type openAIFunc struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  interface{} `json:"parameters"`
}

type openAIToolCall struct {
	ID       string        `json:"id"`
	Type     string        `json:"type"`
	Function openAIFuncCall `json:"function"`
}

type openAIFuncCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type openAIResponse struct {
	ID      string          `json:"id"`
	Object  string          `json:"object"`
	Choices []openAIChoice  `json:"choices"`
	Usage   *openAIUsage    `json:"usage,omitempty"`
}

type openAIChunk struct {
	ID      string           `json:"id"`
	Object  string           `json:"object"`
	Choices []openAIChunkChoice `json:"choices"`
}

type openAIChoice struct {
	Index        int            `json:"index"`
	Message      openAIMessage  `json:"message"`
	FinishReason string         `json:"finish_reason"`
}

type openAIChunkChoice struct {
	Index        int              `json:"index"`
	Delta        openAIDelta      `json:"delta"`
	FinishReason *string          `json:"finish_reason"`
}

type openAIDelta struct {
	Content   string           `json:"content,omitempty"`
	Role      string           `json:"role,omitempty"`
	ToolCalls []openAIToolCall `json:"tool_calls,omitempty"`
}

type openAIUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
}

func (o *OpenAIProvider) Chat(ctx context.Context, model models.Model, systemPrompt string, messages []Message, tools []ToolDefinition) (*ProviderResponse, error) {
	req := o.buildRequest(model, systemPrompt, messages, tools, false)
	resp, err := o.sendRequest(ctx, req)
	if err != nil {
		return nil, err
	}

	var result openAIResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	r := &ProviderResponse{
		Content: result.Choices[0].Message.Content,
	}
	if result.Usage != nil {
		r.Usage = Usage{
			InputTokens:  result.Usage.PromptTokens,
			OutputTokens: result.Usage.CompletionTokens,
		}
	}
	return r, nil
}

func (o *OpenAIProvider) StreamChat(ctx context.Context, model models.Model, systemPrompt string, messages []Message, tools []ToolDefinition) (<-chan ProviderEvent, error) {
	req := o.buildRequest(model, systemPrompt, messages, tools, true)
	rawBody, _ := json.Marshal(req)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", o.baseURL+"/chat/completions", bytes.NewReader(rawBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+o.apiKey)
	if o.name == "openrouter" {
		httpReq.Header.Set("HTTP-Referer", "https://yanxipro.app")
		httpReq.Header.Set("X-Title", "yanxipro")
	}

	httpResp, err := o.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}

	eventCh := make(chan ProviderEvent, 64)

	go func() {
		defer httpResp.Body.Close()
		defer close(eventCh)

		if httpResp.StatusCode != 200 {
			body, _ := io.ReadAll(httpResp.Body)
			eventCh <- ProviderEvent{Type: EventTypeError, Error: fmt.Errorf("API error %d: %s", httpResp.StatusCode, string(body))}
			return
		}

		scanner := bufio.NewScanner(httpResp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

		var fullContent strings.Builder
		var usage Usage

		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				eventCh <- ProviderEvent{Type: EventTypeDone, Usage: &usage}
				return
			}

			var chunk openAIChunk
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				continue
			}

			for _, choice := range chunk.Choices {
				if choice.Delta.Content != "" {
					fullContent.WriteString(choice.Delta.Content)
					eventCh <- ProviderEvent{Type: EventTypeChunk, Content: choice.Delta.Content}
				}
				if choice.Delta.ToolCalls != nil {
					for _, tc := range choice.Delta.ToolCalls {
						var input map[string]interface{}
						json.Unmarshal([]byte(tc.Function.Arguments), &input)
						eventCh <- ProviderEvent{
							Type: EventTypeToolUse,
							ToolUse: &ToolUse{
								ID:    tc.ID,
								Name:  tc.Function.Name,
								Input: input,
							},
						}
					}
				}
			}
		}

		if err := scanner.Err(); err != nil {
			eventCh <- ProviderEvent{Type: EventTypeError, Error: fmt.Errorf("stream read: %w", err)}
		}
	}()

	return eventCh, nil
}

func (o *OpenAIProvider) buildRequest(model models.Model, systemPrompt string, messages []Message, tools []ToolDefinition, stream bool) openAIRequest {
	req := openAIRequest{
		Model:       model.APIModel,
		MaxTokens:   model.DefaultMaxTokens,
		Stream:      stream,
		Temperature: 0.0,
	}

	if systemPrompt != "" {
		req.System = systemPrompt
	}

	for _, m := range messages {
		msg := openAIMessage{Role: m.Role, Content: m.Content}
		if m.ToolUseID != "" {
			msg.ToolCallID = m.ToolUseID
			// Tool result messages use role "tool"
			if m.Role == "tool" {
				msg.Role = "tool"
			}
		}
		req.Messages = append(req.Messages, msg)
	}

	for _, t := range tools {
		req.Tools = append(req.Tools, openAITool{
			Type: "function",
			Function: openAIFunc{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.InputSchema,
			},
		})
	}

	return req
}

func (o *OpenAIProvider) sendRequest(ctx context.Context, req openAIRequest) (json.RawMessage, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", o.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+o.apiKey)

	resp, err := o.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API %d: %s", resp.StatusCode, string(respBody))
	}
	return respBody, nil
}

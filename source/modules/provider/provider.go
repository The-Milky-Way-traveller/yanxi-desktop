// Package provider implements LLM provider clients.
package provider

import (
	"context"

	"yanxipro/source/modules/models"
)

// EventType categorises provider stream events.
type EventType string

const (
	EventTypeChunk      EventType = "chunk"
	EventTypeReasoning  EventType = "reasoning"
	EventTypeDone       EventType = "done"
	EventTypeToolUse    EventType = "tool_use"
	EventTypeToolResult EventType = "tool_result"
	EventTypeError      EventType = "error"
)

// ProviderEvent is emitted during streaming.
type ProviderEvent struct {
	Type    EventType
	Content string
	ToolUse *ToolUse
	Usage   *Usage
	Error   error
}

// ToolUse represents a tool call requested by the model.
type ToolUse struct {
	ID    string                 `json:"id"`
	Name  string                 `json:"name"`
	Input map[string]interface{} `json:"input"`
}

// ToolResult is the result of executing a tool.
type ToolResult struct {
	ToolUseID string `json:"tool_use_id"`
	Content   string `json:"content"`
	IsError   bool   `json:"is_error"`
}

// Usage tracks token usage for a request.
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	CacheInput   int `json:"cache_input"`
	CacheOutput  int `json:"cache_output"`
}

// Message represents a message in a conversation.
type Message struct {
	Role       string        `json:"role"`
	Content    string        `json:"content"`
	ToolUseID  string        `json:"tool_use_id,omitempty"`
	ToolName   string        `json:"tool_name,omitempty"`
	ToolInput  interface{}   `json:"tool_input,omitempty"`
	ToolResult string        `json:"tool_result,omitempty"`
	IsError    bool          `json:"is_error,omitempty"`
}

// ProviderResponse is returned by a non-streaming chat call.
type ProviderResponse struct {
	Content string
	Usage   Usage
}

// Provider is the interface for LLM providers.
type Provider interface {
	// Chat sends a message and returns the full response.
	Chat(ctx context.Context, model models.Model, systemPrompt string, messages []Message, tools []ToolDefinition) (*ProviderResponse, error)

	// StreamChat sends a message and streams the response via events.
	StreamChat(ctx context.Context, model models.Model, systemPrompt string, messages []Message, tools []ToolDefinition) (<-chan ProviderEvent, error)

	// Name returns the provider name.
	Name() string
}

// ToolDefinition describes a tool that the model can call.
type ToolDefinition struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema interface{} `json:"input_schema"`
}

// NewProvider creates a provider by model provider type.
func NewProvider(p models.ModelProvider, apiKey string) Provider {
	switch p {
	case models.ProviderAnthropic:
		return NewAnthropicProvider(apiKey)
	case models.ProviderOpenAI, models.ProviderGROQ, models.ProviderXAI, models.ProviderOpenRouter, models.ProviderLocal:
		return NewOpenAIProvider(p, apiKey)
	case models.ProviderCopilot:
		return NewCopilotProvider(apiKey)
	default:
		return NewOpenAIProvider(p, apiKey)
	}
}

// Handler is the exported module entry point (yanxi-single convention).
var Handler = handler

func handler(d map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"result": "provider module loaded"}
}

// Helper: resolve API base URL by provider type.
func resolveBaseURL(p models.ModelProvider) string {
	switch p {
	case models.ProviderGROQ:
		return "https://api.groq.com/openai/v1"
	case models.ProviderXAI:
		return "https://api.x.ai/v1"
	case models.ProviderOpenRouter:
		return "https://openrouter.ai/api/v1"
	default:
		return "https://api.openai.com/v1"
	}
}

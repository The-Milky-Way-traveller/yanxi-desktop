package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"yanxipro/source/modules/models"
)

// CopilotProvider implements the Provider interface for GitHub Copilot.
type CopilotProvider struct {
	token  string
	client *http.Client
}

// NewCopilotProvider creates a Copilot provider using a GitHub token.
func NewCopilotProvider(token string) *CopilotProvider {
	return &CopilotProvider{
		token: token,
		client: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

func (c *CopilotProvider) Name() string { return "copilot" }

type copilotTokenResponse struct {
	Token string `json:"token"`
}

func (c *CopilotProvider) getCopilotToken(ctx context.Context) (string, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/copilot_internal/v2/token", nil)
	req.Header.Set("Authorization", "token "+c.token)
	req.Header.Set("User-Agent", "yanxipro/0.1.0")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("copilot token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("copilot token HTTP %d", resp.StatusCode)
	}

	var tokenResp copilotTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("decode token: %w", err)
	}
	return tokenResp.Token, nil
}

func (c *CopilotProvider) Chat(ctx context.Context, model models.Model, systemPrompt string, messages []Message, tools []ToolDefinition) (*ProviderResponse, error) {
	token, err := c.getCopilotToken(ctx)
	if err != nil {
		return nil, err
	}

	// Copilot uses an OpenAI-compatible API
	openAI := NewOpenAIProvider(models.ProviderOpenAI, token)
	openAI.baseURL = "https://api.githubcopilot.com"
	openAI.name = "copilot"
	return openAI.Chat(ctx, model, systemPrompt, messages, tools)
}

func (c *CopilotProvider) StreamChat(ctx context.Context, model models.Model, systemPrompt string, messages []Message, tools []ToolDefinition) (<-chan ProviderEvent, error) {
	token, err := c.getCopilotToken(ctx)
	if err != nil {
		ch := make(chan ProviderEvent, 1)
		ch <- ProviderEvent{Type: EventTypeError, Error: err}
		close(ch)
		return ch, nil
	}

	openAI := NewOpenAIProvider(models.ProviderOpenAI, token)
	openAI.baseURL = "https://api.githubcopilot.com"
	openAI.name = "copilot"
	return openAI.StreamChat(ctx, model, systemPrompt, messages, tools)
}

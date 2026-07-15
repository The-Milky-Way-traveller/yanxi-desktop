package models

import "maps"

// ModelID is a unique identifier for a model.
type ModelID string

// ModelProvider identifies the provider that serves a model.
type ModelProvider string

// Model describes an LLM model with pricing and capabilities.
type Model struct {
	ID                   ModelID       `json:"id"`
	Name                 string        `json:"name"`
	Provider             ModelProvider `json:"provider"`
	APIModel             string        `json:"api_model"`
	CostPer1MIn          float64       `json:"cost_per_1m_in"`
	CostPer1MOut         float64       `json:"cost_per_1m_out"`
	CostPer1MInCached    float64       `json:"cost_per_1m_in_cached"`
	CostPer1MOutCached   float64       `json:"cost_per_1m_out_cached"`
	ContextWindow        int64         `json:"context_window"`
	DefaultMaxTokens     int64         `json:"default_max_tokens"`
	CanReason            bool          `json:"can_reason"`
	SupportsAttachments  bool          `json:"supports_attachments"`
}

// Provider constants
const (
	ProviderAnthropic   ModelProvider = "anthropic"
	ProviderOpenAI      ModelProvider = "openai"
	ProviderAzure       ModelProvider = "azure"
	ProviderCopilot     ModelProvider = "copilot"
	ProviderGROQ        ModelProvider = "groq"
	ProviderOpenRouter  ModelProvider = "openrouter"
	ProviderXAI         ModelProvider = "xai"
	ProviderLocal       ModelProvider = "local"
	ProviderBedrock     ModelProvider = "bedrock"
	ProviderGemini      ModelProvider = "gemini"
	ProviderVertexAI    ModelProvider = "vertexai"
	ProviderMock        ModelProvider = "__mock"
)

// Model ID constants — Anthropic
const (
	Claude35Sonnet ModelID = "claude-3.5-sonnet"
	Claude3Haiku   ModelID = "claude-3-haiku"
	Claude37Sonnet ModelID = "claude-3.7-sonnet"
	Claude35Haiku  ModelID = "claude-3.5-haiku"
	Claude3Opus    ModelID = "claude-3-opus"
	Claude4Opus    ModelID = "claude-4-opus"
	Claude4Sonnet  ModelID = "claude-4-sonnet"
)

// Model ID constants — OpenAI
const (
	GPT41         ModelID = "gpt-4.1"
	GPT41Mini     ModelID = "gpt-4.1-mini"
	GPT41Nano     ModelID = "gpt-4.1-nano"
	GPT45Preview  ModelID = "gpt-4.5-preview"
	GPT4o         ModelID = "gpt-4o"
	GPT4oMini     ModelID = "gpt-4o-mini"
	O1            ModelID = "o1"
	O1Pro         ModelID = "o1-pro"
	O1Mini        ModelID = "o1-mini"
	O3            ModelID = "o3"
	O3Mini        ModelID = "o3-mini"
	O4Mini        ModelID = "o4-mini"
)

// Model ID constants — Azure
const (
	AzureGPT41        ModelID = "azure.gpt-4.1"
	AzureGPT41Mini    ModelID = "azure.gpt-4.1-mini"
	AzureGPT41Nano    ModelID = "azure.gpt-4.1-nano"
	AzureGPT45Preview ModelID = "azure.gpt-4.5-preview"
	AzureGPT4o        ModelID = "azure.gpt-4o"
	AzureGPT4oMini    ModelID = "azure.gpt-4o-mini"
	AzureO1           ModelID = "azure.o1"
	AzureO1Mini       ModelID = "azure.o1-mini"
	AzureO3           ModelID = "azure.o3"
	AzureO3Mini       ModelID = "azure.o3-mini"
	AzureO4Mini       ModelID = "azure.o4-mini"
)

// Model ID constants — Copilot
const (
	CopilotGTP35Turbo    ModelID = "copilot.gpt-3.5-turbo"
	CopilotGPT4o         ModelID = "copilot.gpt-4o"
	CopilotGPT4oMini     ModelID = "copilot.gpt-4o-mini"
	CopilotGPT41         ModelID = "copilot.gpt-4.1"
	CopilotClaude35      ModelID = "copilot.claude-3.5-sonnet"
	CopilotClaude37      ModelID = "copilot.claude-3.7-sonnet"
	CopilotClaude4       ModelID = "copilot.claude-sonnet-4"
	CopilotO1            ModelID = "copilot.o1"
	CopilotO3Mini        ModelID = "copilot.o3-mini"
	CopilotO4Mini        ModelID = "copilot.o4-mini"
	CopilotGemini20      ModelID = "copilot.gemini-2.0-flash"
	CopilotGemini25      ModelID = "copilot.gemini-2.5-pro"
	CopilotGPT4          ModelID = "copilot.gpt-4"
	CopilotClaude37Thought ModelID = "copilot.claude-3.7-sonnet-thought"
)

// Model ID constants — Groq
const (
	QWENQwq                   ModelID = "qwen-qwq"
	Llama4Scout               ModelID = "meta-llama/llama-4-scout-17b-16e-instruct"
	Llama4Maverick            ModelID = "meta-llama/llama-4-maverick-17b-128e-instruct"
	Llama3_3_70BVersatile     ModelID = "llama-3.3-70b-versatile"
	DeepseekR1DistillLlama70b ModelID = "deepseek-r1-distill-llama-70b"
)

// Model ID constants — OpenRouter
const (
	OpenRouterGPT41         ModelID = "openrouter.gpt-4.1"
	OpenRouterGPT41Mini     ModelID = "openrouter.gpt-4.1-mini"
	OpenRouterGPT41Nano     ModelID = "openrouter.gpt-4.1-nano"
	OpenRouterGPT45Preview  ModelID = "openrouter.gpt-4.5-preview"
	OpenRouterGPT4o         ModelID = "openrouter.gpt-4o"
	OpenRouterGPT4oMini     ModelID = "openrouter.gpt-4o-mini"
	OpenRouterO1            ModelID = "openrouter.o1"
	OpenRouterO1Pro         ModelID = "openrouter.o1-pro"
	OpenRouterO1Mini        ModelID = "openrouter.o1-mini"
	OpenRouterO3            ModelID = "openrouter.o3"
	OpenRouterO3Mini        ModelID = "openrouter.o3-mini"
	OpenRouterO4Mini        ModelID = "openrouter.o4-mini"
	OpenRouterClaude35Sonnet ModelID = "openrouter.claude-3.5-sonnet"
	OpenRouterClaude3Haiku  ModelID = "openrouter.claude-3-haiku"
	OpenRouterClaude37Sonnet ModelID = "openrouter.claude-3.7-sonnet"
	OpenRouterClaude35Haiku ModelID = "openrouter.claude-3.5-haiku"
	OpenRouterClaude3Opus   ModelID = "openrouter.claude-3-opus"
	OpenRouterDeepSeekR1Free ModelID = "openrouter.deepseek-r1-free"
)

// Model ID constants — xAI
const (
	XAIGrok3Beta        ModelID = "grok-3-beta"
	XAIGrok3MiniBeta    ModelID = "grok-3-mini-beta"
	XAIGrok3FastBeta    ModelID = "grok-3-fast-beta"
	XAiGrok3MiniFastBeta ModelID = "grok-3-mini-fast-beta"
)

// Model ID constants — Bedrock
const (
	BedrockClaude37Sonnet ModelID = "bedrock.claude-3.7-sonnet"
)

// Stub IDs for removed providers
const (
	Gemini25              ModelID = "gemini-2.5"
	Gemini25Flash         ModelID = "gemini-2.5-flash"
	VertexAIGemini25      ModelID = "vertexai-gemini-2.5"
	VertexAIGemini25Flash ModelID = "vertexai-gemini-2.5-flash"
)

// ProviderPopularity defines the order providers are shown in the UI.
var ProviderPopularity = map[ModelProvider]int{
	ProviderCopilot:   1,
	ProviderAnthropic: 2,
	ProviderOpenAI:    3,
	ProviderGROQ:      5,
	ProviderOpenRouter: 6,
	ProviderBedrock:   7,
	ProviderAzure:     8,
}

// AnthropicModels contains all models for the Anthropic provider.
var AnthropicModels = map[ModelID]Model{
	Claude35Sonnet: {ID: Claude35Sonnet, Name: "Claude 3.5 Sonnet", Provider: ProviderAnthropic, APIModel: "claude-3-5-sonnet-20241022", CostPer1MIn: 3.0, CostPer1MOut: 15.0, ContextWindow: 200000, DefaultMaxTokens: 8192, SupportsAttachments: true},
	Claude3Haiku:  {ID: Claude3Haiku, Name: "Claude 3 Haiku", Provider: ProviderAnthropic, APIModel: "claude-3-haiku-20240307", CostPer1MIn: 0.25, CostPer1MOut: 1.25, ContextWindow: 200000, DefaultMaxTokens: 4096, SupportsAttachments: true},
	Claude37Sonnet: {ID: Claude37Sonnet, Name: "Claude 3.7 Sonnet", Provider: ProviderAnthropic, APIModel: "claude-3-7-sonnet-20250219", CostPer1MIn: 3.0, CostPer1MOut: 15.0, CostPer1MInCached: 0.30, CostPer1MOutCached: 1.50, ContextWindow: 200000, DefaultMaxTokens: 8192, CanReason: true, SupportsAttachments: true},
	Claude35Haiku: {ID: Claude35Haiku, Name: "Claude 3.5 Haiku", Provider: ProviderAnthropic, APIModel: "claude-3-5-haiku-20241022", CostPer1MIn: 1.0, CostPer1MOut: 5.0, ContextWindow: 200000, DefaultMaxTokens: 8192, SupportsAttachments: true},
	Claude3Opus:   {ID: Claude3Opus, Name: "Claude 3 Opus", Provider: ProviderAnthropic, APIModel: "claude-3-opus-20240229", CostPer1MIn: 15.0, CostPer1MOut: 75.0, ContextWindow: 200000, DefaultMaxTokens: 4096, SupportsAttachments: true},
	Claude4Opus:   {ID: Claude4Opus, Name: "Claude 4 Opus", Provider: ProviderAnthropic, APIModel: "claude-4-opus-20250514", CostPer1MIn: 15.0, CostPer1MOut: 75.0, ContextWindow: 200000, DefaultMaxTokens: 8192, CanReason: true, SupportsAttachments: true},
	Claude4Sonnet: {ID: Claude4Sonnet, Name: "Claude 4 Sonnet", Provider: ProviderAnthropic, APIModel: "claude-4-sonnet-20250522", CostPer1MIn: 3.0, CostPer1MOut: 15.0, CostPer1MInCached: 0.30, CostPer1MOutCached: 1.50, ContextWindow: 200000, DefaultMaxTokens: 8192, CanReason: true, SupportsAttachments: true},
}

// OpenAIModels contains all models for the OpenAI provider.
var OpenAIModels = map[ModelID]Model{
	GPT41:        {ID: GPT41, Name: "GPT-4.1", Provider: ProviderOpenAI, APIModel: "gpt-4.1-2025-04-14", CostPer1MIn: 2.0, CostPer1MOut: 8.0, ContextWindow: 1047000, DefaultMaxTokens: 16384, SupportsAttachments: true},
	GPT41Mini:    {ID: GPT41Mini, Name: "GPT-4.1 Mini", Provider: ProviderOpenAI, APIModel: "gpt-4.1-mini-2025-04-14", CostPer1MIn: 0.40, CostPer1MOut: 1.60, ContextWindow: 1047000, DefaultMaxTokens: 16384, SupportsAttachments: true},
	GPT41Nano:    {ID: GPT41Nano, Name: "GPT-4.1 Nano", Provider: ProviderOpenAI, APIModel: "gpt-4.1-nano-2025-04-14", CostPer1MIn: 0.10, CostPer1MOut: 0.40, ContextWindow: 1047000, DefaultMaxTokens: 16384, SupportsAttachments: true},
	GPT45Preview: {ID: GPT45Preview, Name: "GPT-4.5 Preview", Provider: ProviderOpenAI, APIModel: "gpt-4.5-preview-2025-06-10", CostPer1MIn: 75.0, CostPer1MOut: 150.0, ContextWindow: 200000, DefaultMaxTokens: 16384, CanReason: true, SupportsAttachments: true},
	GPT4o:        {ID: GPT4o, Name: "GPT-4o", Provider: ProviderOpenAI, APIModel: "gpt-4o-2025-06-05", CostPer1MIn: 2.50, CostPer1MOut: 10.0, CostPer1MInCached: 1.25, CostPer1MOutCached: 5.0, ContextWindow: 128000, DefaultMaxTokens: 16384, SupportsAttachments: true},
	GPT4oMini:    {ID: GPT4oMini, Name: "GPT-4o Mini", Provider: ProviderOpenAI, APIModel: "gpt-4o-mini-2025-07-18", CostPer1MIn: 0.15, CostPer1MOut: 0.60, CostPer1MInCached: 0.075, CostPer1MOutCached: 0.30, ContextWindow: 128000, DefaultMaxTokens: 16384, SupportsAttachments: true},
	O1:           {ID: O1, Name: "o1", Provider: ProviderOpenAI, APIModel: "o1-2025-06-05", CostPer1MIn: 15.0, CostPer1MOut: 60.0, CostPer1MInCached: 7.50, CostPer1MOutCached: 30.0, ContextWindow: 200000, DefaultMaxTokens: 100000, CanReason: true, SupportsAttachments: true},
	O1Pro:        {ID: O1Pro, Name: "o1 Pro", Provider: ProviderOpenAI, APIModel: "o1-pro-2025-06-05", CostPer1MIn: 150.0, CostPer1MOut: 600.0, ContextWindow: 200000, DefaultMaxTokens: 100000, CanReason: true, SupportsAttachments: true},
	O1Mini:       {ID: O1Mini, Name: "o1-mini", Provider: ProviderOpenAI, APIModel: "o1-mini-2025-07-18", CostPer1MIn: 1.10, CostPer1MOut: 4.40, ContextWindow: 128000, DefaultMaxTokens: 65536, CanReason: true, SupportsAttachments: true},
	O3:           {ID: O3, Name: "o3", Provider: ProviderOpenAI, APIModel: "o3-2025-06-05", CostPer1MIn: 10.0, CostPer1MOut: 40.0, ContextWindow: 200000, DefaultMaxTokens: 100000, CanReason: true, SupportsAttachments: true},
	O3Mini:       {ID: O3Mini, Name: "o3-mini", Provider: ProviderOpenAI, APIModel: "o3-mini-2025-07-18", CostPer1MIn: 1.10, CostPer1MOut: 4.40, CostPer1MInCached: 0.55, CostPer1MOutCached: 2.20, ContextWindow: 200000, DefaultMaxTokens: 100000, CanReason: true, SupportsAttachments: true},
	O4Mini:       {ID: O4Mini, Name: "o4-mini", Provider: ProviderOpenAI, APIModel: "o4-mini-2025-07-18", CostPer1MIn: 0.15, CostPer1MOut: 0.60, CostPer1MInCached: 0.075, CostPer1MOutCached: 0.30, ContextWindow: 200000, DefaultMaxTokens: 100000, CanReason: true, SupportsAttachments: true},
}

// GroqModels contains models for the Groq provider.
var GroqModels = map[ModelID]Model{
	QWENQwq:                   {ID: QWENQwq, Name: "Qwen QwQ", Provider: ProviderGROQ, APIModel: "qwen-qwq-32b", CostPer1MIn: 0.15, CostPer1MOut: 0.60, ContextWindow: 131072, DefaultMaxTokens: 16384, CanReason: true},
	Llama4Scout:               {ID: Llama4Scout, Name: "Llama 4 Scout", Provider: ProviderGROQ, APIModel: "meta-llama/llama-4-scout-17b-16e-instruct", CostPer1MIn: 0.10, CostPer1MOut: 0.40, ContextWindow: 1048576, DefaultMaxTokens: 8192},
	Llama4Maverick:            {ID: Llama4Maverick, Name: "Llama 4 Maverick", Provider: ProviderGROQ, APIModel: "meta-llama/llama-4-maverick-17b-128e-instruct", CostPer1MIn: 0.10, CostPer1MOut: 0.40, ContextWindow: 1048576, DefaultMaxTokens: 8192},
	Llama3_3_70BVersatile:     {ID: Llama3_3_70BVersatile, Name: "Llama 3.3 70B", Provider: ProviderGROQ, APIModel: "llama-3.3-70b-versatile", CostPer1MIn: 0.59, CostPer1MOut: 0.79, ContextWindow: 131072, DefaultMaxTokens: 8192},
	DeepseekR1DistillLlama70b: {ID: DeepseekR1DistillLlama70b, Name: "DeepSeek R1 Distill Llama 70B", Provider: ProviderGROQ, APIModel: "deepseek-r1-distill-llama-70b", CostPer1MIn: 0.75, CostPer1MOut: 0.99, ContextWindow: 131072, DefaultMaxTokens: 16384, CanReason: true},
}

// OpenRouterModels contains models for the OpenRouter provider.
var OpenRouterModels = map[ModelID]Model{
	OpenRouterGPT41:         {ID: OpenRouterGPT41, Name: "OpenRouter GPT-4.1", Provider: ProviderOpenRouter, APIModel: "openai/gpt-4.1", CostPer1MIn: 2.0, CostPer1MOut: 8.0, ContextWindow: 1047000, DefaultMaxTokens: 16384},
	OpenRouterGPT41Mini:     {ID: OpenRouterGPT41Mini, Name: "OpenRouter GPT-4.1 Mini", Provider: ProviderOpenRouter, APIModel: "openai/gpt-4.1-mini", CostPer1MIn: 0.40, CostPer1MOut: 1.60, ContextWindow: 1047000, DefaultMaxTokens: 16384},
	OpenRouterGPT41Nano:     {ID: OpenRouterGPT41Nano, Name: "OpenRouter GPT-4.1 Nano", Provider: ProviderOpenRouter, APIModel: "openai/gpt-4.1-nano", CostPer1MIn: 0.10, CostPer1MOut: 0.40, ContextWindow: 1047000, DefaultMaxTokens: 16384},
	OpenRouterGPT45Preview:  {ID: OpenRouterGPT45Preview, Name: "OpenRouter GPT-4.5 Preview", Provider: ProviderOpenRouter, APIModel: "openai/gpt-4.5-preview", CostPer1MIn: 75.0, CostPer1MOut: 150.0, ContextWindow: 200000, DefaultMaxTokens: 16384},
	OpenRouterGPT4o:         {ID: OpenRouterGPT4o, Name: "OpenRouter GPT-4o", Provider: ProviderOpenRouter, APIModel: "openai/gpt-4o", CostPer1MIn: 2.50, CostPer1MOut: 10.0, ContextWindow: 128000, DefaultMaxTokens: 16384},
	OpenRouterGPT4oMini:     {ID: OpenRouterGPT4oMini, Name: "OpenRouter GPT-4o Mini", Provider: ProviderOpenRouter, APIModel: "openai/gpt-4o-mini", CostPer1MIn: 0.15, CostPer1MOut: 0.60, ContextWindow: 128000, DefaultMaxTokens: 16384},
	OpenRouterO1:            {ID: OpenRouterO1, Name: "OpenRouter o1", Provider: ProviderOpenRouter, APIModel: "openai/o1", CostPer1MIn: 15.0, CostPer1MOut: 60.0, ContextWindow: 200000, DefaultMaxTokens: 100000},
	OpenRouterO1Pro:         {ID: OpenRouterO1Pro, Name: "OpenRouter o1 Pro", Provider: ProviderOpenRouter, APIModel: "openai/o1-pro", CostPer1MIn: 150.0, CostPer1MOut: 600.0, ContextWindow: 200000, DefaultMaxTokens: 100000},
	OpenRouterO1Mini:        {ID: OpenRouterO1Mini, Name: "OpenRouter o1-mini", Provider: ProviderOpenRouter, APIModel: "openai/o1-mini", CostPer1MIn: 1.10, CostPer1MOut: 4.40, ContextWindow: 128000, DefaultMaxTokens: 65536},
	OpenRouterO3:            {ID: OpenRouterO3, Name: "OpenRouter o3", Provider: ProviderOpenRouter, APIModel: "openai/o3", CostPer1MIn: 10.0, CostPer1MOut: 40.0, ContextWindow: 200000, DefaultMaxTokens: 100000},
	OpenRouterO3Mini:        {ID: OpenRouterO3Mini, Name: "OpenRouter o3-mini", Provider: ProviderOpenRouter, APIModel: "openai/o3-mini", CostPer1MIn: 1.10, CostPer1MOut: 4.40, ContextWindow: 200000, DefaultMaxTokens: 100000},
	OpenRouterO4Mini:        {ID: OpenRouterO4Mini, Name: "OpenRouter o4-mini", Provider: ProviderOpenRouter, APIModel: "openai/o4-mini", CostPer1MIn: 0.15, CostPer1MOut: 0.60, ContextWindow: 200000, DefaultMaxTokens: 100000},
	OpenRouterClaude35Sonnet: {ID: OpenRouterClaude35Sonnet, Name: "OpenRouter Claude 3.5 Sonnet", Provider: ProviderOpenRouter, APIModel: "anthropic/claude-3.5-sonnet", CostPer1MIn: 3.0, CostPer1MOut: 15.0, ContextWindow: 200000, DefaultMaxTokens: 8192},
	OpenRouterClaude3Haiku:  {ID: OpenRouterClaude3Haiku, Name: "OpenRouter Claude 3 Haiku", Provider: ProviderOpenRouter, APIModel: "anthropic/claude-3-haiku", CostPer1MIn: 0.25, CostPer1MOut: 1.25, ContextWindow: 200000, DefaultMaxTokens: 4096},
	OpenRouterClaude37Sonnet: {ID: OpenRouterClaude37Sonnet, Name: "OpenRouter Claude 3.7 Sonnet", Provider: ProviderOpenRouter, APIModel: "anthropic/claude-3.7-sonnet", CostPer1MIn: 3.0, CostPer1MOut: 15.0, ContextWindow: 200000, DefaultMaxTokens: 8192},
	OpenRouterClaude35Haiku: {ID: OpenRouterClaude35Haiku, Name: "OpenRouter Claude 3.5 Haiku", Provider: ProviderOpenRouter, APIModel: "anthropic/claude-3.5-haiku", CostPer1MIn: 1.0, CostPer1MOut: 5.0, ContextWindow: 200000, DefaultMaxTokens: 8192},
	OpenRouterClaude3Opus:   {ID: OpenRouterClaude3Opus, Name: "OpenRouter Claude 3 Opus", Provider: ProviderOpenRouter, APIModel: "anthropic/claude-3-opus", CostPer1MIn: 15.0, CostPer1MOut: 75.0, ContextWindow: 200000, DefaultMaxTokens: 4096},
	OpenRouterDeepSeekR1Free: {ID: OpenRouterDeepSeekR1Free, Name: "DeepSeek R1 Free", Provider: ProviderOpenRouter, APIModel: "deepseek/deepseek-r1", CostPer1MIn: 0.0, CostPer1MOut: 0.0, ContextWindow: 128000, DefaultMaxTokens: 16384},
}

// XAIModels contains models for the xAI provider.
var XAIModels = map[ModelID]Model{
	XAIGrok3Beta:        {ID: XAIGrok3Beta, Name: "Grok 3 Beta", Provider: ProviderXAI, APIModel: "grok-3-beta", CostPer1MIn: 3.0, CostPer1MOut: 15.0, ContextWindow: 131072, DefaultMaxTokens: 8192},
	XAIGrok3MiniBeta:    {ID: XAIGrok3MiniBeta, Name: "Grok 3 Mini Beta", Provider: ProviderXAI, APIModel: "grok-3-mini-beta", CostPer1MIn: 0.30, CostPer1MOut: 1.50, ContextWindow: 131072, DefaultMaxTokens: 8192},
	XAIGrok3FastBeta:    {ID: XAIGrok3FastBeta, Name: "Grok 3 Fast Beta", Provider: ProviderXAI, APIModel: "grok-3-fast-beta", CostPer1MIn: 5.0, CostPer1MOut: 25.0, ContextWindow: 131072, DefaultMaxTokens: 8192},
	XAiGrok3MiniFastBeta: {ID: XAiGrok3MiniFastBeta, Name: "Grok 3 Mini Fast Beta", Provider: ProviderXAI, APIModel: "grok-3-mini-fast-beta", CostPer1MIn: 5.0, CostPer1MOut: 25.0, ContextWindow: 131072, DefaultMaxTokens: 8192},
}

// AzureModels contains models for the Azure provider.
var AzureModels = map[ModelID]Model{
	AzureGPT41:        {ID: AzureGPT41, Name: "Azure GPT-4.1", Provider: ProviderAzure, APIModel: "gpt-4.1", CostPer1MIn: 2.0, CostPer1MOut: 8.0, ContextWindow: 1047000, DefaultMaxTokens: 16384},
	AzureGPT41Mini:    {ID: AzureGPT41Mini, Name: "Azure GPT-4.1 Mini", Provider: ProviderAzure, APIModel: "gpt-4.1-mini", CostPer1MIn: 0.40, CostPer1MOut: 1.60, ContextWindow: 1047000, DefaultMaxTokens: 16384},
	AzureGPT41Nano:    {ID: AzureGPT41Nano, Name: "Azure GPT-4.1 Nano", Provider: ProviderAzure, APIModel: "gpt-4.1-nano", CostPer1MIn: 0.10, CostPer1MOut: 0.40, ContextWindow: 1047000, DefaultMaxTokens: 16384},
	AzureGPT45Preview: {ID: AzureGPT45Preview, Name: "Azure GPT-4.5 Preview", Provider: ProviderAzure, APIModel: "gpt-4.5-preview", CostPer1MIn: 75.0, CostPer1MOut: 150.0, ContextWindow: 200000, DefaultMaxTokens: 16384},
	AzureGPT4o:        {ID: AzureGPT4o, Name: "Azure GPT-4o", Provider: ProviderAzure, APIModel: "gpt-4o", CostPer1MIn: 2.50, CostPer1MOut: 10.0, ContextWindow: 128000, DefaultMaxTokens: 16384},
	AzureGPT4oMini:    {ID: AzureGPT4oMini, Name: "Azure GPT-4o Mini", Provider: ProviderAzure, APIModel: "gpt-4o-mini", CostPer1MIn: 0.15, CostPer1MOut: 0.60, ContextWindow: 128000, DefaultMaxTokens: 16384},
	AzureO1:           {ID: AzureO1, Name: "Azure o1", Provider: ProviderAzure, APIModel: "o1", CostPer1MIn: 15.0, CostPer1MOut: 60.0, ContextWindow: 200000, DefaultMaxTokens: 100000},
	AzureO1Mini:       {ID: AzureO1Mini, Name: "Azure o1-mini", Provider: ProviderAzure, APIModel: "o1-mini", CostPer1MIn: 1.10, CostPer1MOut: 4.40, ContextWindow: 128000, DefaultMaxTokens: 65536},
	AzureO3:           {ID: AzureO3, Name: "Azure o3", Provider: ProviderAzure, APIModel: "o3", CostPer1MIn: 10.0, CostPer1MOut: 40.0, ContextWindow: 200000, DefaultMaxTokens: 100000},
	AzureO3Mini:       {ID: AzureO3Mini, Name: "Azure o3-mini", Provider: ProviderAzure, APIModel: "o3-mini", CostPer1MIn: 1.10, CostPer1MOut: 4.40, ContextWindow: 200000, DefaultMaxTokens: 100000},
	AzureO4Mini:       {ID: AzureO4Mini, Name: "Azure o4-mini", Provider: ProviderAzure, APIModel: "o4-mini", CostPer1MIn: 0.15, CostPer1MOut: 0.60, ContextWindow: 200000, DefaultMaxTokens: 100000},
}

// CopilotModels contains models for the Copilot provider.
var CopilotModels = map[ModelID]Model{
	CopilotGPT4o:         {ID: CopilotGPT4o, Name: "Copilot GPT-4o", Provider: ProviderCopilot, APIModel: "gpt-4o", CostPer1MIn: 0, CostPer1MOut: 0, ContextWindow: 128000, DefaultMaxTokens: 16384, SupportsAttachments: true},
	CopilotGPT4oMini:     {ID: CopilotGPT4oMini, Name: "Copilot GPT-4o Mini", Provider: ProviderCopilot, APIModel: "gpt-4o-mini", CostPer1MIn: 0, CostPer1MOut: 0, ContextWindow: 128000, DefaultMaxTokens: 16384, SupportsAttachments: true},
	CopilotGPT41:         {ID: CopilotGPT41, Name: "Copilot GPT-4.1", Provider: ProviderCopilot, APIModel: "gpt-4.1", CostPer1MIn: 0, CostPer1MOut: 0, ContextWindow: 1047000, DefaultMaxTokens: 16384, SupportsAttachments: true},
	CopilotGPT4:          {ID: CopilotGPT4, Name: "Copilot GPT-4", Provider: ProviderCopilot, APIModel: "gpt-4", CostPer1MIn: 0, CostPer1MOut: 0, ContextWindow: 8192, DefaultMaxTokens: 8192},
	CopilotClaude35:      {ID: CopilotClaude35, Name: "Copilot Claude 3.5 Sonnet", Provider: ProviderCopilot, APIModel: "claude-3-5-sonnet-20241022", CostPer1MIn: 0, CostPer1MOut: 0, ContextWindow: 200000, DefaultMaxTokens: 8192, SupportsAttachments: true},
	CopilotClaude37:      {ID: CopilotClaude37, Name: "Copilot Claude 3.7 Sonnet", Provider: ProviderCopilot, APIModel: "claude-3-7-sonnet-20250219", CostPer1MIn: 0, CostPer1MOut: 0, ContextWindow: 200000, DefaultMaxTokens: 8192, CanReason: true, SupportsAttachments: true},
	CopilotClaude4:       {ID: CopilotClaude4, Name: "Copilot Claude 4 Sonnet", Provider: ProviderCopilot, APIModel: "claude-sonnet-4-20250514", CostPer1MIn: 0, CostPer1MOut: 0, ContextWindow: 200000, DefaultMaxTokens: 8192, CanReason: true, SupportsAttachments: true},
	CopilotO1:            {ID: CopilotO1, Name: "Copilot o1", Provider: ProviderCopilot, APIModel: "o1", CostPer1MIn: 0, CostPer1MOut: 0, ContextWindow: 200000, DefaultMaxTokens: 100000, CanReason: true, SupportsAttachments: true},
	CopilotO3Mini:        {ID: CopilotO3Mini, Name: "Copilot o3-mini", Provider: ProviderCopilot, APIModel: "o3-mini", CostPer1MIn: 0, CostPer1MOut: 0, ContextWindow: 200000, DefaultMaxTokens: 100000, CanReason: true, SupportsAttachments: true},
	CopilotO4Mini:        {ID: CopilotO4Mini, Name: "Copilot o4-mini", Provider: ProviderCopilot, APIModel: "o4-mini", CostPer1MIn: 0, CostPer1MOut: 0, ContextWindow: 200000, DefaultMaxTokens: 100000, CanReason: true, SupportsAttachments: true},
	CopilotGemini25:      {ID: CopilotGemini25, Name: "Copilot Gemini 2.5 Pro", Provider: ProviderCopilot, APIModel: "gemini-2.5-pro", CostPer1MIn: 0, CostPer1MOut: 0, ContextWindow: 1048576, DefaultMaxTokens: 8192, SupportsAttachments: true},
	CopilotClaude37Thought: {ID: CopilotClaude37Thought, Name: "Copilot Claude 3.7 Sonnet (Thought)", Provider: ProviderCopilot, APIModel: "claude-3-7-sonnet-20250219", CostPer1MIn: 0, CostPer1MOut: 0, ContextWindow: 200000, DefaultMaxTokens: 8192, CanReason: true, SupportsAttachments: true},
}

// Stub maps for removed providers
var GeminiModels = map[ModelID]Model{}
var VertexAIGeminiModels = map[ModelID]Model{}

// SupportedModels aggregates all models from all providers.
var SupportedModels = map[ModelID]Model{}

func init() {
	maps.Copy(SupportedModels, AnthropicModels)
	maps.Copy(SupportedModels, OpenAIModels)
	maps.Copy(SupportedModels, GroqModels)
	maps.Copy(SupportedModels, AzureModels)
	maps.Copy(SupportedModels, OpenRouterModels)
	maps.Copy(SupportedModels, XAIModels)
	maps.Copy(SupportedModels, CopilotModels)
}

// GetProviderModels returns all models for a given provider.
func GetProviderModels(provider ModelProvider) []Model {
	var result []Model
	for _, m := range SupportedModels {
		if m.Provider == provider {
			result = append(result, m)
		}
	}
	return result
}

// GetModel looks up a model by ID.
func GetModel(id ModelID) (Model, bool) {
	m, ok := SupportedModels[id]
	return m, ok
}

// GetProviderInfo returns a display name for a provider.
func GetProviderInfo(p ModelProvider) string {
	switch p {
	case ProviderAnthropic:
		return "Anthropic"
	case ProviderOpenAI:
		return "OpenAI"
	case ProviderAzure:
		return "Azure"
	case ProviderCopilot:
		return "GitHub Copilot"
	case ProviderGROQ:
		return "Groq"
	case ProviderOpenRouter:
		return "OpenRouter"
	case ProviderXAI:
		return "xAI"
	case ProviderLocal:
		return "Local"
	case ProviderBedrock:
		return "AWS Bedrock"
	case ProviderGemini:
		return "Google Gemini"
	case ProviderVertexAI:
		return "Vertex AI"
	default:
		return string(p)
	}
}

// Handler is the exported module entry point (yanxi-single convention).
var Handler = handler

func handler(d map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"result": "models module loaded"}
}

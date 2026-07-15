// Package config manages application configuration from various sources.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// AgentName identifies a specific agent role.
type AgentName string

const (
	AgentCoder      AgentName = "coder"
	AgentSummarizer AgentName = "summarizer"
	AgentTask       AgentName = "task"
	AgentTitle      AgentName = "title"
)

// Agent defines configuration for different LLM models and their token limits.
type Agent struct {
	Model           string `json:"model"`
	MaxTokens       int64  `json:"maxTokens"`
	ReasoningEffort string `json:"reasoningEffort"`
}

// Provider defines configuration for an LLM provider.
type Provider struct {
	APIKey   string `json:"apiKey"`
	Disabled bool   `json:"disabled"`
}

// MCPServer defines the configuration for an MCP server.
type MCPServer struct {
	Command string            `json:"command"`
	Env     []string          `json:"env"`
	Args    []string          `json:"args"`
	Type    string            `json:"type"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

// LSPConfig defines configuration for Language Server Protocol integration.
type LSPConfig struct {
	Disabled bool        `json:"enabled"`
	Command  string      `json:"command"`
	Args     []string    `json:"args"`
	Options  interface{} `json:"options"`
}

// TUIConfig defines the configuration for the Terminal User Interface.
type TUIConfig struct {
	Theme string `json:"theme,omitempty"`
}

// ShellConfig defines the configuration for the shell used by the bash tool.
type ShellConfig struct {
	Path string   `json:"path,omitempty"`
	Args []string `json:"args,omitempty"`
}

// Config is the main configuration structure for the application.
type Config struct {
	Data         Data                     `json:"data"`
	WorkingDir   string                   `json:"wd,omitempty"`
	MCPServers   map[string]MCPServer     `json:"mcpServers,omitempty"`
	Providers    map[string]Provider      `json:"providers,omitempty"`
	LSP          map[string]LSPConfig     `json:"lsp,omitempty"`
	Agents       map[AgentName]Agent      `json:"agents,omitempty"`
	Debug        bool                     `json:"debug,omitempty"`
	DebugLSP     bool                     `json:"debugLSP,omitempty"`
	ContextPaths []string                 `json:"contextPaths,omitempty"`
	TUI          TUIConfig                `json:"tui"`
	Shell        ShellConfig              `json:"shell,omitempty"`
	AutoCompact  bool                     `json:"autoCompact,omitempty"`
}

// Data defines storage configuration.
type Data struct {
	Directory string `json:"directory,omitempty"`
}

const (
	appName         = "opencode"
	defaultDataDir  = ".opencode"
	defaultLogLevel = "info"
)

var defaultContextPaths = []string{
	".github/copilot-instructions.md",
	".cursorrules",
	".cursor/rules/",
	"CLAUDE.md",
	"CLAUDE.local.md",
	"opencode.md",
	"opencode.local.md",
	"OpenCode.md",
	"OpenCode.local.md",
	"OPENCODE.md",
	"OPENCODE.local.md",
}

var global *Config

// Load initializes the configuration from environment variables and config files.
func Load(workingDir string, debug bool) (*Config, error) {
	if global != nil {
		return global, nil
	}

	global = &Config{
		WorkingDir:   workingDir,
		MCPServers:   make(map[string]MCPServer),
		Providers:    make(map[string]Provider),
		LSP:          make(map[string]LSPConfig),
		Agents:       make(map[AgentName]Agent),
	}

	configureViper()
	setDefaults(debug)

	if err := readConfig(viper.ReadInConfig()); err != nil {
		// config file not found is ok, defaults apply
	}

	mergeLocalConfig(workingDir)
	setProviderDefaults()

	if err := viper.Unmarshal(global); err != nil {
		return global, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Ensure data directory exists
	dataDir := global.Data.Directory
	if dataDir == "" {
		home, _ := os.UserHomeDir()
		dataDir = filepath.Join(home, defaultDataDir)
		global.Data.Directory = dataDir
	}
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return global, fmt.Errorf("create data dir: %w", err)
	}

	if global.Agents == nil {
		global.Agents = make(map[AgentName]Agent)
	}
	// Title agent gets fixed max tokens
	global.Agents[AgentTitle] = Agent{
		Model:     global.Agents[AgentTitle].Model,
		MaxTokens: 512,
	}

	_ = defaultContextPaths
	return global, nil
}

// Get returns the global config instance.
func Get() *Config {
	return global
}

// WorkingDirectory returns the project working directory.
func WorkingDirectory() string {
	if global != nil {
		return global.WorkingDir
	}
	return "."
}

func configureViper() {
	viper.SetConfigName("." + appName)
	viper.SetConfigType("json")
	viper.AddConfigPath("$HOME")
	viper.AddConfigPath("$XDG_CONFIG_HOME/" + appName)
	viper.AddConfigPath("$HOME/.config/" + appName)
	viper.SetEnvPrefix(strings.ToUpper(appName))
	viper.AutomaticEnv()
}

func setDefaults(debug bool) {
	viper.SetDefault("data.directory", defaultDataDir)
	viper.SetDefault("contextPaths", defaultContextPaths)
	viper.SetDefault("tui.theme", "opencode")
	viper.SetDefault("autoCompact", true)
	viper.SetDefault("debug", debug)
}

func setProviderDefaults() {
	envKeys := map[string]string{
		"providers.anthropic.apiKey":    "ANTHROPIC_API_KEY",
		"providers.openai.apiKey":       "OPENAI_API_KEY",
		"providers.gemini.apiKey":       "GEMINI_API_KEY",
		"providers.groq.apiKey":         "GROQ_API_KEY",
		"providers.openrouter.apiKey":   "OPENROUTER_API_KEY",
		"providers.xai.apiKey":          "XAI_API_KEY",
		"providers.azure.apiKey":        "AZURE_OPENAI_API_KEY",
		"providers.azure.endpoint":      "AZURE_OPENAI_ENDPOINT",
	}
	for key, env := range envKeys {
		if v := os.Getenv(env); v != "" {
			viper.SetDefault(key, v)
		}
	}
}

func readConfig(err error) error {
	if err == nil {
		return nil
	}
	// Config file not found is ok - use defaults
	if _, ok := err.(viper.ConfigFileNotFoundError); ok {
		return nil
	}
	return err
}

func mergeLocalConfig(workingDir string) {
	localPath := filepath.Join(workingDir, "."+appName+".local.json")
	data, err := os.ReadFile(localPath)
	if err != nil {
		return
	}
	var local map[string]interface{}
	if err := json.Unmarshal(data, &local); err != nil {
		return
	}
	for k, v := range local {
		viper.Set(k, v)
	}
}

// Validate validates the configuration
func Validate() error {
	if global == nil {
		return fmt.Errorf("config not loaded")
	}
	return nil
}

// UpdateAgentModel updates the model for a specific agent role.
func UpdateAgentModel(agent AgentName, modelID string) error {
	if global == nil {
		return fmt.Errorf("config not loaded")
	}
	agentCfg := global.Agents[agent]
	agentCfg.Model = modelID
	global.Agents[agent] = agentCfg
	return Save()
}

// UpdateProviderKey updates the API key for a provider.
func UpdateProviderKey(provider string, key string) error {
	if global == nil {
		return fmt.Errorf("config not loaded")
	}
	p := global.Providers[provider]
	p.APIKey = key
	global.Providers[provider] = p
	return Save()
}

// Save persists the current config to disk.
func Save() error {
	if global == nil {
		return fmt.Errorf("config not loaded")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	cfgPath := filepath.Join(home, ".opencode.json")
	data, err := json.MarshalIndent(global, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(cfgPath, data, 0644)
}

// All returns a safe copy of all config values for API responses.
func (c *Config) All() map[string]interface{} {
	return map[string]interface{}{
		"agents":    c.Agents,
		"debug":     c.Debug,
		"debugLSP":  c.DebugLSP,
		"tui":       c.TUI,
		"shell":     c.Shell,
		"data":      c.Data,
		"providers": c.Providers,
	}
}

// SetAPIKey stores an API key for a provider in viper and saves.
func (c *Config) SetAPIKey(provider, key string) {
	viper.Set("providers."+provider+".apiKey", key)
	// Also update in-memory
	if c.Providers == nil {
		c.Providers = make(map[string]Provider)
	}
	p := c.Providers[provider]
	p.APIKey = key
	c.Providers[provider] = p
	Save()
}

// Handler is the exported module entry point (yanxi-single convention).
var Handler = handler

func handler(d map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"result": "config module loaded"}
}

package ai

import "context"

// ChatConfig selects an AI provider, base URL, model, and API key for a request.
type ChatConfig struct {
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
	BaseURL  string `json:"base_url,omitempty"`
	APIKey   string `json:"api_key,omitempty"`
}

// ModelConfig stores the active provider/model settings persisted in backend/config.local.json.
type ModelConfig struct {
	Provider        string `json:"provider"`
	Model           string `json:"model"`
	BaseURL         string `json:"base_url"`
	UseAIForPhonics bool   `json:"use_ai_for_phonics"`
}

// ProviderPreset describes a supported translation / phonics provider in the UI.
type ProviderPreset struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Kind         string   `json:"kind"` // "mymemory" or "openai_compat"
	BaseURL      string   `json:"base_url"`
	DefaultModel string   `json:"default_model"`
	Models       []string `json:"models"`
	RequiresKey  bool     `json:"requires_key"`
	HasServerKey bool     `json:"has_server_key"`
	MaskedKey    string   `json:"masked_key,omitempty"`
}

// ProviderCatalog describes the backend JSON file (providers.json) holding provider/model presets and defaults.
type ProviderCatalog struct {
	DefaultProvider string           `json:"default_provider"`
	DefaultModel    string           `json:"default_model"`
	Providers       []ProviderPreset `json:"providers"`
}

// SaveKeyRequest stores or removes a provider API key on the backend.
type SaveKeyRequest struct {
	Provider string `json:"provider"`
	APIKey   string `json:"api_key"`
}

// SaveModelRequest adds or updates an available model for a provider in SQLite.
type SaveModelRequest struct {
	Provider   string `json:"provider"`
	Model      string `json:"model"`
	SetDefault bool   `json:"set_default"`
}

// ProvidersResponse is returned by GET /api/providers.
type ProvidersResponse struct {
	DefaultProvider string           `json:"default_provider"`
	DefaultModel    string           `json:"default_model"`
	ActiveConfig    ModelConfig      `json:"active_config"`
	Providers       []ProviderPreset `json:"providers"`
}

// ChatRunner sends a system + user prompt to an OpenAI-compatible chat completions endpoint.
type ChatRunner func(ctx context.Context, cfg ChatConfig, systemPrompt, userPrompt string) (string, error)

// ModelsFetcher fetches available model IDs from an OpenAI-compatible /models endpoint.
type ModelsFetcher func(ctx context.Context, cfg ChatConfig) ([]string, error)

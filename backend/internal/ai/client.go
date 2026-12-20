package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ServerDefaults supplies fallback credentials/defaults from backend storage and environment variables.
type ServerDefaults struct {
	ProvidersFile string
	Provider      string
	Model         string
	BaseURL       string
	APIKey        string
	AMDAPIKey     string
	OpenAIKey     string
	GeminiKey     string
	OpenRouterK   string
	KeyStore      KeyStore
	CatalogStore  CatalogStore
	ModelsFetcher ModelsFetcher
}

// ResolveCatalog loads provider/model presets and defaults from SQLite CatalogStore, falling back to providers.json.
func (d ServerDefaults) ResolveCatalog() ProviderCatalog {
	return d.ResolveCatalogContext(context.Background())
}

// ResolveCatalogContext loads provider/model presets and defaults from SQLite CatalogStore, falling back to providers.json.
func (d ServerDefaults) ResolveCatalogContext(ctx context.Context) ProviderCatalog {
	if d.CatalogStore != nil {
		if cat, err := d.CatalogStore.LoadCatalog(ctx); err == nil && len(cat.Providers) > 0 {
			return cat
		}
	}
	return LoadCatalog(d.ProvidersFile)
}

// BackendModelConfig loads the active model config saved in backend/config.local.json.
func (d ServerDefaults) BackendModelConfig(ctx context.Context) (ModelConfig, bool) {
	if store, ok := d.KeyStore.(ModelConfigStore); ok {
		return store.GetModelConfig(ctx)
	}
	return ModelConfig{}, false
}

// ActiveModelConfig returns the effective default/saved model config from backend JSON and env overrides.
func (d ServerDefaults) ActiveModelConfig(ctx context.Context) (ModelConfig, ProviderCatalog) {
	catalog := d.ResolveCatalogContext(ctx)

	defaultProvider := strings.ToLower(strings.TrimSpace(d.Provider))
	if defaultProvider == "" {
		defaultProvider = catalog.DefaultProvider
	}
	if defaultProvider == "" {
		defaultProvider = "amd"
	}

	preset, hasPreset := FindPresetIn(catalog.Providers, defaultProvider)
	defaultModel := strings.TrimSpace(d.Model)
	if defaultModel == "" && hasPreset {
		if defaultProvider == catalog.DefaultProvider && catalog.DefaultModel != "" {
			defaultModel = catalog.DefaultModel
		} else {
			defaultModel = preset.DefaultModel
		}
	}
	defaultBaseURL := strings.TrimRight(strings.TrimSpace(d.BaseURL), "/")
	if defaultBaseURL == "" && hasPreset {
		defaultBaseURL = preset.BaseURL
	}

	if saved, ok := d.BackendModelConfig(ctx); ok {
		if savedPreset, okPreset := FindPresetIn(catalog.Providers, saved.Provider); okPreset {
			if saved.BaseURL == "" {
				saved.BaseURL = savedPreset.BaseURL
			}
			if saved.Model == "" {
				if saved.Provider == catalog.DefaultProvider && catalog.DefaultModel != "" {
					saved.Model = catalog.DefaultModel
				} else {
					saved.Model = savedPreset.DefaultModel
				}
			}
			return saved, catalog
		}
	}

	return ModelConfig{
		Provider:        defaultProvider,
		Model:           defaultModel,
		BaseURL:         defaultBaseURL,
		UseAIForPhonics: false,
	}, catalog
}

// Resolve merges request-level config with preset, backend KeyStore, and server-side env defaults.
func (d ServerDefaults) Resolve(req ChatConfig) (ChatConfig, ProviderPreset, error) {
	return d.ResolveContext(context.Background(), req)
}

// ResolveContext resolves provider, model, base URL, and backend-stored API key.
func (d ServerDefaults) ResolveContext(ctx context.Context, req ChatConfig) (ChatConfig, ProviderPreset, error) {
	active, catalog := d.ActiveModelConfig(ctx)

	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	if provider == "" {
		provider = active.Provider
	}
	if provider == "" {
		provider = "amd"
	}

	preset, ok := FindPresetIn(catalog.Providers, provider)
	if !ok {
		return ChatConfig{}, ProviderPreset{}, fmt.Errorf("unsupported provider %q", provider)
	}

	baseURL := strings.TrimRight(strings.TrimSpace(req.BaseURL), "/")
	if baseURL == "" {
		if provider == active.Provider && active.BaseURL != "" {
			baseURL = active.BaseURL
		} else if provider == strings.ToLower(strings.TrimSpace(d.Provider)) && strings.TrimSpace(d.BaseURL) != "" {
			baseURL = strings.TrimRight(strings.TrimSpace(d.BaseURL), "/")
		} else {
			baseURL = preset.BaseURL
		}
	}

	model := strings.TrimSpace(req.Model)
	if model == "" {
		if provider == active.Provider && active.Model != "" {
			model = active.Model
		} else if provider == strings.ToLower(strings.TrimSpace(d.Provider)) && strings.TrimSpace(d.Model) != "" {
			model = strings.TrimSpace(d.Model)
		} else if provider == catalog.DefaultProvider && catalog.DefaultModel != "" {
			model = catalog.DefaultModel
		} else {
			model = preset.DefaultModel
		}
	}

	apiKey := d.BackendKeyFor(ctx, provider)
	if apiKey == "" {
		apiKey = strings.TrimSpace(req.APIKey)
	}

	if preset.Kind == "openai_compat" {
		if baseURL == "" {
			return ChatConfig{}, preset, errors.New("base_url is required for this provider")
		}
		if model == "" {
			return ChatConfig{}, preset, errors.New("model is required for this provider")
		}
		if preset.RequiresKey && apiKey == "" {
			return ChatConfig{}, preset, fmt.Errorf("API key is required for %s (save key in Settings)", preset.Name)
		}
	}

	return ChatConfig{
		Provider: preset.ID,
		Model:    model,
		BaseURL:  baseURL,
		APIKey:   apiKey,
	}, preset, nil
}

// BackendKeyFor returns the API key saved in SQLite KeyStore or environment variables.
func (d ServerDefaults) BackendKeyFor(ctx context.Context, provider string) string {
	if d.KeyStore != nil {
		if saved, ok := d.KeyStore.Get(ctx, provider); ok {
			return saved
		}
	}
	return d.ServerKeyFor(provider)
}

// MaskKey masks an API key so only a short prefix/suffix is ever returned to clients.
func MaskKey(key string) string {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return ""
	}
	if len(trimmed) <= 8 {
		return "••••"
	}
	return trimmed[:4] + "••••" + trimmed[len(trimmed)-4:]
}

// ServerKeyFor returns any environment-configured API key for the given provider.
func (d ServerDefaults) ServerKeyFor(provider string) string {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "amd":
		if d.AMDAPIKey != "" {
			return d.AMDAPIKey
		}
	case "openai":
		if d.OpenAIKey != "" {
			return d.OpenAIKey
		}
	case "gemini":
		if d.GeminiKey != "" {
			return d.GeminiKey
		}
	case "openrouter":
		if d.OpenRouterK != "" {
			return d.OpenRouterK
		}
	}
	if strings.EqualFold(strings.TrimSpace(d.Provider), provider) || provider == "custom" {
		return d.APIKey
	}
	return ""
}

// CallChatCompletions posts a chat completion request to any OpenAI-compatible endpoint
// (including AMD Token Lab at https://api.tokenlab.amd.com/v1/chat/completions).
func CallChatCompletions(ctx context.Context, cfg ChatConfig, systemPrompt, userPrompt string) (string, error) {
	endpoint := strings.TrimRight(cfg.BaseURL, "/") + "/chat/completions"

	bodyMap := map[string]any{
		"model": cfg.Model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
		"temperature": 0.2,
	}
	rawBody, err := json.Marshal(bodyMap)
	if err != nil {
		return "", err
	}

	reqCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(rawBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errWrap struct {
			Error struct {
				Message  string `json:"message"`
				Metadata struct {
					Raw string `json:"raw"`
				} `json:"metadata"`
			} `json:"error"`
		}
		if json.Unmarshal(respBytes, &errWrap) == nil && errWrap.Error.Message != "" {
			if raw := strings.TrimSpace(errWrap.Error.Metadata.Raw); raw != "" {
				return "", fmt.Errorf("%s (%d): %s — %s", cfg.Provider, resp.StatusCode, errWrap.Error.Message, raw)
			}
			return "", fmt.Errorf("%s (%d): %s", cfg.Provider, resp.StatusCode, errWrap.Error.Message)
		}
		return "", fmt.Errorf("%s returned status %d", cfg.Provider, resp.StatusCode)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", fmt.Errorf("decode completion response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("completion response contained no choices")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}

// FetchModels queries GET <base_url>/models on an OpenAI-compatible provider and returns available model IDs.
func FetchModels(ctx context.Context, cfg ChatConfig) ([]string, error) {
	endpoint := strings.TrimRight(cfg.BaseURL, "/") + "/models"

	reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errWrap struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(respBytes, &errWrap) == nil && errWrap.Error.Message != "" {
			return nil, fmt.Errorf("%s (%d): %s", cfg.Provider, resp.StatusCode, errWrap.Error.Message)
		}
		return nil, fmt.Errorf("%s returned status %d", cfg.Provider, resp.StatusCode)
	}

	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("decode models response: %w", err)
	}

	seen := make(map[string]bool, len(parsed.Data))
	out := make([]string, 0, len(parsed.Data))
	for _, item := range parsed.Data {
		id := strings.TrimSpace(item.ID)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	if len(out) == 0 {
		return nil, errors.New("provider returned no models")
	}
	return out, nil
}

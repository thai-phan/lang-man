package ai

import (
	"encoding/json"
	"net/http"
	"strings"

	"lang-man/internal/httpx"
)

// Handler exposes GET /api/providers and backend-only config & key management routes.
type Handler struct {
	defaults ServerDefaults
}

func NewHandler(defaults ServerDefaults) *Handler {
	return &Handler{defaults: defaults}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/providers", h.handleListProviders)
	mux.HandleFunc("PUT /api/providers/config", h.handleSaveConfig)
	mux.HandleFunc("POST /api/providers/config", h.handleSaveConfig)
	mux.HandleFunc("POST /api/providers/key", h.handleSaveKey)
	mux.HandleFunc("DELETE /api/providers/key", h.handleDeleteKey)
}

func (h *Handler) handleListProviders(w http.ResponseWriter, r *http.Request) {
	active, catalog := h.defaults.ActiveModelConfig(r.Context())
	presets := make([]ProviderPreset, len(catalog.Providers))
	copy(presets, catalog.Providers)

	for i := range presets {
		key := h.defaults.BackendKeyFor(r.Context(), presets[i].ID)
		presets[i].HasServerKey = key != ""
		presets[i].MaskedKey = MaskKey(key)
	}

	defaultProvider := strings.ToLower(strings.TrimSpace(h.defaults.Provider))
	if defaultProvider == "" {
		defaultProvider = catalog.DefaultProvider
	}
	if defaultProvider == "" {
		defaultProvider = "amd"
	}
	defaultModel := strings.TrimSpace(h.defaults.Model)
	if defaultModel == "" {
		if defaultProvider == catalog.DefaultProvider && catalog.DefaultModel != "" {
			defaultModel = catalog.DefaultModel
		} else if p, ok := FindPresetIn(presets, defaultProvider); ok {
			defaultModel = p.DefaultModel
		}
	}

	httpx.WriteJSON(w, http.StatusOK, ProvidersResponse{
		DefaultProvider: defaultProvider,
		DefaultModel:    defaultModel,
		ActiveConfig:    active,
		Providers:       presets,
	})
}

func (h *Handler) handleSaveConfig(w http.ResponseWriter, r *http.Request) {
	store, ok := h.defaults.KeyStore.(ModelConfigStore)
	if !ok || store == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "config store is not configured")
		return
	}

	var req ModelConfig
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	catalog := h.defaults.ResolveCatalog()
	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	if provider == "" {
		provider = catalog.DefaultProvider
	}
	preset, okPreset := FindPresetIn(catalog.Providers, provider)
	if !okPreset {
		httpx.WriteError(w, http.StatusBadRequest, "unknown provider")
		return
	}

	model := strings.TrimSpace(req.Model)
	if model == "" && preset.ID != "custom" {
		model = preset.DefaultModel
	}
	baseURL := strings.TrimRight(strings.TrimSpace(req.BaseURL), "/")
	if baseURL == "" && preset.ID != "custom" {
		baseURL = preset.BaseURL
	}

	saved := ModelConfig{
		Provider:        preset.ID,
		Model:           model,
		BaseURL:         baseURL,
		UseAIForPhonics: req.UseAIForPhonics,
	}
	if err := store.SetModelConfig(r.Context(), saved); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to save model config")
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"active_config": saved,
	})
}

func (h *Handler) handleSaveKey(w http.ResponseWriter, r *http.Request) {
	if h.defaults.KeyStore == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "key store is not configured")
		return
	}

	var req SaveKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	catalog := h.defaults.ResolveCatalog()
	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	if _, ok := FindPresetIn(catalog.Providers, provider); !ok {
		httpx.WriteError(w, http.StatusBadRequest, "unknown provider")
		return
	}

	apiKey := strings.TrimSpace(req.APIKey)
	if apiKey == "" {
		httpx.WriteError(w, http.StatusBadRequest, "api_key is required")
		return
	}

	if err := h.defaults.KeyStore.Set(r.Context(), provider, apiKey); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to store api key")
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"provider":       provider,
		"has_server_key": true,
		"masked_key":     MaskKey(apiKey),
	})
}

func (h *Handler) handleDeleteKey(w http.ResponseWriter, r *http.Request) {
	if h.defaults.KeyStore == nil {
		httpx.WriteError(w, http.StatusServiceUnavailable, "key store is not configured")
		return
	}

	catalog := h.defaults.ResolveCatalog()
	provider := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("provider")))
	if _, ok := FindPresetIn(catalog.Providers, provider); !ok {
		httpx.WriteError(w, http.StatusBadRequest, "unknown provider")
		return
	}

	if err := h.defaults.KeyStore.Delete(r.Context(), provider); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to delete api key")
		return
	}

	envKey := h.defaults.ServerKeyFor(provider)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"provider":       provider,
		"has_server_key": envKey != "",
		"masked_key":     MaskKey(envKey),
	})
}

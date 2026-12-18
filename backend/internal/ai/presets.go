package ai

import (
	"encoding/json"
	"os"
	"strings"
)

func fallbackCatalog() ProviderCatalog {
	return ProviderCatalog{
		DefaultProvider: "amd",
		DefaultModel:    "DeepSeek-V4-Flash",
		Providers: []ProviderPreset{
			{
				ID:           "mymemory",
				Name:         "MyMemory (Free, No Key)",
				Kind:         "mymemory",
				BaseURL:      "https://api.mymemory.translated.net",
				DefaultModel: "mymemory-en-vi",
				Models:       []string{"mymemory-en-vi"},
				RequiresKey:  false,
			},
			{
				ID:           "amd",
				Name:         "AMD Token Lab",
				Kind:         "openai_compat",
				BaseURL:      "https://api.tokenlab.amd.com/v1",
				DefaultModel: "DeepSeek-V4-Flash",
				Models:       []string{"DeepSeek-V4-Flash", "Clef"},
				RequiresKey:  true,
			},
		},
	}
}

func normalizeCatalog(cat ProviderCatalog) ProviderCatalog {
	for i := range cat.Providers {
		cat.Providers[i].ID = strings.ToLower(strings.TrimSpace(cat.Providers[i].ID))
		cat.Providers[i].BaseURL = strings.TrimRight(strings.TrimSpace(cat.Providers[i].BaseURL), "/")
		cat.Providers[i].DefaultModel = strings.TrimSpace(cat.Providers[i].DefaultModel)
		if cat.Providers[i].Models == nil {
			cat.Providers[i].Models = []string{}
		}
	}
	cat.DefaultProvider = strings.ToLower(strings.TrimSpace(cat.DefaultProvider))
	cat.DefaultModel = strings.TrimSpace(cat.DefaultModel)
	if cat.DefaultProvider == "" && len(cat.Providers) > 0 {
		cat.DefaultProvider = cat.Providers[0].ID
	}
	if cat.DefaultModel == "" {
		if p, ok := FindPresetIn(cat.Providers, cat.DefaultProvider); ok {
			cat.DefaultModel = p.DefaultModel
		}
	}
	return cat
}

// LoadCatalog reads the provider and model catalog from a backend JSON file (re-read on call so manual edits apply immediately).
func LoadCatalog(path string) ProviderCatalog {
	candidates := make([]string, 0, 5)
	if trimmed := strings.TrimSpace(path); trimmed != "" {
		candidates = append(candidates, trimmed)
	}
	candidates = append(candidates, "providers.json", "../providers.json", "../../providers.json", "backend/providers.json")

	for _, candidate := range candidates {
		raw, err := os.ReadFile(candidate)
		if err != nil {
			continue
		}
		var parsed ProviderCatalog
		if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Providers) == 0 {
			continue
		}
		return normalizeCatalog(parsed)
	}

	return normalizeCatalog(fallbackCatalog())
}

// DefaultPresets returns the configured provider catalog loaded from backend JSON.
func DefaultPresets() []ProviderPreset {
	return LoadCatalog("").Providers
}

// FindPresetIn looks up a provider preset by id inside the provided slice.
func FindPresetIn(presets []ProviderPreset, id string) (ProviderPreset, bool) {
	norm := strings.ToLower(strings.TrimSpace(id))
	for _, p := range presets {
		if strings.EqualFold(p.ID, norm) {
			return p, true
		}
	}
	return ProviderPreset{}, false
}

// FindPreset looks up a provider preset by id from the configured backend JSON catalog.
func FindPreset(id string) (ProviderPreset, bool) {
	return FindPresetIn(DefaultPresets(), id)
}

package config

import (
	"os"
	"path/filepath"

	"lang-man/internal/ai"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Port       string
	DBPath     string
	StaticDir  string
	KeysFile   string
	AIDefaults ai.ServerDefaults
}

// Load reads configuration from the environment with sensible defaults.
func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = filepath.Join("data", "langman.db")
	}

	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		staticDir = filepath.Join("..", "frontend", "dist")
	}

	keysFile := os.Getenv("AI_CONFIG_FILE")
	if keysFile == "" {
		keysFile = "config.local.json"
	}

	providersFile := os.Getenv("AI_PROVIDERS_FILE")
	if providersFile == "" {
		providersFile = "providers.json"
	}

	return Config{
		Port:      port,
		DBPath:    dbPath,
		StaticDir: staticDir,
		KeysFile:  keysFile,
		AIDefaults: ai.ServerDefaults{
			ProvidersFile: providersFile,
			Provider:      os.Getenv("AI_PROVIDER"),
			Model:         os.Getenv("AI_MODEL"),
			BaseURL:       os.Getenv("AI_BASE_URL"),
			APIKey:        os.Getenv("AI_API_KEY"),
			AMDAPIKey:     os.Getenv("AMD_API_KEY"),
			OpenAIKey:     os.Getenv("OPENAI_API_KEY"),
			GeminiKey:     os.Getenv("GEMINI_API_KEY"),
			OpenRouterK:   os.Getenv("OPENROUTER_API_KEY"),
		},
	}
}

// Addr returns the listen address for the HTTP server.
func (c Config) Addr() string {
	return ":" + c.Port
}

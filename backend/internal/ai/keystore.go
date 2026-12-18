package ai

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// KeyStore persists provider API keys on the backend.
type KeyStore interface {
	Get(ctx context.Context, provider string) (string, bool)
	Set(ctx context.Context, provider, apiKey string) error
	Delete(ctx context.Context, provider string) error
}

// ModelConfigStore persists active AI/model selection on the backend JSON config file.
type ModelConfigStore interface {
	GetModelConfig(ctx context.Context) (ModelConfig, bool)
	SetModelConfig(ctx context.Context, cfg ModelConfig) error
}

type fileKeyConfig struct {
	Active *ModelConfig      `json:"active,omitempty"`
	Keys   map[string]string `json:"keys"`
}

type fileKeyStore struct {
	mu   sync.RWMutex
	path string
}

// NewFileKeyStore stores provider API keys and active model config in a local backend JSON config file (mode 0600).
// Reading from disk on Get allows manual edits to the config file to take effect immediately.
func NewFileKeyStore(filePath string) *fileKeyStore {
	return &fileKeyStore{path: filePath}
}

func (s *fileKeyStore) readLocked() (fileKeyConfig, error) {
	cfg := fileKeyConfig{Keys: make(map[string]string)}
	if s == nil || strings.TrimSpace(s.path) == "" {
		return cfg, nil
	}
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return cfg, nil
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return fileKeyConfig{Keys: make(map[string]string)}, err
	}
	if cfg.Keys == nil {
		cfg.Keys = make(map[string]string)
	}
	return cfg, nil
}

func (s *fileKeyStore) writeLocked(cfg fileKeyConfig) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(s.path, data, 0o600)
}

func (s *fileKeyStore) Get(_ context.Context, provider string) (string, bool) {
	if s == nil || strings.TrimSpace(s.path) == "" {
		return "", false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	cfg, err := s.readLocked()
	if err != nil {
		return "", false
	}
	key := strings.TrimSpace(cfg.Keys[strings.ToLower(strings.TrimSpace(provider))])
	if key == "" {
		return "", false
	}
	return key, true
}

func (s *fileKeyStore) Set(_ context.Context, provider, apiKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cfg, err := s.readLocked()
	if err != nil {
		cfg = fileKeyConfig{Keys: make(map[string]string)}
	}
	cfg.Keys[strings.ToLower(strings.TrimSpace(provider))] = strings.TrimSpace(apiKey)
	return s.writeLocked(cfg)
}

func (s *fileKeyStore) Delete(_ context.Context, provider string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cfg, err := s.readLocked()
	if err != nil {
		return err
	}
	delete(cfg.Keys, strings.ToLower(strings.TrimSpace(provider)))
	return s.writeLocked(cfg)
}

func (s *fileKeyStore) GetModelConfig(_ context.Context) (ModelConfig, bool) {
	if s == nil || strings.TrimSpace(s.path) == "" {
		return ModelConfig{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	cfg, err := s.readLocked()
	if err != nil || cfg.Active == nil || strings.TrimSpace(cfg.Active.Provider) == "" {
		return ModelConfig{}, false
	}
	out := *cfg.Active
	out.Provider = strings.ToLower(strings.TrimSpace(out.Provider))
	out.Model = strings.TrimSpace(out.Model)
	out.BaseURL = strings.TrimRight(strings.TrimSpace(out.BaseURL), "/")
	return out, true
}

func (s *fileKeyStore) SetModelConfig(_ context.Context, active ModelConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cfg, err := s.readLocked()
	if err != nil {
		cfg = fileKeyConfig{Keys: make(map[string]string)}
	}
	normalized := ModelConfig{
		Provider:        strings.ToLower(strings.TrimSpace(active.Provider)),
		Model:           strings.TrimSpace(active.Model),
		BaseURL:         strings.TrimRight(strings.TrimSpace(active.BaseURL), "/"),
		UseAIForPhonics: active.UseAIForPhonics,
	}
	cfg.Active = &normalized
	return s.writeLocked(cfg)
}

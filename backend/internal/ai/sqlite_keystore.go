package ai

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

type sqliteKeyStore struct {
	db               *sql.DB
	modelConfigStore ModelConfigStore
}

// NewSQLiteKeyStore persists API keys in SQLite and delegates model config storage.
func NewSQLiteKeyStore(db *sql.DB, modelConfigStore ModelConfigStore) *sqliteKeyStore {
	return &sqliteKeyStore{db: db, modelConfigStore: modelConfigStore}
}

func (s *sqliteKeyStore) Get(ctx context.Context, provider string) (string, bool) {
	if s == nil || s.db == nil {
		return "", false
	}

	var apiKey string
	err := s.db.QueryRowContext(
		ctx,
		`SELECT api_key FROM ai_provider_keys WHERE provider_id = ?`,
		normalizeProvider(provider),
	).Scan(&apiKey)
	if err != nil || strings.TrimSpace(apiKey) == "" {
		return "", false
	}
	return apiKey, true
}

func (s *sqliteKeyStore) Set(ctx context.Context, provider, apiKey string) error {
	if s == nil || s.db == nil {
		return errors.New("key db is not configured")
	}
	provider = normalizeProvider(provider)
	apiKey = strings.TrimSpace(apiKey)
	if provider == "" || apiKey == "" {
		return errors.New("provider and api key are required")
	}

	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO ai_provider_keys (provider_id, api_key, updated_at)
		 VALUES (?, ?, CURRENT_TIMESTAMP)
		 ON CONFLICT(provider_id) DO UPDATE SET
		   api_key = excluded.api_key,
		   updated_at = CURRENT_TIMESTAMP`,
		provider, apiKey,
	)
	return err
}

func (s *sqliteKeyStore) Delete(ctx context.Context, provider string) error {
	if s == nil || s.db == nil {
		return errors.New("key db is not configured")
	}
	_, err := s.db.ExecContext(
		ctx,
		`DELETE FROM ai_provider_keys WHERE provider_id = ?`,
		normalizeProvider(provider),
	)
	return err
}

func (s *sqliteKeyStore) GetModelConfig(ctx context.Context) (ModelConfig, bool) {
	if s == nil || s.modelConfigStore == nil {
		return ModelConfig{}, false
	}
	return s.modelConfigStore.GetModelConfig(ctx)
}

func (s *sqliteKeyStore) SetModelConfig(ctx context.Context, cfg ModelConfig) error {
	if s == nil || s.modelConfigStore == nil {
		return errors.New("model config store is not configured")
	}
	return s.modelConfigStore.SetModelConfig(ctx, cfg)
}

// MigrateLegacyKeys moves keys from the former JSON store into SQLite.
func (s *sqliteKeyStore) MigrateLegacyKeys(ctx context.Context, legacy *fileKeyStore) error {
	if legacy == nil {
		return nil
	}
	if s == nil || s.db == nil {
		return errors.New("key db is not configured")
	}

	legacy.mu.Lock()
	defer legacy.mu.Unlock()

	cfg, err := legacy.readLocked()
	if err != nil {
		return err
	}
	if len(cfg.Keys) == 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for provider, apiKey := range cfg.Keys {
		provider = normalizeProvider(provider)
		apiKey = strings.TrimSpace(apiKey)
		if provider == "" || apiKey == "" {
			continue
		}
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO ai_provider_keys (provider_id, api_key, updated_at)
			 VALUES (?, ?, CURRENT_TIMESTAMP)
			 ON CONFLICT(provider_id) DO NOTHING`,
			provider, apiKey,
		); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	cfg.Keys = make(map[string]string)
	return legacy.writeLocked(cfg)
}

func normalizeProvider(provider string) string {
	return strings.ToLower(strings.TrimSpace(provider))
}

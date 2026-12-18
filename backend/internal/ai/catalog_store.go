package ai

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// CatalogStore persists available providers and models in SQLite (excluding API keys).
type CatalogStore interface {
	LoadCatalog(ctx context.Context) (ProviderCatalog, error)
	SyncDefaults(ctx context.Context, cat ProviderCatalog) error
	SaveModel(ctx context.Context, providerID, modelID string, setDefault bool) error
	DeleteModel(ctx context.Context, providerID, modelID string) error
	ReplaceProviderModels(ctx context.Context, providerID string, models []string) error
}

type sqliteCatalogStore struct {
	db *sql.DB
}

// NewSQLiteCatalogStore creates a SQLite-backed store for available AI providers and models.
func NewSQLiteCatalogStore(db *sql.DB) CatalogStore {
	return &sqliteCatalogStore{db: db}
}

func (s *sqliteCatalogStore) SyncDefaults(ctx context.Context, cat ProviderCatalog) error {
	if s == nil || s.db == nil {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var existingDefaultCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM ai_providers WHERE is_default = 1`).Scan(&existingDefaultCount); err != nil {
		return err
	}

	for pIdx, p := range cat.Providers {
		pid := strings.ToLower(strings.TrimSpace(p.ID))
		if pid == "" {
			continue
		}
		isDefProvider := 0
		if existingDefaultCount == 0 && strings.EqualFold(pid, cat.DefaultProvider) {
			isDefProvider = 1
		}
		reqKey := 0
		if p.RequiresKey {
			reqKey = 1
		}
		if _, err := tx.ExecContext(
			ctx,
			`INSERT OR IGNORE INTO ai_providers (id, name, kind, base_url, default_model, requires_key, is_default, sort_order)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			pid, p.Name, p.Kind, strings.TrimRight(p.BaseURL, "/"), p.DefaultModel, reqKey, isDefProvider, pIdx,
		); err != nil {
			return err
		}

		for mIdx, m := range p.Models {
			mid := strings.TrimSpace(m)
			if mid == "" {
				continue
			}
			isDefModel := 0
			if strings.EqualFold(mid, p.DefaultModel) {
				isDefModel = 1
			}
			if _, err := tx.ExecContext(
				ctx,
				`INSERT OR IGNORE INTO ai_models (provider_id, model_id, is_default, is_available, sort_order)
				 VALUES (?, ?, ?, 1, ?)`,
				pid, mid, isDefModel, mIdx,
			); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

func (s *sqliteCatalogStore) LoadCatalog(ctx context.Context) (ProviderCatalog, error) {
	if s == nil || s.db == nil {
		return ProviderCatalog{}, errors.New("catalog db is nil")
	}

	rows, err := s.db.QueryContext(
		ctx,
		`SELECT id, name, kind, base_url, default_model, requires_key, is_default
		 FROM ai_providers
		 ORDER BY sort_order ASC, id ASC`,
	)
	if err != nil {
		return ProviderCatalog{}, err
	}
	defer rows.Close()

	var cat ProviderCatalog
	indexByID := make(map[string]int)

	for rows.Next() {
		var p ProviderPreset
		var reqKey, isDef int
		if err := rows.Scan(&p.ID, &p.Name, &p.Kind, &p.BaseURL, &p.DefaultModel, &reqKey, &isDef); err != nil {
			return ProviderCatalog{}, err
		}
		p.RequiresKey = reqKey == 1
		p.Models = []string{}
		if isDef == 1 {
			cat.DefaultProvider = p.ID
			cat.DefaultModel = p.DefaultModel
		}
		indexByID[p.ID] = len(cat.Providers)
		cat.Providers = append(cat.Providers, p)
	}
	if err := rows.Err(); err != nil {
		return ProviderCatalog{}, err
	}
	if len(cat.Providers) == 0 {
		return ProviderCatalog{}, errors.New("no providers in database")
	}

	mRows, err := s.db.QueryContext(
		ctx,
		`SELECT provider_id, model_id, is_default
		 FROM ai_models
		 WHERE is_available = 1
		 ORDER BY sort_order ASC, created_at ASC, model_id ASC`,
	)
	if err != nil {
		return ProviderCatalog{}, err
	}
	defer mRows.Close()

	for mRows.Next() {
		var pid, mid string
		var isDef int
		if err := mRows.Scan(&pid, &mid, &isDef); err != nil {
			return ProviderCatalog{}, err
		}
		idx, ok := indexByID[pid]
		if !ok {
			continue
		}
		cat.Providers[idx].Models = append(cat.Providers[idx].Models, mid)
		if isDef == 1 && cat.Providers[idx].DefaultModel == "" {
			cat.Providers[idx].DefaultModel = mid
		}
	}
	if err := mRows.Err(); err != nil {
		return ProviderCatalog{}, err
	}

	return normalizeCatalog(cat), nil
}

func (s *sqliteCatalogStore) SaveModel(ctx context.Context, providerID, modelID string, setDefault bool) error {
	pid := strings.ToLower(strings.TrimSpace(providerID))
	mid := strings.TrimSpace(modelID)
	if pid == "" || mid == "" {
		return errors.New("provider and model are required")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM ai_providers WHERE id = ?`, pid).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return fmt.Errorf("unknown provider %q", pid)
	}

	var maxOrder int
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(sort_order), -1) FROM ai_models WHERE provider_id = ?`, pid).Scan(&maxOrder)

	if setDefault {
		if _, err := tx.ExecContext(ctx, `UPDATE ai_models SET is_default = 0 WHERE provider_id = ?`, pid); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE ai_providers SET default_model = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, mid, pid); err != nil {
			return err
		}
	}

	isDef := 0
	if setDefault {
		isDef = 1
	}
	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO ai_models (provider_id, model_id, is_default, is_available, sort_order)
		 VALUES (?, ?, ?, 1, ?)
		 ON CONFLICT(provider_id, model_id) DO UPDATE SET
		   is_available = 1,
		   is_default = CASE WHEN excluded.is_default = 1 THEN 1 ELSE ai_models.is_default END`,
		pid, mid, isDef, maxOrder+1,
	); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *sqliteCatalogStore) DeleteModel(ctx context.Context, providerID, modelID string) error {
	pid := strings.ToLower(strings.TrimSpace(providerID))
	mid := strings.TrimSpace(modelID)
	if pid == "" || mid == "" {
		return errors.New("provider and model are required")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM ai_models WHERE provider_id = ? AND model_id = ?`, pid, mid); err != nil {
		return err
	}

	var curDefault string
	if err := tx.QueryRowContext(ctx, `SELECT default_model FROM ai_providers WHERE id = ?`, pid).Scan(&curDefault); err == nil && curDefault == mid {
		var nextDefault string
		_ = tx.QueryRowContext(
			ctx,
			`SELECT model_id FROM ai_models WHERE provider_id = ? AND is_available = 1 ORDER BY sort_order ASC, model_id ASC LIMIT 1`,
			pid,
		).Scan(&nextDefault)
		if _, err := tx.ExecContext(
			ctx,
			`UPDATE ai_providers SET default_model = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			nextDefault, pid,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *sqliteCatalogStore) ReplaceProviderModels(ctx context.Context, providerID string, models []string) error {
	pid := strings.ToLower(strings.TrimSpace(providerID))
	if pid == "" {
		return errors.New("provider is required")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var curDefault string
	if err := tx.QueryRowContext(ctx, `SELECT default_model FROM ai_providers WHERE id = ?`, pid).Scan(&curDefault); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("unknown provider %q", pid)
		}
		return err
	}

	seen := make(map[string]bool, len(models))
	cleanModels := make([]string, 0, len(models))
	hasDefault := false
	for _, m := range models {
		mid := strings.TrimSpace(m)
		if mid == "" || seen[mid] {
			continue
		}
		seen[mid] = true
		if mid == curDefault {
			hasDefault = true
		}
		cleanModels = append(cleanModels, mid)
	}
	if len(cleanModels) == 0 {
		return errors.New("at least one model is required")
	}

	nextDefault := curDefault
	if !hasDefault {
		nextDefault = cleanModels[0]
		if _, err := tx.ExecContext(
			ctx,
			`UPDATE ai_providers SET default_model = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
			nextDefault, pid,
		); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM ai_models WHERE provider_id = ?`, pid); err != nil {
		return err
	}

	for i, mid := range cleanModels {
		isDef := 0
		if mid == nextDefault {
			isDef = 1
		}
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO ai_models (provider_id, model_id, is_default, is_available, sort_order)
			 VALUES (?, ?, ?, 1, ?)`,
			pid, mid, isDef, i,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

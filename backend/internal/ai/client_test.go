package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"lang-man/internal/db"
)

func TestFileKeyStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.local.json")
	store := NewFileKeyStore(path)
	ctx := context.Background()

	if _, ok := store.Get(ctx, "amd"); ok {
		t.Fatal("expected empty store initially")
	}
	if err := store.Set(ctx, "amd", "secret-123"); err != nil {
		t.Fatalf("set key: %v", err)
	}
	if err := store.SetModelConfig(ctx, ModelConfig{
		Provider:        "amd",
		Model:           "Clef",
		BaseURL:         "https://api.tokenlab.amd.com/v1",
		UseAIForPhonics: true,
	}); err != nil {
		t.Fatalf("set model config: %v", err)
	}

	got, ok := store.Get(ctx, "amd")
	if !ok || got != "secret-123" {
		t.Fatalf("expected secret-123 preserved, got %q (ok=%v)", got, ok)
	}
	mc, okMC := store.GetModelConfig(ctx)
	if !okMC || mc.Provider != "amd" || mc.Model != "Clef" || !mc.UseAIForPhonics {
		t.Fatalf("unexpected model config: %+v (ok=%v)", mc, okMC)
	}

	if err := store.Delete(ctx, "amd"); err != nil {
		t.Fatalf("delete key: %v", err)
	}
	if _, ok := store.Get(ctx, "amd"); ok {
		t.Fatal("expected key to be deleted")
	}
	if mc2, ok2 := store.GetModelConfig(ctx); !ok2 || mc2.Model != "Clef" {
		t.Fatalf("expected model config preserved after key delete, got %+v (ok=%v)", mc2, ok2)
	}
}

func TestSQLiteKeyStoreAndLegacyMigration(t *testing.T) {
	ctx := context.Background()
	configPath := filepath.Join(t.TempDir(), "config.local.json")
	legacy := NewFileKeyStore(configPath)
	if err := legacy.Set(ctx, " OpenAI ", " legacy-secret "); err != nil {
		t.Fatalf("set legacy key: %v", err)
	}
	if err := legacy.SetModelConfig(ctx, ModelConfig{Provider: "openai", Model: "gpt-test"}); err != nil {
		t.Fatalf("set model config: %v", err)
	}

	conn, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	defer conn.Close()

	store := NewSQLiteKeyStore(conn, legacy)
	if err := store.MigrateLegacyKeys(ctx, legacy); err != nil {
		t.Fatalf("migrate legacy keys: %v", err)
	}
	if got, ok := store.Get(ctx, "OPENAI"); !ok || got != "legacy-secret" {
		t.Fatalf("expected migrated key, got %q (ok=%v)", got, ok)
	}
	if _, ok := legacy.Get(ctx, "openai"); ok {
		t.Fatal("expected legacy key to be removed from JSON config")
	}
	if cfg, ok := store.GetModelConfig(ctx); !ok || cfg.Model != "gpt-test" {
		t.Fatalf("expected model config preserved, got %+v (ok=%v)", cfg, ok)
	}

	if err := store.Set(ctx, "openai", "new-secret"); err != nil {
		t.Fatalf("replace key: %v", err)
	}
	if got, ok := store.Get(ctx, "OpenAI"); !ok || got != "new-secret" {
		t.Fatalf("expected replacement key, got %q (ok=%v)", got, ok)
	}
	if err := store.Delete(ctx, "OPENAI"); err != nil {
		t.Fatalf("delete key: %v", err)
	}
	if _, ok := store.Get(ctx, "openai"); ok {
		t.Fatal("expected key to be deleted")
	}
}

func TestLoadCatalogFromJSON(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "providers.json")
	raw := `{
  "default_provider": "amd",
  "default_model": "DeepSeek-V4-Flash",
  "providers": [
    {
      "id": "amd",
      "name": "AMD Token Lab",
      "kind": "openai_compat",
      "base_url": "https://api.tokenlab.amd.com/v1",
      "default_model": "DeepSeek-V4-Flash",
      "models": ["DeepSeek-V4-Flash", "Clef"],
      "requires_key": true
    }
  ]
}`
	if err := os.WriteFile(tmp, []byte(raw), 0o600); err != nil {
		t.Fatalf("write temp providers.json: %v", err)
	}
	cat := LoadCatalog(tmp)
	if cat.DefaultProvider != "amd" || cat.DefaultModel != "DeepSeek-V4-Flash" {
		t.Fatalf("unexpected catalog defaults: %+v", cat)
	}
	if len(cat.Providers) != 1 || len(cat.Providers[0].Models) != 2 || cat.Providers[0].Models[1] != "Clef" {
		t.Fatalf("unexpected catalog providers: %+v", cat.Providers)
	}
}

func TestResolveAndCallChatCompletions(t *testing.T) {
	var gotAuth, gotModel string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		var body struct {
			Model string `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotModel = body.Model

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Xin chào từ Token Lab!"}}]}`))
	}))
	defer srv.Close()

	defaults := ServerDefaults{AMDAPIKey: "test-amd-secret"}
	cfg, preset, err := defaults.Resolve(ChatConfig{
		Provider: "amd",
		Model:    "DeepSeek-V4-Flash",
		BaseURL:  srv.URL,
	})
	if err != nil {
		t.Fatalf("unexpected resolve error: %v", err)
	}
	if preset.ID != "amd" {
		t.Fatalf("expected amd preset, got %s", preset.ID)
	}

	reply, err := CallChatCompletions(context.Background(), cfg, "sys", "Hello from Token Lab!")
	if err != nil {
		t.Fatalf("unexpected call error: %v", err)
	}
	if gotAuth != "Bearer test-amd-secret" {
		t.Fatalf("expected Bearer auth header, got %q", gotAuth)
	}
	if gotModel != "DeepSeek-V4-Flash" {
		t.Fatalf("expected model DeepSeek-V4-Flash, got %q", gotModel)
	}
	if reply != "Xin chào từ Token Lab!" {
		t.Fatalf("unexpected reply: %q", reply)
	}
}

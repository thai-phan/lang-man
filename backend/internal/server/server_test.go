package server_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"lang-man/internal/ai"
	"lang-man/internal/db"
	"lang-man/internal/idiom"
	"lang-man/internal/phonetics"
	"lang-man/internal/quiz"
	"lang-man/internal/server"
)

func setupTestServerWithDB(t *testing.T, opts server.Options) (http.Handler, *sql.DB) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	conn, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	// Prevent tests from hitting the network unless they opt in.
	if opts.Translator == nil {
		opts.Translator = func(_ context.Context, text string) (string, error) {
			return "Bản dịch: " + text, nil
		}
	}
	if opts.PhoneticFn == nil {
		opts.PhoneticFn = func(_ context.Context, word string) []string {
			return []string{"/" + word + "/"}
		}
	}
	if opts.KeysFile == "" {
		opts.KeysFile = filepath.Join(t.TempDir(), "config.local.json")
	}
	return server.New(conn, opts), conn
}

func setupTestServer(t *testing.T, opts server.Options) http.Handler {
	h, _ := setupTestServerWithDB(t, opts)
	return h
}

func TestListStatsReviewAndQuiz(t *testing.T) {
	h := setupTestServer(t, server.Options{})

	// 1. Check initial stats
	req := httptest.NewRequest(http.MethodGet, "/api/stats", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/stats, got %d", rec.Code)
	}
	var stats idiom.Stats
	if err := json.NewDecoder(rec.Body).Decode(&stats); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	if stats.TotalIdioms < 20 {
		t.Fatalf("expected seeded idioms >= 20, got %d", stats.TotalIdioms)
	}

	// 2. Review an idiom twice with "easy" -> should become mastered
	for i := 0; i < 2; i++ {
		body := bytes.NewBufferString(`{"quality":"easy"}`)
		r := httptest.NewRequest(http.MethodPost, "/api/idioms/1/review", body)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 on review, got %d: %s", w.Code, w.Body.String())
		}
		if i == 1 {
			var updated idiom.IdiomWithProgress
			if err := json.NewDecoder(w.Body).Decode(&updated); err != nil {
				t.Fatalf("decode updated idiom: %v", err)
			}
			if updated.Status != "mastered" {
				t.Fatalf("expected mastered after 2 easy reviews, got %s", updated.Status)
			}
		}
	}

	// 3. Toggle favorite
	favReq := httptest.NewRequest(http.MethodPost, "/api/idioms/1/favorite", nil)
	favRec := httptest.NewRecorder()
	h.ServeHTTP(favRec, favReq)
	if favRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on favorite toggle, got %d", favRec.Code)
	}

	// 4. Create custom idiom
	createBody := bytes.NewBufferString(`{
		"phrase": "Piece of cake",
		"meaning_en": "Something very easy to do",
		"meaning_vi": "Dễ như ăn bánh",
		"example_en": "The math test was a piece of cake.",
		"example_vi": "Bài kiểm tra toán dễ như ăn bánh.",
		"category": "Everyday",
		"difficulty": "Beginner"
	}`)
	createReq := httptest.NewRequest(http.MethodPost, "/api/idioms", createBody)
	createRec := httptest.NewRecorder()
	h.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create idiom, got %d: %s", createRec.Code, createRec.Body.String())
	}

	// 5. Generate quiz
	quizReq := httptest.NewRequest(http.MethodGet, "/api/quiz?count=5", nil)
	quizRec := httptest.NewRecorder()
	h.ServeHTTP(quizRec, quizReq)
	if quizRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on quiz, got %d", quizRec.Code)
	}
	var questions []quiz.Question
	if err := json.NewDecoder(quizRec.Body).Decode(&questions); err != nil {
		t.Fatalf("decode quiz: %v", err)
	}
	if len(questions) != 5 {
		t.Fatalf("expected 5 quiz questions, got %d", len(questions))
	}
	for _, q := range questions {
		if len(q.Options) != 4 {
			t.Fatalf("expected 4 options per question, got %d", len(q.Options))
		}
	}
}

func TestVocabularyEndpoints(t *testing.T) {
	h := setupTestServer(t, server.Options{})

	// List
	listReq := httptest.NewRequest(http.MethodGet, "/api/vocabulary?q=equivocate", nil)
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /api/vocabulary, got %d: %s", listRec.Code, listRec.Body.String())
	}
	var listResp struct {
		Words []struct {
			Word       string `json:"word"`
			Definition string `json:"definition"`
		} `json:"words"`
		HasMore bool `json:"has_more"`
	}
	if err := json.NewDecoder(listRec.Body).Decode(&listResp); err != nil {
		t.Fatalf("decode vocabulary list: %v", err)
	}
	if len(listResp.Words) == 0 || listResp.Words[0].Word != "equivocate" {
		t.Fatalf("expected equivocate in vocabulary search, got %+v", listResp)
	}

	// Detail with etymology and examples
	detailReq := httptest.NewRequest(http.MethodGet, "/api/vocabulary/equivocate", nil)
	detailRec := httptest.NewRecorder()
	h.ServeHTTP(detailRec, detailReq)
	if detailRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET detail, got %d: %s", detailRec.Code, detailRec.Body.String())
	}
	var detail struct {
		Word       string `json:"word"`
		Definition string `json:"definition"`
		Etymology  string `json:"etymology"`
		Examples   []struct {
			Text string `json:"text"`
			Type string `json:"type"`
		} `json:"examples"`
	}
	if err := json.NewDecoder(detailRec.Body).Decode(&detail); err != nil {
		t.Fatalf("decode vocabulary detail: %v", err)
	}
	if detail.Word != "equivocate" || detail.Definition == "" || detail.Etymology == "" || len(detail.Examples) == 0 {
		t.Fatalf("expected complete vocabulary detail, got %+v", detail)
	}

	// Chapters & stats
	chReq := httptest.NewRequest(http.MethodGet, "/api/vocabulary/chapters", nil)
	chRec := httptest.NewRecorder()
	h.ServeHTTP(chRec, chReq)
	if chRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on chapters, got %d", chRec.Code)
	}
	statsReq := httptest.NewRequest(http.MethodGet, "/api/vocabulary/stats", nil)
	statsRec := httptest.NewRecorder()
	h.ServeHTTP(statsRec, statsReq)
	if statsRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on stats, got %d", statsRec.Code)
	}
}

func TestTranslateAndDetectIdioms(t *testing.T) {
	h := setupTestServer(t, server.Options{
		AIDefaults: ai.ServerDefaults{Provider: "mymemory"},
		Translator: func(_ context.Context, text string) (string, error) {
			return "Bản dịch mẫu: " + text, nil
		},
	})

	body := bytes.NewBufferString(`{"text":"Let's break the ice before the meeting."}`)
	req := httptest.NewRequest(http.MethodPost, "/api/translate", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on translate, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		TranslatedText string                    `json:"translated_text"`
		DetectedIdioms []idiom.IdiomWithProgress `json:"detected_idioms"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode translate response: %v", err)
	}
	if resp.TranslatedText == "" {
		t.Fatal("expected non-empty translated text")
	}
	if len(resp.DetectedIdioms) == 0 || resp.DetectedIdioms[0].Phrase != "Break the ice" {
		t.Fatalf("expected 'Break the ice' to be detected, got %+v", resp.DetectedIdioms)
	}
}

func TestPronounceWords(t *testing.T) {
	h, conn := setupTestServerWithDB(t, server.Options{
		PhoneticFn: func(_ context.Context, word string) []string {
			if word == "midnight" {
				return []string{"/ˈmɪdˌnaɪt/"}
			}
			if word == "oil" {
				return []string{"/ɔɪl/", "/ɔːɪl/"}
			}
			return []string{"/" + word + "/"}
		},
	})

	body := bytes.NewBufferString(`{"text":"the midnight\noil"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/pronounce", body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on pronounce, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp phonetics.PronounceResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode pronounce response: %v", err)
	}
	if len(resp.Words) != 3 {
		t.Fatalf("expected 3 words, got %d", len(resp.Words))
	}
	if len(resp.Lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(resp.Lines))
	}
	if resp.Words[0].Phonetic != "/ðə/" || resp.Words[1].Phonetic != "/ˈmɪdˌnaɪt/" {
		t.Fatalf("unexpected phonetics: %+v", resp.Words)
	}
	if len(resp.Words[0].Respellings) < 2 {
		t.Fatalf("expected multiple respellings for 'the', got %+v", resp.Words[0].Respellings)
	}
	if resp.Words[1].Respelling == "" {
		t.Fatalf("expected non-empty respelling, got %+v", resp.Words[1])
	}

	// Every requested word (including builtin 'the', 'midnight', 'oil') must be persisted in word_phonetics.
	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM word_phonetics WHERE word IN ('the', 'midnight', 'oil') AND respelling != ''`).Scan(&count); err != nil {
		t.Fatalf("query word_phonetics: %v", err)
	}
	if count != 3 {
		t.Fatalf("expected all 3 requested words saved in word_phonetics with respelling, got %d", count)
	}
}

func TestAIProviderTranslateAndPhonics(t *testing.T) {
	h, conn := setupTestServerWithDB(t, server.Options{
		ChatRunner: func(_ context.Context, cfg ai.ChatConfig, sys, user string) (string, error) {
			if cfg.Provider != "amd" || cfg.Model != "DeepSeek-V4-Flash" {
				t.Fatalf("unexpected AI config: %+v", cfg)
			}
			if bytes.Contains([]byte(sys), []byte("JSON array")) {
				return `[{"word":"burned","phonetics":["/bɝnd/"],"respellings":["BERND"]}]`, nil
			}
			return "Xin chào từ Token Lab (" + cfg.Model + ")", nil
		},
		AIDefaults: ai.ServerDefaults{
			ModelsFetcher: func(_ context.Context, cfg ai.ChatConfig) ([]string, error) {
				if cfg.Provider != "amd" {
					t.Fatalf("expected amd provider for sync, got %s", cfg.Provider)
				}
				return []string{"DeepSeek-V4-Flash", "Clef", "Gemma-4-31B-IT"}, nil
			},
		},
	})

	// 1. Check providers endpoint lists AMD Token Lab
	provReq := httptest.NewRequest(http.MethodGet, "/api/providers", nil)
	provRec := httptest.NewRecorder()
	h.ServeHTTP(provRec, provReq)
	if provRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/providers, got %d", provRec.Code)
	}
	var provResp ai.ProvidersResponse
	if err := json.NewDecoder(provRec.Body).Decode(&provResp); err != nil {
		t.Fatalf("decode providers: %v", err)
	}
	if len(provResp.Providers) < 5 {
		t.Fatalf("expected >= 5 providers, got %d", len(provResp.Providers))
	}
	if provResp.DefaultProvider != "amd" || provResp.DefaultModel != "DeepSeek-V4-Flash" {
		t.Fatalf("expected default amd/DeepSeek-V4-Flash, got %s/%s", provResp.DefaultProvider, provResp.DefaultModel)
	}

	// 2. Save AMD API key to SQLite.
	saveBody := bytes.NewBufferString(`{"provider":"amd","api_key":"backend-only-secret-1234"}`)
	saveReq := httptest.NewRequest(http.MethodPost, "/api/providers/key", saveBody)
	saveRec := httptest.NewRecorder()
	h.ServeHTTP(saveRec, saveReq)
	if saveRec.Code != http.StatusOK {
		t.Fatalf("expected 200 saving backend key, got %d: %s", saveRec.Code, saveRec.Body.String())
	}
	var savedKey string
	if err := conn.QueryRow(`SELECT api_key FROM ai_provider_keys WHERE provider_id = 'amd'`).Scan(&savedKey); err != nil {
		t.Fatalf("query saved API key: %v", err)
	}
	if savedKey != "backend-only-secret-1234" {
		t.Fatalf("expected API key persisted in SQLite, got %q", savedKey)
	}

	// 2b. Save active model config to backend JSON (config.local.json).
	cfgBody := bytes.NewBufferString(`{"provider":"amd","model":"DeepSeek-V4-Flash","base_url":"https://api.tokenlab.amd.com/v1","use_ai_for_phonics":true}`)
	cfgReq := httptest.NewRequest(http.MethodPut, "/api/providers/config", cfgBody)
	cfgRec := httptest.NewRecorder()
	h.ServeHTTP(cfgRec, cfgReq)
	if cfgRec.Code != http.StatusOK {
		t.Fatalf("expected 200 saving backend model config, got %d: %s", cfgRec.Code, cfgRec.Body.String())
	}
	provCheckReq := httptest.NewRequest(http.MethodGet, "/api/providers", nil)
	provCheckRec := httptest.NewRecorder()
	h.ServeHTTP(provCheckRec, provCheckReq)
	var provCheck ai.ProvidersResponse
	if err := json.NewDecoder(provCheckRec.Body).Decode(&provCheck); err != nil {
		t.Fatalf("decode providers after config save: %v", err)
	}
	if provCheck.ActiveConfig.Provider != "amd" || provCheck.ActiveConfig.Model != "DeepSeek-V4-Flash" || !provCheck.ActiveConfig.UseAIForPhonics {
		t.Fatalf("unexpected persisted active_config: %+v", provCheck.ActiveConfig)
	}

	// 2c. Save and delete an available model in SQLite (ai_models)
	addModelReq := httptest.NewRequest(http.MethodPost, "/api/providers/models", bytes.NewBufferString(`{"provider":"amd","model":"Test-Custom-Model"}`))
	addModelRec := httptest.NewRecorder()
	h.ServeHTTP(addModelRec, addModelReq)
	if addModelRec.Code != http.StatusOK {
		t.Fatalf("expected 200 saving available model, got %d: %s", addModelRec.Code, addModelRec.Body.String())
	}
	var dbModelCount int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM ai_models WHERE provider_id = 'amd' AND model_id = 'Test-Custom-Model' AND is_available = 1`).Scan(&dbModelCount); err != nil || dbModelCount != 1 {
		t.Fatalf("expected Test-Custom-Model in ai_models, count=%d err=%v", dbModelCount, err)
	}
	delModelReq := httptest.NewRequest(http.MethodDelete, "/api/providers/models?provider=amd&model=Test-Custom-Model", nil)
	delModelRec := httptest.NewRecorder()
	h.ServeHTTP(delModelRec, delModelReq)
	if delModelRec.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting available model, got %d: %s", delModelRec.Code, delModelRec.Body.String())
	}

	// 2d. Reload/sync models from provider /v1/models into SQLite
	syncReq := httptest.NewRequest(http.MethodPost, "/api/providers/models/sync", bytes.NewBufferString(`{"provider":"amd"}`))
	syncRec := httptest.NewRecorder()
	h.ServeHTTP(syncRec, syncReq)
	if syncRec.Code != http.StatusOK {
		t.Fatalf("expected 200 syncing models, got %d: %s", syncRec.Code, syncRec.Body.String())
	}
	var syncedCount int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM ai_models WHERE provider_id = 'amd' AND model_id = 'Gemma-4-31B-IT'`).Scan(&syncedCount); err != nil || syncedCount != 1 {
		t.Fatalf("expected Gemma-4-31B-IT synced into ai_models, count=%d err=%v", syncedCount, err)
	}

	// 3. Translate without specifying provider/model -> defaults to AMD Token Lab + DeepSeek-V4-Flash
	trBody := bytes.NewBufferString(`{"text":"Hello from Token Lab!"}`)
	trReq := httptest.NewRequest(http.MethodPost, "/api/translate", trBody)
	trRec := httptest.NewRecorder()
	h.ServeHTTP(trRec, trReq)
	if trRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on AI translate, got %d: %s", trRec.Code, trRec.Body.String())
	}

	// 4. Phonics via AMD Token Lab + DeepSeek-V4-Flash using backend-stored key
	phBody := bytes.NewBufferString(`{"text":"burned","use_ai":true,"provider":"amd","model":"DeepSeek-V4-Flash"}`)
	phReq := httptest.NewRequest(http.MethodPost, "/api/pronounce", phBody)
	phRec := httptest.NewRecorder()
	h.ServeHTTP(phRec, phReq)
	if phRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on AI pronounce, got %d: %s", phRec.Code, phRec.Body.String())
	}
	var phResp phonetics.PronounceResponse
	if err := json.NewDecoder(phRec.Body).Decode(&phResp); err != nil {
		t.Fatalf("decode AI pronounce: %v", err)
	}
	if len(phResp.Words) != 1 || phResp.Words[0].Respelling != "BERND" {
		t.Fatalf("expected BERND from AI phonics, got %+v", phResp.Words)
	}

	// Verify AI phonics was saved in word_phonetics with source 'ai:amd/DeepSeek-V4-Flash'
	var savedResp, savedSource string
	if err := conn.QueryRow(`SELECT respelling, source FROM word_phonetics WHERE word = 'burned'`).Scan(&savedResp, &savedSource); err != nil {
		t.Fatalf("query burned in word_phonetics: %v", err)
	}
	if savedResp != "BERND" || savedSource != "ai:amd/DeepSeek-V4-Flash" {
		t.Fatalf("unexpected saved AI phonics row: respelling=%q source=%q", savedResp, savedSource)
	}

	// Verify GET /api/phonetics lists saved words & DELETE /api/phonetics/{word} removes one
	listReq := httptest.NewRequest(http.MethodGet, "/api/phonetics?q=burn", nil)
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET /api/phonetics, got %d", listRec.Code)
	}
	var savedList []phonetics.SavedWord
	if err := json.NewDecoder(listRec.Body).Decode(&savedList); err != nil {
		t.Fatalf("decode saved words: %v", err)
	}
	if len(savedList) != 1 || savedList[0].Word != "burned" || savedList[0].Source != "ai:amd/DeepSeek-V4-Flash" {
		t.Fatalf("unexpected GET /api/phonetics result: %+v", savedList)
	}

	delWordReq := httptest.NewRequest(http.MethodDelete, "/api/phonetics/burned", nil)
	delWordRec := httptest.NewRecorder()
	h.ServeHTTP(delWordRec, delWordReq)
	if delWordRec.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting saved word, got %d", delWordRec.Code)
	}

	// 5. Delete saved key from backend
	delReq := httptest.NewRequest(http.MethodDelete, "/api/providers/key?provider=amd", nil)
	delRec := httptest.NewRecorder()
	h.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting backend key, got %d: %s", delRec.Code, delReq.Body)
	}
}

package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"lang-man/internal/db"
	"lang-man/internal/models"
)

func setupTestServer(t *testing.T) *http.ServeMux {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	conn, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	mux := http.NewServeMux()
	NewAPI(conn).RegisterRoutes(mux)
	return mux
}

func TestListStatsReviewAndQuiz(t *testing.T) {
	mux := setupTestServer(t)

	// 1. Check initial stats
	req := httptest.NewRequest(http.MethodGet, "/api/stats", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/stats, got %d", rec.Code)
	}
	var stats models.Stats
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
		mux.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 on review, got %d: %s", w.Code, w.Body.String())
		}
		if i == 1 {
			var updated models.IdiomWithProgress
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
	mux.ServeHTTP(favRec, favReq)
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
	mux.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create idiom, got %d: %s", createRec.Code, createRec.Body.String())
	}

	// 5. Generate quiz
	quizReq := httptest.NewRequest(http.MethodGet, "/api/quiz?count=5", nil)
	quizRec := httptest.NewRecorder()
	mux.ServeHTTP(quizRec, quizReq)
	if quizRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on quiz, got %d", quizRec.Code)
	}
	var questions []models.QuizQuestion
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

func TestTranslateAndDetectIdioms(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	conn, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	api := NewAPI(conn)
	api.translateFn = func(_ context.Context, text string) (string, error) {
		return "Bản dịch mẫu: " + text, nil
	}

	mux := http.NewServeMux()
	api.RegisterRoutes(mux)

	body := bytes.NewBufferString(`{"text":"Let's break the ice before the meeting."}`)
	req := httptest.NewRequest(http.MethodPost, "/api/translate", body)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on translate, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp models.TranslateResponse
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
	dbPath := filepath.Join(t.TempDir(), "test.db")
	conn, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	api := NewAPI(conn)
	api.phoneticFn = func(_ context.Context, word string) []string {
		if word == "midnight" {
			return []string{"/ˈmɪdˌnaɪt/"}
		}
		if word == "oil" {
			return []string{"/ɔɪl/", "/ɔːɪl/"}
		}
		return []string{"/" + word + "/"}
	}

	mux := http.NewServeMux()
	api.RegisterRoutes(mux)

	body := bytes.NewBufferString(`{"text":"the midnight\noil"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/pronounce", body)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on pronounce, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp models.PronounceResponse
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
}

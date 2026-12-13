package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"lang-man/internal/models"
)

type API struct {
	db          *sql.DB
	translateFn func(ctx context.Context, text string) (string, error)
	phoneticFn  func(ctx context.Context, word string) []string
}

func NewAPI(db *sql.DB) *API {
	return &API{
		db:          db,
		translateFn: translateEnToVi,
		phoneticFn:  fetchWordPhonetics,
	}
}

func (a *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", a.handleHealth)
	mux.HandleFunc("GET /api/stats", a.handleStats)
	mux.HandleFunc("GET /api/idioms", a.handleListIdioms)
	mux.HandleFunc("POST /api/idioms", a.handleCreateIdiom)
	mux.HandleFunc("POST /api/idioms/{id}/favorite", a.handleToggleFavorite)
	mux.HandleFunc("POST /api/idioms/{id}/review", a.handleReviewIdiom)
	mux.HandleFunc("GET /api/quiz", a.handleQuiz)
	mux.HandleFunc("POST /api/translate", a.handleTranslate)
	mux.HandleFunc("POST /api/pronounce", a.handlePronounce)
}

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (a *API) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := a.db.PingContext(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) handleStats(w http.ResponseWriter, r *http.Request) {
	var stats models.Stats
	var totalCorrect, totalWrong int

	row := a.db.QueryRowContext(r.Context(), `
		SELECT
			COUNT(*) AS total,
			COALESCE(SUM(CASE WHEN p.status = 'mastered' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN p.status = 'learning' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN p.status = 'new' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN p.is_favorite = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN p.next_review_at IS NULL OR p.next_review_at <= CURRENT_TIMESTAMP THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(p.correct_count), 0),
			COALESCE(SUM(p.wrong_count), 0)
		FROM idioms i
		JOIN user_progress p ON p.idiom_id = i.id
	`)

	if err := row.Scan(
		&stats.TotalIdioms,
		&stats.MasteredCount,
		&stats.LearningCount,
		&stats.NewCount,
		&stats.FavoriteCount,
		&stats.DueCount,
		&totalCorrect,
		&totalWrong,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load stats")
		return
	}

	stats.TotalReviews = totalCorrect + totalWrong
	if stats.TotalReviews > 0 {
		stats.AccuracyRate = math.Round((float64(totalCorrect)/float64(stats.TotalReviews))*1000) / 10
	}

	writeJSON(w, http.StatusOK, stats)
}

func (a *API) handleListIdioms(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	category := strings.TrimSpace(q.Get("category"))
	difficulty := strings.TrimSpace(q.Get("difficulty"))
	status := strings.TrimSpace(q.Get("status"))
	search := strings.TrimSpace(q.Get("q"))
	favorite := q.Get("favorite") == "true"
	due := q.Get("due") == "true"

	var clauses []string
	var args []any

	if category != "" && category != "All" {
		clauses = append(clauses, "i.category = ?")
		args = append(args, category)
	}
	if difficulty != "" && difficulty != "All" {
		clauses = append(clauses, "i.difficulty = ?")
		args = append(args, difficulty)
	}
	if status != "" && status != "All" {
		clauses = append(clauses, "p.status = ?")
		args = append(args, status)
	}
	if favorite {
		clauses = append(clauses, "p.is_favorite = 1")
	}
	if due {
		clauses = append(clauses, "(p.next_review_at IS NULL OR p.next_review_at <= CURRENT_TIMESTAMP)")
	}
	if search != "" {
		like := "%" + search + "%"
		clauses = append(clauses, "(i.phrase LIKE ? OR i.meaning_en LIKE ? OR i.meaning_vi LIKE ? OR i.example_en LIKE ?)")
		args = append(args, like, like, like, like)
	}

	query := `
		SELECT
			i.id, i.phrase, i.meaning_en, i.meaning_vi, i.literal_meaning,
			i.example_en, i.example_vi, i.category, i.difficulty, i.origin, i.created_at,
			p.idiom_id, p.status, p.repetitions, p.ease_factor, p.interval_days,
			p.next_review_at, p.last_reviewed_at, p.correct_count, p.wrong_count, p.is_favorite
		FROM idioms i
		JOIN user_progress p ON p.idiom_id = i.id
	`
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY i.id ASC"

	rows, err := a.db.QueryContext(r.Context(), query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to query idioms")
		return
	}
	defer rows.Close()

	items := make([]models.IdiomWithProgress, 0)
	for rows.Next() {
		var item models.IdiomWithProgress
		var nextReview, lastReviewed sql.NullTime
		var favInt int
		if err := rows.Scan(
			&item.ID, &item.Phrase, &item.MeaningEN, &item.MeaningVI, &item.LiteralMeaning,
			&item.ExampleEN, &item.ExampleVI, &item.Category, &item.Difficulty, &item.Origin, &item.CreatedAt,
			&item.IdiomID, &item.Status, &item.Repetitions, &item.EaseFactor, &item.IntervalDays,
			&nextReview, &lastReviewed, &item.CorrectCount, &item.WrongCount, &favInt,
		); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to scan idiom")
			return
		}
		if nextReview.Valid {
			t := nextReview.Time
			item.NextReviewAt = &t
		}
		if lastReviewed.Valid {
			t := lastReviewed.Time
			item.LastReviewedAt = &t
		}
		item.IsFavorite = favInt == 1
		items = append(items, item)
	}

	writeJSON(w, http.StatusOK, items)
}

func (a *API) handleCreateIdiom(w http.ResponseWriter, r *http.Request) {
	var req models.CreateIdiomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	req.Phrase = strings.TrimSpace(req.Phrase)
	req.MeaningEN = strings.TrimSpace(req.MeaningEN)
	req.MeaningVI = strings.TrimSpace(req.MeaningVI)
	req.ExampleEN = strings.TrimSpace(req.ExampleEN)
	req.ExampleVI = strings.TrimSpace(req.ExampleVI)

	if req.Phrase == "" || req.MeaningEN == "" || req.MeaningVI == "" || req.ExampleEN == "" {
		writeError(w, http.StatusBadRequest, "phrase, meaning_en, meaning_vi, and example_en are required")
		return
	}
	if req.Category == "" {
		req.Category = "Everyday"
	}
	if req.Difficulty == "" {
		req.Difficulty = "Intermediate"
	}

	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to start transaction")
		return
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(r.Context(), `
		INSERT INTO idioms (phrase, meaning_en, meaning_vi, literal_meaning, example_en, example_vi, category, difficulty, origin)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, req.Phrase, req.MeaningEN, req.MeaningVI, req.LiteralMeaning, req.ExampleEN, req.ExampleVI, req.Category, req.Difficulty, req.Origin)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeError(w, http.StatusConflict, "this idiom already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create idiom")
		return
	}

	id, err := res.LastInsertId()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read created idiom id")
		return
	}

	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO user_progress (idiom_id, status, repetitions, ease_factor, interval_days)
		VALUES (?, 'new', 0, 2.5, 0)
	`, id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to initialize idiom progress")
		return
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to commit idiom")
		return
	}

	item, err := a.getIdiomByID(r, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "created idiom but failed to reload")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (a *API) handleToggleFavorite(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid idiom id")
		return
	}

	res, err := a.db.ExecContext(r.Context(), `
		UPDATE user_progress
		SET is_favorite = CASE WHEN is_favorite = 1 THEN 0 ELSE 1 END
		WHERE idiom_id = ?
	`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to toggle favorite")
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		writeError(w, http.StatusNotFound, "idiom not found")
		return
	}

	item, err := a.getIdiomByID(r, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to reload idiom")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *API) handleReviewIdiom(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid idiom id")
		return
	}

	var req models.ReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	var reps, intervalDays, correctCount, wrongCount int
	var easeFactor float64
	err = a.db.QueryRowContext(r.Context(), `
		SELECT repetitions, ease_factor, interval_days, correct_count, wrong_count
		FROM user_progress
		WHERE idiom_id = ?
	`, id).Scan(&reps, &easeFactor, &intervalDays, &correctCount, &wrongCount)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "idiom not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load progress")
		return
	}

	// SM-2 inspired spaced repetition update
	now := time.Now().UTC()
	var nextReview time.Time
	var status string

	switch strings.ToLower(req.Quality) {
	case "again":
		reps = 0
		intervalDays = 0
		easeFactor = math.Max(1.3, easeFactor-0.2)
		wrongCount++
		nextReview = now.Add(10 * time.Minute)
		status = "learning"
	case "hard":
		if reps == 0 {
			intervalDays = 1
		} else {
			intervalDays = max(1, int(math.Round(float64(intervalDays)*1.2)))
		}
		reps++
		easeFactor = math.Max(1.3, easeFactor-0.15)
		correctCount++
		nextReview = now.Add(time.Duration(intervalDays) * 24 * time.Hour)
		status = "learning"
	case "good":
		switch reps {
		case 0:
			intervalDays = 1
		case 1:
			intervalDays = 3
		default:
			intervalDays = int(math.Round(float64(intervalDays) * easeFactor))
		}
		reps++
		correctCount++
		nextReview = now.Add(time.Duration(intervalDays) * 24 * time.Hour)
		if reps >= 3 && intervalDays >= 6 {
			status = "mastered"
		} else {
			status = "learning"
		}
	case "easy":
		switch reps {
		case 0:
			intervalDays = 3
		case 1:
			intervalDays = 6
		default:
			intervalDays = int(math.Round(float64(intervalDays) * easeFactor * 1.3))
		}
		reps++
		easeFactor = math.Min(3.0, easeFactor+0.15)
		correctCount++
		nextReview = now.Add(time.Duration(intervalDays) * 24 * time.Hour)
		if reps >= 2 {
			status = "mastered"
		} else {
			status = "learning"
		}
	default:
		writeError(w, http.StatusBadRequest, "quality must be one of: again, hard, good, easy")
		return
	}

	_, err = a.db.ExecContext(r.Context(), `
		UPDATE user_progress
		SET status = ?, repetitions = ?, ease_factor = ?, interval_days = ?,
		    next_review_at = ?, last_reviewed_at = ?, correct_count = ?, wrong_count = ?
		WHERE idiom_id = ?
	`, status, reps, easeFactor, intervalDays, nextReview, now, correctCount, wrongCount, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update progress")
		return
	}

	item, err := a.getIdiomByID(r, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to reload idiom")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *API) handleQuiz(w http.ResponseWriter, r *http.Request) {
	count := 10
	if raw := r.URL.Query().Get("count"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 30 {
			count = parsed
		}
	}
	category := strings.TrimSpace(r.URL.Query().Get("category"))

	query := `SELECT id, phrase, meaning_en, meaning_vi, example_en, category FROM idioms`
	var args []any
	if category != "" && category != "All" {
		query += ` WHERE category = ?`
		args = append(args, category)
	}

	rows, err := a.db.QueryContext(r.Context(), query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load idioms for quiz")
		return
	}
	defer rows.Close()

	var pool []models.Idiom
	for rows.Next() {
		var item models.Idiom
		if err := rows.Scan(&item.ID, &item.Phrase, &item.MeaningEN, &item.MeaningVI, &item.ExampleEN, &item.Category); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to scan quiz idiom")
			return
		}
		pool = append(pool, item)
	}

	if len(pool) < 4 {
		// Fall back to all idioms if category has fewer than 4 items
		allRows, err := a.db.QueryContext(r.Context(), `SELECT id, phrase, meaning_en, meaning_vi, example_en, category FROM idioms`)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load idioms")
			return
		}
		defer allRows.Close()
		pool = pool[:0]
		for allRows.Next() {
			var item models.Idiom
			if err := allRows.Scan(&item.ID, &item.Phrase, &item.MeaningEN, &item.MeaningVI, &item.ExampleEN, &item.Category); err != nil {
				writeError(w, http.StatusInternalServerError, "failed to scan idiom")
				return
			}
			pool = append(pool, item)
		}
	}

	if len(pool) < 4 {
		writeError(w, http.StatusBadRequest, "need at least 4 idioms to generate a quiz")
		return
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	shuffled := make([]models.Idiom, len(pool))
	copy(shuffled, pool)
	rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	if count > len(shuffled) {
		count = len(shuffled)
	}

	questions := make([]models.QuizQuestion, 0, count)
	for i := 0; i < count; i++ {
		target := shuffled[i]

		// Pick 3 distinct distractors
		distractors := make([]models.Idiom, 0, 3)
		for _, cand := range pool {
			if cand.ID != target.ID {
				distractors = append(distractors, cand)
			}
		}
		rng.Shuffle(len(distractors), func(a, b int) { distractors[a], distractors[b] = distractors[b], distractors[a] })
		distractors = distractors[:3]

		qType := "meaning_vi"
		if i%2 == 1 {
			qType = "phrase_match"
		}

		options := make([]models.QuizOption, 0, 4)
		var prompt, subPrompt string
		if qType == "meaning_vi" {
			prompt = "What does \"" + target.Phrase + "\" mean?"
			subPrompt = target.ExampleEN
			options = append(options, models.QuizOption{ID: target.ID, Label: target.MeaningVI})
			for _, d := range distractors {
				options = append(options, models.QuizOption{ID: d.ID, Label: d.MeaningVI})
			}
		} else {
			prompt = "Which American idiom matches this meaning?"
			subPrompt = target.MeaningVI + " (" + target.MeaningEN + ")"
			options = append(options, models.QuizOption{ID: target.ID, Label: target.Phrase})
			for _, d := range distractors {
				options = append(options, models.QuizOption{ID: d.ID, Label: d.Phrase})
			}
		}

		rng.Shuffle(len(options), func(a, b int) { options[a], options[b] = options[b], options[a] })

		questions = append(questions, models.QuizQuestion{
			IdiomID:   target.ID,
			Prompt:    prompt,
			SubPrompt: subPrompt,
			Type:      qType,
			Options:   options,
			AnswerID:  target.ID,
			Phrase:    target.Phrase,
			ExampleEN: target.ExampleEN,
			MeaningVI: target.MeaningVI,
		})
	}

	writeJSON(w, http.StatusOK, questions)
}

func (a *API) getIdiomByID(r *http.Request, id int64) (models.IdiomWithProgress, error) {
	var item models.IdiomWithProgress
	var nextReview, lastReviewed sql.NullTime
	var favInt int

	err := a.db.QueryRowContext(r.Context(), `
		SELECT
			i.id, i.phrase, i.meaning_en, i.meaning_vi, i.literal_meaning,
			i.example_en, i.example_vi, i.category, i.difficulty, i.origin, i.created_at,
			p.idiom_id, p.status, p.repetitions, p.ease_factor, p.interval_days,
			p.next_review_at, p.last_reviewed_at, p.correct_count, p.wrong_count, p.is_favorite
		FROM idioms i
		JOIN user_progress p ON p.idiom_id = i.id
		WHERE i.id = ?
	`, id).Scan(
		&item.ID, &item.Phrase, &item.MeaningEN, &item.MeaningVI, &item.LiteralMeaning,
		&item.ExampleEN, &item.ExampleVI, &item.Category, &item.Difficulty, &item.Origin, &item.CreatedAt,
		&item.IdiomID, &item.Status, &item.Repetitions, &item.EaseFactor, &item.IntervalDays,
		&nextReview, &lastReviewed, &item.CorrectCount, &item.WrongCount, &favInt,
	)
	if err != nil {
		return item, err
	}
	if nextReview.Valid {
		t := nextReview.Time
		item.NextReviewAt = &t
	}
	if lastReviewed.Valid {
		t := lastReviewed.Time
		item.LastReviewedAt = &t
	}
	item.IsFavorite = favInt == 1
	return item, nil
}

func (a *API) handleTranslate(w http.ResponseWriter, r *http.Request) {
	var req models.TranslateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	text := strings.TrimSpace(req.Text)
	if text == "" {
		writeJSON(w, http.StatusOK, models.TranslateResponse{
			SourceText:     "",
			TranslatedText: "",
			DetectedIdioms: []models.IdiomWithProgress{},
		})
		return
	}

	if len(text) > 5000 {
		writeError(w, http.StatusBadRequest, "text is too long (max 5000 characters)")
		return
	}

	translated, err := a.translateFn(r.Context(), text)
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("translation failed: %v", err))
		return
	}

	detected, err := a.detectIdiomsInText(r.Context(), text)
	if err != nil {
		detected = []models.IdiomWithProgress{}
	}

	writeJSON(w, http.StatusOK, models.TranslateResponse{
		SourceText:     text,
		TranslatedText: translated,
		DetectedIdioms: detected,
	})
}

func (a *API) detectIdiomsInText(ctx context.Context, text string) ([]models.IdiomWithProgress, error) {
	rows, err := a.db.QueryContext(ctx, `
		SELECT
			i.id, i.phrase, i.meaning_en, i.meaning_vi, i.literal_meaning,
			i.example_en, i.example_vi, i.category, i.difficulty, i.origin, i.created_at,
			p.idiom_id, p.status, p.repetitions, p.ease_factor, p.interval_days,
			p.next_review_at, p.last_reviewed_at, p.correct_count, p.wrong_count, p.is_favorite
		FROM idioms i
		JOIN user_progress p ON p.idiom_id = i.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lower := strings.ToLower(text)
	matches := make([]models.IdiomWithProgress, 0)
	for rows.Next() {
		var item models.IdiomWithProgress
		var nextReview, lastReviewed sql.NullTime
		var favInt int
		if err := rows.Scan(
			&item.ID, &item.Phrase, &item.MeaningEN, &item.MeaningVI, &item.LiteralMeaning,
			&item.ExampleEN, &item.ExampleVI, &item.Category, &item.Difficulty, &item.Origin, &item.CreatedAt,
			&item.IdiomID, &item.Status, &item.Repetitions, &item.EaseFactor, &item.IntervalDays,
			&nextReview, &lastReviewed, &item.CorrectCount, &item.WrongCount, &favInt,
		); err != nil {
			continue
		}
		if nextReview.Valid {
			t := nextReview.Time
			item.NextReviewAt = &t
		}
		if lastReviewed.Valid {
			t := lastReviewed.Time
			item.LastReviewedAt = &t
		}
		item.IsFavorite = favInt == 1

		if strings.Contains(lower, strings.ToLower(item.Phrase)) {
			matches = append(matches, item)
		}
	}
	return matches, nil
}

func translateEnToVi(ctx context.Context, text string) (string, error) {
	lines := strings.Split(text, "\n")
	translatedLines := make([]string, 0, len(lines))
	client := &http.Client{Timeout: 10 * time.Second}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			translatedLines = append(translatedLines, "")
			continue
		}

		chunks := splitIntoChunks(trimmed, 420)
		translatedParts := make([]string, 0, len(chunks))
		for _, chunk := range chunks {
			part, err := translateChunkMyMemory(ctx, client, chunk)
			if err != nil {
				return "", err
			}
			translatedParts = append(translatedParts, part)
		}
		translatedLines = append(translatedLines, strings.Join(translatedParts, " "))
	}

	return strings.Join(translatedLines, "\n"), nil
}

func translateChunkMyMemory(ctx context.Context, client *http.Client, chunk string) (string, error) {
	endpoint := "https://api.mymemory.translated.net/get?q=" + url.QueryEscape(chunk) + "&langpair=en|vi"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("upstream status %d", resp.StatusCode)
	}

	var payload struct {
		ResponseStatus int `json:"responseStatus"`
		ResponseData   struct {
			TranslatedText string `json:"translatedText"`
		} `json:"responseData"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", err
	}
	if payload.ResponseStatus != 200 {
		return "", fmt.Errorf("translation status %d", payload.ResponseStatus)
	}
	return payload.ResponseData.TranslatedText, nil
}

func splitIntoChunks(text string, maxLen int) []string {
	if len(text) <= maxLen {
		return []string{text}
	}
	words := strings.Fields(text)
	var chunks []string
	var cur strings.Builder
	for _, w := range words {
		if cur.Len() > 0 && cur.Len()+1+len(w) > maxLen {
			chunks = append(chunks, cur.String())
			cur.Reset()
		}
		if cur.Len() > 0 {
			cur.WriteByte(' ')
		}
		cur.WriteString(w)
	}
	if cur.Len() > 0 {
		chunks = append(chunks, cur.String())
	}
	return chunks
}

var commonPhonetics = map[string][]string{
	"a": {"/ə/", "/eɪ/"}, "an": {"/ən/", "/æn/"}, "the": {"/ðə/", "/ðiː/"}, "and": {"/ænd/", "/ənd/"},
	"or": {"/ɔːr/"}, "but": {"/bʌt/"}, "to": {"/tuː/", "/tə/"}, "of": {"/ʌv/"},
	"in": {"/ɪn/"}, "on": {"/ɑːn/"}, "at": {"/æt/"}, "for": {"/fɔːr/"},
	"with": {"/wɪð/", "/wɪθ/"}, "by": {"/baɪ/"}, "from": {"/frʌm/"},
	"is": {"/ɪz/"}, "are": {"/ɑːr/"}, "was": {"/wʌz/"}, "were": {"/wɜːr/"}, "be": {"/biː/"},
	"have": {"/hæv/"}, "has": {"/hæz/"}, "had": {"/hæd/"}, "do": {"/duː/"}, "does": {"/dʌz/"},
	"did": {"/dɪd/"}, "will": {"/wɪl/"}, "would": {"/wʊd/"}, "can": {"/kæn/"}, "could": {"/kʊd/"},
	"should": {"/ʃʊd/"}, "i": {"/aɪ/"}, "you": {"/juː/"}, "we": {"/wiː/"}, "they": {"/ðeɪ/"},
	"he": {"/hiː/"}, "she": {"/ʃiː/"}, "it": {"/ɪt/"}, "my": {"/maɪ/"}, "our": {"/aʊər/"},
	"your": {"/jʊr/"}, "their": {"/ðɛr/"}, "this": {"/ðɪs/"}, "that": {"/ðæt/"},
	"let's": {"/lɛts/"}, "don't": {"/doʊnt/"}, "won't": {"/woʊnt/"}, "can't": {"/kænt/"},
	"didn't": {"/ˈdɪdənt/"}, "i'm": {"/aɪm/"}, "it's": {"/ɪts/"}, "we're": {"/wɪr/"},
	"you're": {"/jʊr/"}, "they're": {"/ðɛr/"}, "before": {"/bɪˈfɔːr/"}, "after": {"/ˈæftər/"},
	"into": {"/ˈɪntuː/"}, "about": {"/əˈbaʊt/"}, "last": {"/læst/"}, "week": {"/wiːk/"},
	"read": {"/riːd/", "/rɛd/"}, "live": {"/lɪv/", "/laɪv/"}, "lead": {"/liːd/", "/lɛd/"},
	"either": {"/ˈiːðər/", "/ˈaɪðər/"}, "neither": {"/ˈniːðər/", "/ˈnaɪðər/"},
	"data": {"/ˈdeɪtə/", "/ˈdætə/"}, "often": {"/ˈɔːfən/", "/ˈɔːftən/"},
	"route": {"/ruːt/", "/raʊt/"}, "schedule": {"/ˈskɛdʒuːl/", "/ˈʃɛdʒuːl/"},
	"present": {"/ˈprɛzənt/", "/prɪˈzɛnt/"}, "record": {"/ˈrɛkərd/", "/rɪˈkɔːrd/"},
	"project": {"/ˈprɑːdʒɛkt/", "/prəˈdʒɛkt/"}, "close": {"/kloʊs/", "/kloʊz/"},
	"use": {"/juːz/", "/juːs/"}, "wind": {"/wɪnd/", "/waɪnd/"},
}

func cleanTokenWord(raw string) string {
	return strings.TrimFunc(strings.ToLower(raw), func(r rune) bool {
		return !unicode.IsLetter(r) && r != '\'' && r != '’'
	})
}

func dedupeStrings(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, s := range items {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func (a *API) handlePronounce(w http.ResponseWriter, r *http.Request) {
	var req models.TranslateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	text := strings.TrimSpace(req.Text)
	if text == "" {
		writeJSON(w, http.StatusOK, models.PronounceResponse{
			Words: []models.WordPronunciation{},
			Lines: []models.PronounceLine{},
		})
		return
	}
	if len(text) > 5000 {
		writeError(w, http.StatusBadRequest, "text is too long (max 5000 characters)")
		return
	}

	rawLines := strings.Split(req.Text, "\n")
	rawTokens := strings.Fields(text)
	uniqueMissing := make([]string, 0)
	seen := make(map[string]bool)
	phoneticMap := make(map[string][]string)

	for _, tok := range rawTokens {
		clean := strings.ReplaceAll(cleanTokenWord(tok), "’", "'")
		if clean == "" || seen[clean] {
			continue
		}
		seen[clean] = true

		if list, ok := commonPhonetics[clean]; ok {
			phoneticMap[clean] = list
			continue
		}

		var cached string
		err := a.db.QueryRowContext(r.Context(), `SELECT phonetic FROM word_phonetics WHERE word = ?`, clean).Scan(&cached)
		if err == nil && cached != "" {
			phoneticMap[clean] = dedupeStrings(strings.Split(cached, "|"))
			continue
		}
		uniqueMissing = append(uniqueMissing, clean)
	}

	if len(uniqueMissing) > 0 {
		var mu sync.Mutex
		var wg sync.WaitGroup
		sem := make(chan struct{}, 6)

		for _, word := range uniqueMissing {
			wg.Add(1)
			go func(wStr string) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				list := dedupeStrings(a.phoneticFn(r.Context(), wStr))
				if len(list) == 0 {
					list = []string{"/" + wStr + "/"}
				}
				mu.Lock()
				phoneticMap[wStr] = list
				mu.Unlock()

				_, _ = a.db.ExecContext(r.Context(),
					`INSERT OR IGNORE INTO word_phonetics (word, phonetic) VALUES (?, ?)`, wStr, strings.Join(list, "|"))
			}(word)
		}
		wg.Wait()
	}

	buildWord := func(tok string) models.WordPronunciation {
		clean := strings.ReplaceAll(cleanTokenWord(tok), "’", "'")
		var phonetics, respellings []string
		primaryIPA := ""
		primaryRespelling := ""

		if clean != "" {
			phonetics = phoneticMap[clean]
			for _, ipa := range phonetics {
				respellings = append(respellings, ipaToRespelling(ipa, clean))
			}
			respellings = dedupeStrings(respellings)
			if len(phonetics) > 0 {
				primaryIPA = phonetics[0]
			}
			if len(respellings) > 0 {
				primaryRespelling = respellings[0]
			}
		}

		return models.WordPronunciation{
			Word:        tok,
			CleanWord:   clean,
			Phonetic:    primaryIPA,
			Phonetics:   phonetics,
			Respelling:  primaryRespelling,
			Respellings: respellings,
		}
	}

	result := make([]models.WordPronunciation, 0, len(rawTokens))
	for _, tok := range rawTokens {
		result = append(result, buildWord(tok))
	}

	linesOut := make([]models.PronounceLine, 0, len(rawLines))
	for _, rawLine := range rawLines {
		trimmedLine := strings.TrimSpace(rawLine)
		if trimmedLine == "" {
			continue
		}
		lineTokens := strings.Fields(trimmedLine)
		lineWords := make([]models.WordPronunciation, 0, len(lineTokens))
		for _, tok := range lineTokens {
			lineWords = append(lineWords, buildWord(tok))
		}
		linesOut = append(linesOut, models.PronounceLine{
			Line:  trimmedLine,
			Words: lineWords,
		})
	}

	writeJSON(w, http.StatusOK, models.PronounceResponse{
		Words: result,
		Lines: linesOut,
	})
}

func fetchWordPhonetics(ctx context.Context, word string) []string {
	lookup := strings.Split(word, "'")[0]
	if lookup == "" {
		return nil
	}
	endpoint := "https://api.dictionaryapi.dev/api/v2/entries/en/" + url.PathEscape(lookup)
	reqCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return nil
	}
	defer resp.Body.Close()

	var entries []struct {
		Phonetic  string `json:"phonetic"`
		Phonetics []struct {
			Text  string `json:"text"`
			Audio string `json:"audio"`
		} `json:"phonetics"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil || len(entries) == 0 {
		return nil
	}

	var usList, otherList []string
	for _, entry := range entries {
		for _, ph := range entry.Phonetics {
			if ph.Text == "" {
				continue
			}
			if strings.Contains(ph.Audio, "-us") {
				usList = append(usList, ph.Text)
			} else {
				otherList = append(otherList, ph.Text)
			}
		}
		if entry.Phonetic != "" {
			otherList = append(otherList, entry.Phonetic)
		}
	}

	combined := append(usList, otherList...)
	return dedupeStrings(combined)
}

var ipaReplacer = strings.NewReplacer(
	"tʃ", "ch",
	"dʒ", "j",
	"aɪ", "y",
	"ʌɪ", "y",
	"aʊ", "ow",
	"eɪ", "ay",
	"oʊ", "oh",
	"əʊ", "oh",
	"ɔɪ", "oy",
	"ɔː", "aw",
	"ɑː", "ah",
	"iː", "ee",
	"uː", "oo",
	"ɜː", "er",
	"ər", "er",
	"ɪr", "eer",
	"ɛr", "air",
	"ɔr", "or",
	"ɑr", "ar",
	"ŋ", "ng",
	"ʃ", "sh",
	"ʒ", "zh",
	"θ", "th",
	"ð", "th",
	"j", "y",
	"ɪ", "i",
	"ɛ", "eh",
	"æ", "a",
	"ʌ", "uh",
	"ə", "uh",
	"ʊ", "uu",
	"ɑ", "ah",
	"ɔ", "aw",
	"ɒ", "o",
	"i", "ee",
	"u", "oo",
	"ɡ", "g",
	"ː", "",
	"ˈ", "",
	"ˌ", "-",
)

func ipaToRespelling(ipa string, fallback string) string {
	trimmed := strings.Trim(ipa, "/[] ")
	if trimmed == "" {
		return fallback
	}
	res := ipaReplacer.Replace(trimmed)
	res = strings.Trim(res, "-")
	if res == "" {
		return fallback
	}
	// Uppercase stressed first syllable if primary stress marker was at start
	if strings.Contains(ipa, "ˈ") {
		parts := strings.Split(res, "-")
		if len(parts) > 0 {
			parts[0] = strings.ToUpper(parts[0])
		}
		return strings.Join(parts, "-")
	}
	return res
}

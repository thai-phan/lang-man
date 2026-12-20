package vocabulary

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

var ErrNotFound = errors.New("word not found")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func parseSessions(raw string) []int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []int{}
	}
	out := make([]int, 0)
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if n, err := strconv.Atoi(part); err == nil {
			out = append(out, n)
		}
	}
	return out
}

// List returns vocabulary summaries ordered by word, optionally filtered by search, chapter, and source.
func (r *Repository) List(ctx context.Context, search, chapter, source, pos string, limit, offset int) (WordListResponse, error) {
	var clauses []string
	var args []any

	if q := strings.TrimSpace(search); q != "" {
		like := "%" + q + "%"
		clauses = append(clauses, "(word LIKE ? OR definition LIKE ? OR etymology LIKE ?)")
		args = append(args, like, like, like)
	}
	if ch := strings.TrimSpace(chapter); ch != "" && ch != "All" {
		clauses = append(clauses, "chapter = ?")
		args = append(args, ch)
	}
	if src := strings.TrimSpace(source); src != "" && src != "All" {
		clauses = append(clauses, "source = ?")
		args = append(args, src)
	}

	if p := strings.TrimSpace(pos); p != "" && p != "All" {
		clauses = append(clauses, "pos = ?")
		args = append(args, p)
	}

	where := ""
	if len(clauses) > 0 {
		where = " WHERE " + strings.Join(clauses, " AND ")
	}

	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	if offset < 0 {
		offset = 0
	}

	query := "SELECT id, word, pos, respelling, pronunciation, definition, meaning_vi, chapter, source FROM vocabulary" + where + " ORDER BY word ASC LIMIT ? OFFSET ?"
	queryArgs := append(append([]any{}, args...), limit+1, offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return WordListResponse{}, err
	}
	defer rows.Close()

	words := make([]WordSummary, 0, limit)
	for rows.Next() {
		var item WordSummary
		if err := rows.Scan(&item.ID, &item.Word, &item.Pos, &item.Respelling, &item.Pronunciation, &item.Definition, &item.MeaningVi, &item.Chapter, &item.Source); err != nil {
			return WordListResponse{}, err
		}
		words = append(words, item)
	}
	if err := rows.Err(); err != nil {
		return WordListResponse{}, err
	}

	hasMore := len(words) > limit
	if hasMore {
		words = words[:limit]
	}

	return WordListResponse{Words: words, HasMore: hasMore}, nil
}

// GetByWord loads a single vocabulary word with its examples.
func (r *Repository) GetByWord(ctx context.Context, word string) (Word, error) {
	word = strings.ToLower(strings.TrimSpace(word))

	var item Word
	var sessions, defsJSON string
	err := r.db.QueryRowContext(ctx, `
		SELECT id, word, pos, respelling, pronunciation, definition, meaning_vi, definitions_json, etymology, word_date, chapter, sessions, source, created_at
		FROM vocabulary WHERE word = ?
	`, word).Scan(
		&item.ID, &item.Word, &item.Pos, &item.Respelling, &item.Pronunciation, &item.Definition,
		&item.MeaningVi, &defsJSON, &item.Etymology, &item.WordDate, &item.Chapter, &sessions, &item.Source, &item.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Word{}, ErrNotFound
	}
	if err != nil {
		return Word{}, err
	}
	item.Sessions = parseSessions(sessions)
	if err := json.Unmarshal([]byte(defsJSON), &item.Definitions); err != nil || item.Definitions == nil {
		item.Definitions = []string{}
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, text, type FROM vocabulary_examples
		WHERE vocabulary_id = ? ORDER BY sort_order ASC, id ASC
	`, item.ID)
	if err != nil {
		return Word{}, err
	}
	defer rows.Close()

	item.Examples = make([]Example, 0)
	for rows.Next() {
		var ex Example
		if err := rows.Scan(&ex.ID, &ex.Text, &ex.Type); err != nil {
			return Word{}, err
		}
		item.Examples = append(item.Examples, ex)
	}
	return item, rows.Err()
}

// Chapters returns chapter names with word counts.
func (r *Repository) Chapters(ctx context.Context) ([]ChapterCount, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT chapter, COUNT(*) FROM vocabulary
		WHERE chapter != '' GROUP BY chapter ORDER BY MIN(id) ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ChapterCount, 0)
	for rows.Next() {
		var item ChapterCount
		if err := rows.Scan(&item.Chapter, &item.Count); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// PosCounts returns part-of-speech values with word counts, most common first.
func (r *Repository) PosCounts(ctx context.Context) ([]PosCount, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT pos, COUNT(*) FROM vocabulary
		WHERE pos != '' GROUP BY pos ORDER BY COUNT(*) DESC, pos ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]PosCount, 0)
	for rows.Next() {
		var item PosCount
		if err := rows.Scan(&item.Pos, &item.Count); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// Stats returns vocabulary totals.
func (r *Repository) Stats(ctx context.Context) (Stats, error) {
	var s Stats
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM vocabulary`).Scan(&s.TotalWords); err != nil {
		return Stats{}, err
	}
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM vocabulary_examples`).Scan(&s.TotalExamples); err != nil {
		return Stats{}, err
	}
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(DISTINCT chapter) FROM vocabulary WHERE chapter != ''`).Scan(&s.TotalChapters); err != nil {
		return Stats{}, err
	}
	return s, nil
}

package idiom

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"strings"
)

// ErrNotFound is returned when an idiom does not exist.
var ErrNotFound = errors.New("idiom not found")

// ErrDuplicate is returned when an idiom with the same phrase already exists.
var ErrDuplicate = errors.New("idiom already exists")

// Repository provides persistence for idioms and their learning progress.
type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

const selectIdiomWithProgress = `
	SELECT
		i.id, i.phrase, i.meaning_en, i.meaning_vi, i.literal_meaning,
		i.example_en, i.example_vi, i.category, i.difficulty, i.origin, i.created_at,
		p.idiom_id, p.status, p.repetitions, p.ease_factor, p.interval_days,
		p.next_review_at, p.last_reviewed_at, p.correct_count, p.wrong_count, p.is_favorite
	FROM idioms i
	JOIN user_progress p ON p.idiom_id = i.id
`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanIdiomWithProgress(s rowScanner) (IdiomWithProgress, error) {
	var item IdiomWithProgress
	var nextReview, lastReviewed sql.NullTime
	var favInt int
	if err := s.Scan(
		&item.ID, &item.Phrase, &item.MeaningEN, &item.MeaningVI, &item.LiteralMeaning,
		&item.ExampleEN, &item.ExampleVI, &item.Category, &item.Difficulty, &item.Origin, &item.CreatedAt,
		&item.IdiomID, &item.Status, &item.Repetitions, &item.EaseFactor, &item.IntervalDays,
		&nextReview, &lastReviewed, &item.CorrectCount, &item.WrongCount, &favInt,
	); err != nil {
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

// List returns idioms joined with progress, optionally filtered.
func (r *Repository) List(ctx context.Context, f Filters) ([]IdiomWithProgress, error) {
	var clauses []string
	var args []any

	if f.Category != "" && f.Category != "All" {
		clauses = append(clauses, "i.category = ?")
		args = append(args, f.Category)
	}
	if f.Difficulty != "" && f.Difficulty != "All" {
		clauses = append(clauses, "i.difficulty = ?")
		args = append(args, f.Difficulty)
	}
	if f.Status != "" && f.Status != "All" {
		clauses = append(clauses, "p.status = ?")
		args = append(args, f.Status)
	}
	if f.Favorite {
		clauses = append(clauses, "p.is_favorite = 1")
	}
	if f.Due {
		clauses = append(clauses, "(p.next_review_at IS NULL OR p.next_review_at <= CURRENT_TIMESTAMP)")
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		clauses = append(clauses, "(i.phrase LIKE ? OR i.meaning_en LIKE ? OR i.meaning_vi LIKE ? OR i.example_en LIKE ?)")
		args = append(args, like, like, like, like)
	}

	query := selectIdiomWithProgress
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY i.id ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]IdiomWithProgress, 0)
	for rows.Next() {
		item, err := scanIdiomWithProgress(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// GetByID loads a single idiom with its progress.
func (r *Repository) GetByID(ctx context.Context, id int64) (IdiomWithProgress, error) {
	row := r.db.QueryRowContext(ctx, selectIdiomWithProgress+" WHERE i.id = ?", id)
	item, err := scanIdiomWithProgress(row)
	if errors.Is(err, sql.ErrNoRows) {
		return item, ErrNotFound
	}
	return item, err
}

// Create inserts a new idiom and initializes its progress row.
func (r *Repository) Create(ctx context.Context, req CreateIdiomRequest) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		INSERT INTO idioms (phrase, meaning_en, meaning_vi, literal_meaning, example_en, example_vi, category, difficulty, origin)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, req.Phrase, req.MeaningEN, req.MeaningVI, req.LiteralMeaning, req.ExampleEN, req.ExampleVI, req.Category, req.Difficulty, req.Origin)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, ErrDuplicate
		}
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO user_progress (idiom_id, status, repetitions, ease_factor, interval_days)
		VALUES (?, 'new', 0, 2.5, 0)
	`, id); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

// ToggleFavorite flips the favorite flag for an idiom.
func (r *Repository) ToggleFavorite(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE user_progress
		SET is_favorite = CASE WHEN is_favorite = 1 THEN 0 ELSE 1 END
		WHERE idiom_id = ?
	`, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// GetProgress loads the SRS progress for an idiom.
func (r *Repository) GetProgress(ctx context.Context, id int64) (Progress, error) {
	var p Progress
	p.IdiomID = id
	err := r.db.QueryRowContext(ctx, `
		SELECT status, repetitions, ease_factor, interval_days, correct_count, wrong_count, is_favorite
		FROM user_progress
		WHERE idiom_id = ?
	`, id).Scan(&p.Status, &p.Repetitions, &p.EaseFactor, &p.IntervalDays, &p.CorrectCount, &p.WrongCount, &p.IsFavorite)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

// UpdateProgress persists the updated SRS state for an idiom.
func (r *Repository) UpdateProgress(ctx context.Context, p Progress) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE user_progress
		SET status = ?, repetitions = ?, ease_factor = ?, interval_days = ?,
		    next_review_at = ?, last_reviewed_at = ?, correct_count = ?, wrong_count = ?
		WHERE idiom_id = ?
	`, p.Status, p.Repetitions, p.EaseFactor, p.IntervalDays, p.NextReviewAt, p.LastReviewedAt, p.CorrectCount, p.WrongCount, p.IdiomID)
	return err
}

// Stats aggregates learning statistics.
func (r *Repository) Stats(ctx context.Context) (Stats, error) {
	var stats Stats
	var totalCorrect, totalWrong int
	err := r.db.QueryRowContext(ctx, `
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
	`).Scan(
		&stats.TotalIdioms,
		&stats.MasteredCount,
		&stats.LearningCount,
		&stats.NewCount,
		&stats.FavoriteCount,
		&stats.DueCount,
		&totalCorrect,
		&totalWrong,
	)
	if err != nil {
		return stats, err
	}
	stats.TotalReviews = totalCorrect + totalWrong
	if stats.TotalReviews > 0 {
		stats.AccuracyRate = math.Round((float64(totalCorrect)/float64(stats.TotalReviews))*1000) / 10
	}
	return stats, nil
}

// DetectInText returns idioms whose phrase appears in text (case-insensitive).
func (r *Repository) DetectInText(ctx context.Context, text string) ([]IdiomWithProgress, error) {
	rows, err := r.db.QueryContext(ctx, selectIdiomWithProgress)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lower := strings.ToLower(text)
	matches := make([]IdiomWithProgress, 0)
	for rows.Next() {
		item, err := scanIdiomWithProgress(rows)
		if err != nil {
			continue
		}
		if strings.Contains(lower, strings.ToLower(item.Phrase)) {
			matches = append(matches, item)
		}
	}
	return matches, rows.Err()
}

// QuizPool loads lightweight idioms for quiz generation, optionally by category.
func (r *Repository) QuizPool(ctx context.Context, category string) ([]Idiom, error) {
	query := `SELECT id, phrase, meaning_en, meaning_vi, example_en, category FROM idioms`
	var args []any
	if category != "" && category != "All" {
		query += ` WHERE category = ?`
		args = append(args, category)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pool := make([]Idiom, 0)
	for rows.Next() {
		var item Idiom
		if err := rows.Scan(&item.ID, &item.Phrase, &item.MeaningEN, &item.MeaningVI, &item.ExampleEN, &item.Category); err != nil {
			return nil, err
		}
		pool = append(pool, item)
	}
	return pool, rows.Err()
}

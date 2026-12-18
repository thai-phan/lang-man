package idiom

import "time"

type Idiom struct {
	ID             int64     `json:"id"`
	Phrase         string    `json:"phrase"`
	MeaningEN      string    `json:"meaning_en"`
	MeaningVI      string    `json:"meaning_vi"`
	LiteralMeaning string    `json:"literal_meaning"`
	ExampleEN      string    `json:"example_en"`
	ExampleVI      string    `json:"example_vi"`
	Category       string    `json:"category"`
	Difficulty     string    `json:"difficulty"`
	Origin         string    `json:"origin"`
	CreatedAt      time.Time `json:"created_at"`
}

type Progress struct {
	IdiomID        int64      `json:"idiom_id"`
	Status         string     `json:"status"` // new, learning, mastered
	Repetitions    int        `json:"repetitions"`
	EaseFactor     float64    `json:"ease_factor"`
	IntervalDays   int        `json:"interval_days"`
	NextReviewAt   *time.Time `json:"next_review_at"`
	LastReviewedAt *time.Time `json:"last_reviewed_at"`
	CorrectCount   int        `json:"correct_count"`
	WrongCount     int        `json:"wrong_count"`
	IsFavorite     bool       `json:"is_favorite"`
}

type IdiomWithProgress struct {
	Idiom
	Progress
}

type Stats struct {
	TotalIdioms   int     `json:"total_idioms"`
	MasteredCount int     `json:"mastered_count"`
	LearningCount int     `json:"learning_count"`
	NewCount      int     `json:"new_count"`
	FavoriteCount int     `json:"favorite_count"`
	DueCount      int     `json:"due_count"`
	TotalReviews  int     `json:"total_reviews"`
	AccuracyRate  float64 `json:"accuracy_rate"`
}

type CreateIdiomRequest struct {
	Phrase         string `json:"phrase"`
	MeaningEN      string `json:"meaning_en"`
	MeaningVI      string `json:"meaning_vi"`
	LiteralMeaning string `json:"literal_meaning"`
	ExampleEN      string `json:"example_en"`
	ExampleVI      string `json:"example_vi"`
	Category       string `json:"category"`
	Difficulty     string `json:"difficulty"`
	Origin         string `json:"origin"`
}

type ReviewRequest struct {
	Quality string `json:"quality"` // again, hard, good, easy
}

// Filters narrows down the idiom listing query.
type Filters struct {
	Category   string
	Difficulty string
	Status     string
	Search     string
	Favorite   bool
	Due        bool
}

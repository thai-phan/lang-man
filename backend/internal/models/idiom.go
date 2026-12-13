package models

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

type ReviewRequest struct {
	Quality string `json:"quality"` // again, hard, good, easy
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

type QuizOption struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
}

type QuizQuestion struct {
	IdiomID   int64        `json:"idiom_id"`
	Prompt    string       `json:"prompt"`
	SubPrompt string       `json:"sub_prompt"`
	Type      string       `json:"type"` // meaning_vi, meaning_en, fill_blank
	Options   []QuizOption `json:"options"`
	AnswerID  int64        `json:"answer_id"`
	Phrase    string       `json:"phrase"`
	ExampleEN string       `json:"example_en"`
	MeaningVI string       `json:"meaning_vi"`
}

type TranslateRequest struct {
	Text string `json:"text"`
}

type TranslateResponse struct {
	SourceText     string              `json:"source_text"`
	TranslatedText string              `json:"translated_text"`
	DetectedIdioms []IdiomWithProgress `json:"detected_idioms"`
}

type WordPronunciation struct {
	Word        string   `json:"word"`
	CleanWord   string   `json:"clean_word"`
	Phonetic    string   `json:"phonetic"`
	Phonetics   []string `json:"phonetics"`
	Respelling  string   `json:"respelling"`
	Respellings []string `json:"respellings"`
}

type PronounceLine struct {
	Line  string              `json:"line"`
	Words []WordPronunciation `json:"words"`
}

type PronounceResponse struct {
	Words []WordPronunciation `json:"words"`
	Lines []PronounceLine     `json:"lines"`
}


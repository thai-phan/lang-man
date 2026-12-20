package vocabulary

import "time"

type Example struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
	Type string `json:"type"`
}

type Word struct {
	ID            int64     `json:"id"`
	Word          string    `json:"word"`
	Pos           string    `json:"pos"`
	Respelling    string    `json:"respelling"`
	Pronunciation string    `json:"pronunciation"`
	Definition    string    `json:"definition"`
	MeaningVi     string    `json:"meaning_vi"`
	Definitions   []string  `json:"definitions"`
	Etymology     string    `json:"etymology"`
	WordDate      string    `json:"word_date"`
	Chapter       string    `json:"chapter"`
	Sessions      []int     `json:"sessions"`
	Source        string    `json:"source"`
	Examples      []Example `json:"examples"`
	CreatedAt     time.Time `json:"created_at"`
}

type WordSummary struct {
	ID            int64  `json:"id"`
	Word          string `json:"word"`
	Pos           string `json:"pos"`
	Respelling    string `json:"respelling"`
	Pronunciation string `json:"pronunciation"`
	Definition    string `json:"definition"`
	MeaningVi     string `json:"meaning_vi"`
	Chapter       string `json:"chapter"`
	Source        string `json:"source"`
}

type WordListResponse struct {
	Words   []WordSummary `json:"words"`
	HasMore bool          `json:"has_more"`
}

type ChapterCount struct {
	Chapter string `json:"chapter"`
	Count   int    `json:"count"`
}

type PosCount struct {
	Pos   string `json:"pos"`
	Count int    `json:"count"`
}

type Stats struct {
	TotalWords    int `json:"total_words"`
	TotalExamples int `json:"total_examples"`
	TotalChapters int `json:"total_chapters"`
}

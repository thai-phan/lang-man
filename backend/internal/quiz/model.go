package quiz

import "errors"

type Option struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
}

type Question struct {
	IdiomID   int64    `json:"idiom_id"`
	Prompt    string   `json:"prompt"`
	SubPrompt string   `json:"sub_prompt"`
	Type      string   `json:"type"` // meaning_vi, phrase_match
	Options   []Option `json:"options"`
	AnswerID  int64    `json:"answer_id"`
	Phrase    string   `json:"phrase"`
	ExampleEN string   `json:"example_en"`
	MeaningVI string   `json:"meaning_vi"`
}

// ErrNotEnoughIdioms is returned when the pool has fewer than 4 idioms.
var ErrNotEnoughIdioms = errors.New("need at least 4 idioms to generate a quiz")

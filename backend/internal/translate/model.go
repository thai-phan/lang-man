package translate

import (
	"context"

	"lang-man/internal/ai"
	"lang-man/internal/idiom"
)

type TranslateRequest struct {
	Text string `json:"text"`
	ai.ChatConfig
}

type TranslateResponse struct {
	SourceText     string                    `json:"source_text"`
	TranslatedText string                    `json:"translated_text"`
	DetectedIdioms []idiom.IdiomWithProgress `json:"detected_idioms"`
	Provider       string                    `json:"provider,omitempty"`
	Model          string                    `json:"model,omitempty"`
}

// Translator translates English text to Vietnamese.
type Translator func(ctx context.Context, text string) (string, error)

// IdiomDetector detects idioms inside a block of English text.
type IdiomDetector func(ctx context.Context, text string) ([]idiom.IdiomWithProgress, error)

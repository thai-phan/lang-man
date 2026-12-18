package translate

import (
	"context"
	"errors"
	"strings"

	"lang-man/internal/ai"
	"lang-man/internal/idiom"
)

const translateSystemPrompt = `You are a precise English-to-Vietnamese translator for an American English learning app.
Translate the user's English text into natural, clear Vietnamese, preserving line breaks and tone.
Output ONLY the Vietnamese translation, without explanations, quotes, or extra commentary.`

// ErrInvalidConfig indicates missing/invalid provider, model, or API key configuration.
var ErrInvalidConfig = errors.New("invalid provider configuration")

// Service coordinates English-to-Vietnamese translation and idiom detection.
type Service struct {
	translate   Translator
	detectIdiom IdiomDetector
	aiDefaults  ai.ServerDefaults
	chatRunner  ai.ChatRunner
}

func NewService(translate Translator, detectIdiom IdiomDetector) *Service {
	return &Service{
		translate:   translate,
		detectIdiom: detectIdiom,
		chatRunner:  ai.CallChatCompletions,
	}
}

// WithAI configures LLM provider defaults and chat runner for OpenAI-compatible providers.
func (s *Service) WithAI(defaults ai.ServerDefaults, runner ai.ChatRunner) *Service {
	s.aiDefaults = defaults
	if runner != nil {
		s.chatRunner = runner
	}
	return s
}

func (s *Service) TranslateText(ctx context.Context, text string) (TranslateResponse, error) {
	return s.TranslateWithOptions(ctx, TranslateRequest{Text: text})
}

func (s *Service) TranslateWithOptions(ctx context.Context, req TranslateRequest) (TranslateResponse, error) {
	text := strings.TrimSpace(req.Text)
	cfg, preset, err := s.aiDefaults.ResolveContext(ctx, req.ChatConfig)
	if err != nil {
		return TranslateResponse{}, errors.Join(ErrInvalidConfig, err)
	}

	var translated string
	if preset.Kind == "openai_compat" {
		translated, err = s.chatRunner(ctx, cfg, translateSystemPrompt, text)
	} else {
		translated, err = s.translate(ctx, text)
	}
	if err != nil {
		return TranslateResponse{}, err
	}

	var detected []idiom.IdiomWithProgress
	if s.detectIdiom != nil {
		var detectErr error
		detected, detectErr = s.detectIdiom(ctx, text)
		if detectErr != nil {
			detected = []idiom.IdiomWithProgress{}
		}
	}
	if detected == nil {
		detected = []idiom.IdiomWithProgress{}
	}

	return TranslateResponse{
		SourceText:     text,
		TranslatedText: translated,
		DetectedIdioms: detected,
		Provider:       cfg.Provider,
		Model:          cfg.Model,
	}, nil
}

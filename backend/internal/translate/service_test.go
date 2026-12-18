package translate

import (
	"context"
	"strings"
	"testing"

	"lang-man/internal/ai"
	"lang-man/internal/idiom"
)

func TestTranslateServiceAndChunking(t *testing.T) {
	svc := NewService(
		func(_ context.Context, text string) (string, error) {
			return "VI: " + text, nil
		},
		func(_ context.Context, _ string) ([]idiom.IdiomWithProgress, error) {
			return []idiom.IdiomWithProgress{{Idiom: idiom.Idiom{ID: 1, Phrase: "Break the ice"}}}, nil
		},
	).WithAI(ai.ServerDefaults{Provider: "mymemory"}, nil)

	resp, err := svc.TranslateText(context.Background(), "Let's break the ice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.TranslatedText != "VI: Let's break the ice" {
		t.Fatalf("unexpected translated text: %s", resp.TranslatedText)
	}
	if len(resp.DetectedIdioms) != 1 {
		t.Fatalf("expected 1 detected idiom, got %d", len(resp.DetectedIdioms))
	}

	long := strings.Repeat("hello ", 100)
	chunks := splitIntoChunks(strings.TrimSpace(long), 60)
	if len(chunks) < 2 {
		t.Fatalf("expected long text to split into chunks, got %d", len(chunks))
	}
	for _, c := range chunks {
		if len(c) > 60 {
			t.Fatalf("chunk exceeded maxLen: %d", len(c))
		}
	}
}

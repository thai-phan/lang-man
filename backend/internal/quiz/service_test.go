package quiz

import (
	"context"
	"errors"
	"math/rand"
	"testing"

	"lang-man/internal/idiom"
)

func TestServiceGenerate(t *testing.T) {
	sample := []idiom.Idiom{
		{ID: 1, Phrase: "Break the ice", MeaningEN: "Start conversation", MeaningVI: "Phá băng", ExampleEN: "Ex 1"},
		{ID: 2, Phrase: "Cut corners", MeaningEN: "Skip steps", MeaningVI: "Làm ẩu", ExampleEN: "Ex 2"},
		{ID: 3, Phrase: "Hit the sack", MeaningEN: "Go to sleep", MeaningVI: "Đi ngủ", ExampleEN: "Ex 3"},
		{ID: 4, Phrase: "Touch base", MeaningEN: "Check in", MeaningVI: "Liên lạc nhanh", ExampleEN: "Ex 4"},
	}

	svc := NewService(func(_ context.Context, _ string) ([]idiom.Idiom, error) {
		return sample, nil
	})

	questions, err := svc.Generate(context.Background(), "All", 3, rand.New(rand.NewSource(42)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(questions) != 3 {
		t.Fatalf("expected 3 questions, got %d", len(questions))
	}
	for _, q := range questions {
		if len(q.Options) != 4 {
			t.Fatalf("expected 4 options, got %d", len(q.Options))
		}
	}

	smallSvc := NewService(func(_ context.Context, _ string) ([]idiom.Idiom, error) {
		return sample[:2], nil
	})
	if _, err := smallSvc.Generate(context.Background(), "All", 2, rand.New(rand.NewSource(1))); !errors.Is(err, ErrNotEnoughIdioms) {
		t.Fatalf("expected ErrNotEnoughIdioms, got %v", err)
	}
}

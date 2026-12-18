package idiom

import (
	"testing"
	"time"
)

func TestComputeNextReview(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	t.Run("easy reviews master the idiom", func(t *testing.T) {
		p := Progress{IdiomID: 1, EaseFactor: 2.5, Status: "new"}
		for i := 0; i < 2; i++ {
			var err error
			p, err = ComputeNextReview(p, "easy", now)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		}
		if p.Status != "mastered" {
			t.Fatalf("expected mastered, got %s", p.Status)
		}
		if p.Repetitions != 2 {
			t.Fatalf("expected 2 repetitions, got %d", p.Repetitions)
		}
	})

	t.Run("again resets repetitions and lowers ease", func(t *testing.T) {
		p := Progress{IdiomID: 1, EaseFactor: 2.5, Repetitions: 3, IntervalDays: 10, Status: "mastered"}
		p, err := ComputeNextReview(p, "again", now)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.Repetitions != 0 || p.IntervalDays != 0 || p.WrongCount != 1 {
			t.Fatalf("unexpected progress: %+v", p)
		}
		if p.EaseFactor >= 2.5 {
			t.Fatalf("expected ease factor to decrease, got %v", p.EaseFactor)
		}
		if p.NextReviewAt == nil || !p.NextReviewAt.Equal(now.Add(10*time.Minute)) {
			t.Fatalf("expected next review in 10 minutes, got %v", p.NextReviewAt)
		}
	})

	t.Run("invalid quality returns error", func(t *testing.T) {
		if _, err := ComputeNextReview(Progress{EaseFactor: 2.5}, "nope", now); err != ErrInvalidQuality {
			t.Fatalf("expected ErrInvalidQuality, got %v", err)
		}
	})
}

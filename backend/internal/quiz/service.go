package quiz

import (
	"context"
	"math/rand"

	"lang-man/internal/idiom"
)

// PoolProvider fetches candidate idioms for a given category.
type PoolProvider func(ctx context.Context, category string) ([]idiom.Idiom, error)

// Service generates multiple-choice quiz questions from an idiom pool.
type Service struct {
	pool PoolProvider
}

func NewService(pool PoolProvider) *Service {
	return &Service{pool: pool}
}

// Generate builds up to count multiple-choice questions for the category.
func (s *Service) Generate(ctx context.Context, category string, count int, rng *rand.Rand) ([]Question, error) {
	pool, err := s.pool(ctx, category)
	if err != nil {
		return nil, err
	}
	if len(pool) < 4 {
		pool, err = s.pool(ctx, "All")
		if err != nil {
			return nil, err
		}
	}
	if len(pool) < 4 {
		return nil, ErrNotEnoughIdioms
	}

	shuffled := make([]idiom.Idiom, len(pool))
	copy(shuffled, pool)
	rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	if count > len(shuffled) {
		count = len(shuffled)
	}

	questions := make([]Question, 0, count)
	for i := 0; i < count; i++ {
		target := shuffled[i]

		distractors := make([]idiom.Idiom, 0, len(pool)-1)
		for _, cand := range pool {
			if cand.ID != target.ID {
				distractors = append(distractors, cand)
			}
		}
		rng.Shuffle(len(distractors), func(a, b int) { distractors[a], distractors[b] = distractors[b], distractors[a] })
		distractors = distractors[:3]

		qType := "meaning_vi"
		if i%2 == 1 {
			qType = "phrase_match"
		}

		options := make([]Option, 0, 4)
		var prompt, subPrompt string
		if qType == "meaning_vi" {
			prompt = "What does \"" + target.Phrase + "\" mean?"
			subPrompt = target.ExampleEN
			options = append(options, Option{ID: target.ID, Label: target.MeaningVI})
			for _, d := range distractors {
				options = append(options, Option{ID: d.ID, Label: d.MeaningVI})
			}
		} else {
			prompt = "Which American idiom matches this meaning?"
			subPrompt = target.MeaningVI + " (" + target.MeaningEN + ")"
			options = append(options, Option{ID: target.ID, Label: target.Phrase})
			for _, d := range distractors {
				options = append(options, Option{ID: d.ID, Label: d.Phrase})
			}
		}

		rng.Shuffle(len(options), func(a, b int) { options[a], options[b] = options[b], options[a] })

		questions = append(questions, Question{
			IdiomID:   target.ID,
			Prompt:    prompt,
			SubPrompt: subPrompt,
			Type:      qType,
			Options:   options,
			AnswerID:  target.ID,
			Phrase:    target.Phrase,
			ExampleEN: target.ExampleEN,
			MeaningVI: target.MeaningVI,
		})
	}
	return questions, nil
}

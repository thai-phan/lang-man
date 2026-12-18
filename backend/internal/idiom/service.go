package idiom

import (
	"context"
	"strings"
	"time"
)

// Service implements idiom use cases on top of the repository.
type Service struct {
	repo *Repository
	now  func() time.Time
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) Stats(ctx context.Context) (Stats, error) {
	return s.repo.Stats(ctx)
}

func (s *Service) List(ctx context.Context, f Filters) ([]IdiomWithProgress, error) {
	return s.repo.List(ctx, f)
}

func (s *Service) Get(ctx context.Context, id int64) (IdiomWithProgress, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Create(ctx context.Context, req CreateIdiomRequest) (IdiomWithProgress, error) {
	req.Phrase = strings.TrimSpace(req.Phrase)
	req.MeaningEN = strings.TrimSpace(req.MeaningEN)
	req.MeaningVI = strings.TrimSpace(req.MeaningVI)
	req.ExampleEN = strings.TrimSpace(req.ExampleEN)
	req.ExampleVI = strings.TrimSpace(req.ExampleVI)

	if req.Category == "" {
		req.Category = "Everyday"
	}
	if req.Difficulty == "" {
		req.Difficulty = "Intermediate"
	}

	id, err := s.repo.Create(ctx, req)
	if err != nil {
		return IdiomWithProgress{}, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) ToggleFavorite(ctx context.Context, id int64) (IdiomWithProgress, error) {
	if err := s.repo.ToggleFavorite(ctx, id); err != nil {
		return IdiomWithProgress{}, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Review(ctx context.Context, id int64, quality string) (IdiomWithProgress, error) {
	p, err := s.repo.GetProgress(ctx, id)
	if err != nil {
		return IdiomWithProgress{}, err
	}
	now := s.now()
	updated, err := ComputeNextReview(p, quality, now)
	if err != nil {
		return IdiomWithProgress{}, err
	}
	updated.LastReviewedAt = &now
	if err := s.repo.UpdateProgress(ctx, updated); err != nil {
		return IdiomWithProgress{}, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) DetectInText(ctx context.Context, text string) ([]IdiomWithProgress, error) {
	return s.repo.DetectInText(ctx, text)
}

func (s *Service) QuizPool(ctx context.Context, category string) ([]Idiom, error) {
	return s.repo.QuizPool(ctx, category)
}

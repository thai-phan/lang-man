package idiom

import (
	"errors"
	"math"
	"strings"
	"time"
)

// ErrInvalidQuality is returned when a review quality is not recognized.
var ErrInvalidQuality = errors.New("quality must be one of: again, hard, good, easy")

// ComputeNextReview applies SM-2 inspired spaced repetition rules.
func ComputeNextReview(p Progress, quality string, now time.Time) (Progress, error) {
	switch strings.ToLower(quality) {
	case "again":
		p.Repetitions = 0
		p.IntervalDays = 0
		p.EaseFactor = math.Max(1.3, p.EaseFactor-0.2)
		p.WrongCount++
		next := now.Add(10 * time.Minute)
		p.NextReviewAt = &next
		p.Status = "learning"
	case "hard":
		if p.Repetitions == 0 {
			p.IntervalDays = 1
		} else {
			p.IntervalDays = max(1, int(math.Round(float64(p.IntervalDays)*1.2)))
		}
		p.Repetitions++
		p.EaseFactor = math.Max(1.3, p.EaseFactor-0.15)
		p.CorrectCount++
		next := now.Add(time.Duration(p.IntervalDays) * 24 * time.Hour)
		p.NextReviewAt = &next
		p.Status = "learning"
	case "good":
		switch p.Repetitions {
		case 0:
			p.IntervalDays = 1
		case 1:
			p.IntervalDays = 3
		default:
			p.IntervalDays = int(math.Round(float64(p.IntervalDays) * p.EaseFactor))
		}
		p.Repetitions++
		p.CorrectCount++
		next := now.Add(time.Duration(p.IntervalDays) * 24 * time.Hour)
		p.NextReviewAt = &next
		if p.Repetitions >= 3 && p.IntervalDays >= 6 {
			p.Status = "mastered"
		} else {
			p.Status = "learning"
		}
	case "easy":
		switch p.Repetitions {
		case 0:
			p.IntervalDays = 3
		case 1:
			p.IntervalDays = 6
		default:
			p.IntervalDays = int(math.Round(float64(p.IntervalDays) * p.EaseFactor * 1.3))
		}
		p.Repetitions++
		p.EaseFactor = math.Min(3.0, p.EaseFactor+0.15)
		p.CorrectCount++
		next := now.Add(time.Duration(p.IntervalDays) * 24 * time.Hour)
		p.NextReviewAt = &next
		if p.Repetitions >= 2 {
			p.Status = "mastered"
		} else {
			p.Status = "learning"
		}
	default:
		return p, ErrInvalidQuality
	}
	return p, nil
}

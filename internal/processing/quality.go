package processing

import (
	"example.com/skyframe-curation/internal/domain"
)

type Quality struct {
	Capture domain.Capture
	Score   float64
	Reasons []string
}

func Evaluate(capture domain.Capture) Quality {
	score := domain.CaptureScore(capture)
	return Quality{Capture: capture, Score: score, Reasons: domain.CandidateReasons(capture, score)}
}

func CandidateFrom(value Quality) domain.Candidate {
	return domain.Candidate{CaptureID: value.Capture.ID, Score: value.Score, Band: value.Capture.Filter, Reasons: append([]string(nil), value.Reasons...)}
}

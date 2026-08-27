package processing

import (
	"example.com/skyframe-curation/internal/domain"
	"fmt"
)

func ValidateAnalysis(session domain.Session, analysis domain.Analysis) error {
	if analysis.SessionID != session.ID {
		return fmt.Errorf("session mismatch: %w", domain.ErrInvalidInput)
	}
	if analysis.CaptureCount < 2 {
		return domain.ErrInsufficientCaptures
	}
	if analysis.Version < session.Version {
		return fmt.Errorf("stale analysis: %w", domain.ErrInvalidState)
	}
	for _, candidate := range analysis.Candidates {
		if candidate.Score < 65 {
			return fmt.Errorf("candidate score: %w", domain.ErrInvalidInput)
		}
	}
	return nil
}

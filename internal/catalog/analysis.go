package catalog

import (
	"context"
	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/processing"
	"fmt"
)

func (s *Service) AnalyzeSession(ctx context.Context, sessionID string) (domain.Analysis, error) {
	if err := s.contextError(ctx); err != nil {
		return domain.Analysis{}, err
	}
	session, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return domain.Analysis{}, err
	}
	if !domain.CanAnalyze(session.State) {
		return domain.Analysis{}, domain.ErrInvalidState
	}
	captures, err := s.repo.ListCaptures(ctx, sessionID)
	if err != nil {
		return domain.Analysis{}, err
	}
	if len(captures) < 2 {
		return domain.Analysis{}, domain.ErrInsufficientCaptures
	}
	if err := domain.Transition(&session, domain.StateAnalyzing); err != nil {
		return domain.Analysis{}, err
	}
	session.UpdatedAt = s.Clock()
	if err := s.repo.UpdateSession(ctx, session); err != nil {
		return domain.Analysis{}, err
	}
	analysis, err := s.processor.Analyze(ctx, session, captures)
	if err != nil {
		// If the request was canceled, do not perform any further writes:
		// the session must not transition back to collecting on behalf of a
		// client that already walked away. The repository will also refuse
		// canceled contexts, but we short-circuit here to avoid the metric
		// and event side effects below.
		if ctx.Err() != nil {
			return domain.Analysis{}, err
		}
		restoreErr := domain.RestoreCollecting(&session)
		if restoreErr == nil {
			session.UpdatedAt = s.Clock()
			_ = s.repo.UpdateSession(ctx, session)
		}
		return domain.Analysis{}, fmt.Errorf("process analysis: %w", err)
	}
	// Re-check the context before persisting so that a cancellation that
	// arrived during analysis does not result in a saved analysis.
	if err := ctx.Err(); err != nil {
		return domain.Analysis{}, err
	}
	if err := processing.ValidateAnalysis(session, analysis); err != nil {
		return domain.Analysis{}, err
	}
	if err := s.repo.SaveAnalysis(ctx, analysis); err != nil {
		return domain.Analysis{}, err
	}
	// Guard the transition write so that a cancellation between SaveAnalysis
	// and UpdateSession cannot leave the session in the analyzing state with
	// a persisted analysis. The repository will also refuse canceled contexts.
	if err := ctx.Err(); err != nil {
		return domain.Analysis{}, err
	}
	if err := domain.Transition(&session, domain.StateReviewing); err != nil {
		return domain.Analysis{}, err
	}
	session.CandidateCount = len(analysis.Candidates)
	session.UpdatedAt = s.Clock()
	if err := s.repo.UpdateSession(ctx, session); err != nil {
		return domain.Analysis{}, err
	}
	// Only record completion side effects for an active request.
	if err := ctx.Err(); err != nil {
		return domain.Analysis{}, err
	}
	s.metrics.Inc("analyses_completed")
	s.metrics.Add("candidates_found", int64(len(analysis.Candidates)))
	s.events.Record("analysis-completed", sessionID, processing.Explain(analysis))
	return analysis, nil
}
func (s *Service) GetAnalysis(ctx context.Context, sessionID string) (domain.Analysis, error) {
	return s.repo.GetAnalysis(ctx, sessionID)
}

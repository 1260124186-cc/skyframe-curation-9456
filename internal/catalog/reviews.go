package catalog

import (
	"context"
	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/store"
	"strings"
)

func (s *Service) ReviewSession(ctx context.Context, sessionID string, input domain.ReviewInput) (domain.Review, error) {
	if err := s.contextError(ctx); err != nil {
		return domain.Review{}, err
	}
	if err := input.Validate(); err != nil {
		return domain.Review{}, err
	}
	session, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return domain.Review{}, err
	}
	if !domain.CanReview(session.State) {
		return domain.Review{}, domain.ErrInvalidState
	}
	analysis, err := store.RequireAnalysis(ctx, s.repo, sessionID)
	if err != nil {
		return domain.Review{}, err
	}
	if analysis.Version != input.AnalysisVersion {
		return domain.Review{}, domain.ErrReviewMismatch
	}
	review := domain.Review{SessionID: sessionID, AnalysisVersion: analysis.Version, Reviewer: strings.TrimSpace(input.Reviewer), Approved: input.Approved, Notes: strings.TrimSpace(input.Notes), ReviewedAt: s.Clock()}
	if err := s.repo.SaveReview(ctx, review); err != nil {
		// A failed review handoff must abort the transition so the session
		// cannot become publishable without a persisted review record.
		return domain.Review{}, err
	}
	if input.Approved {
		if err := domain.Transition(&session, domain.StateReady); err != nil {
			return domain.Review{}, err
		}
	} else {
		if err := domain.RestoreCollecting(&session); err != nil {
			return domain.Review{}, err
		}
	}
	session.UpdatedAt = s.Clock()
	if err := s.repo.UpdateSession(ctx, session); err != nil {
		return domain.Review{}, err
	}
	s.metrics.Inc("reviews_completed")
	s.events.Record("review-completed", sessionID, review.Reviewer)
	return review, nil
}
func (s *Service) GetReview(ctx context.Context, sessionID string) (domain.Review, error) {
	return s.repo.GetReview(ctx, sessionID)
}

package catalog

import (
	"context"
	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/store"
	"fmt"
	"strings"
)

func (s *Service) PublishSession(ctx context.Context, sessionID string, input domain.PublishInput) (domain.Release, error) {
	if err := s.contextError(ctx); err != nil {
		return domain.Release{}, err
	}
	if err := input.Validate(); err != nil {
		return domain.Release{}, err
	}
	session, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return domain.Release{}, err
	}
	if !domain.CanPublish(session.State) {
		return domain.Release{}, domain.ErrInvalidState
	}
	analysis, err := store.RequireAnalysis(ctx, s.repo, sessionID)
	if err != nil {
		return domain.Release{}, err
	}
	if len(analysis.Candidates) == 0 {
		return domain.Release{}, fmt.Errorf("publish session %s: %w", sessionID, domain.ErrNoCandidates)
	}
	review, err := s.repo.GetReview(ctx, sessionID)
	if err != nil {
		return domain.Release{}, err
	}
	if !review.Approved || review.AnalysisVersion != analysis.Version {
		return domain.Release{}, domain.ErrReviewRequired
	}
	captures, err := s.repo.ListCaptures(ctx, sessionID)
	if err != nil {
		return domain.Release{}, err
	}
	release := domain.Release{SessionID: sessionID, Version: analysis.Version, PublishedBy: strings.TrimSpace(input.PublishedBy), Summary: domain.BuildReleaseSummary(session, analysis, review, captures), CandidateCount: len(analysis.Candidates), PublishedAt: s.Clock()}
	if err := s.repo.SaveRelease(ctx, release); err != nil {
		return domain.Release{}, err
	}
	if err := domain.Transition(&session, domain.StatePublished); err != nil {
		return domain.Release{}, err
	}
	session.UpdatedAt = s.Clock()
	if err := s.repo.UpdateSession(ctx, session); err != nil {
		return domain.Release{}, err
	}
	s.metrics.Inc("releases_published")
	s.events.Record("release-published", sessionID, release.PublishedBy)
	return release, nil
}
func (s *Service) GetRelease(ctx context.Context, sessionID string) (domain.Release, error) {
	return s.repo.GetRelease(ctx, sessionID)
}

package catalog

import (
	"context"
	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/store"
)

func (s *Service) Summary(ctx context.Context, sessionID string) (domain.SessionSummary, error) {
	session, err := store.RequireSession(ctx, s.repo, sessionID)
	if err != nil {
		return domain.SessionSummary{}, err
	}
	captures, err := s.repo.ListCaptures(ctx, sessionID)
	if err != nil {
		return domain.SessionSummary{}, err
	}
	summary := domain.SessionSummary{Session: session, Filters: domain.DistinctFilters(captures), AverageExposure: domain.AverageExposure(captures)}
	if analysis, err := s.repo.GetAnalysis(ctx, sessionID); err == nil && domain.IsAnalysisRecorded(analysis) {
		summary.Analysis = &analysis
	}
	if review, err := s.repo.GetReview(ctx, sessionID); err == nil {
		summary.Review = &review
	}
	if release, err := s.repo.GetRelease(ctx, sessionID); err == nil {
		summary.Release = &release
	}
	return summary, nil
}

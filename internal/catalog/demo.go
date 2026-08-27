package catalog

import (
	"context"
	"example.com/skyframe-curation/internal/domain"
	"fmt"
)

type DemoResult struct {
	Session      domain.Session   `json:"session"`
	CaptureCount int              `json:"capture_count"`
	Analysis     *domain.Analysis `json:"analysis,omitempty"`
	Review       *domain.Review   `json:"review,omitempty"`
	Release      *domain.Release  `json:"release,omitempty"`
}

func (s *Service) DemoIngest(ctx context.Context) (DemoResult, error) {
	session, err := s.CreateSession(ctx, domain.CreateSessionInput{Target: "Mosaic Nebula", Window: "2026-08-24T22:00Z", Instrument: "North Array"})
	if err != nil {
		return DemoResult{}, err
	}
	for index, input := range demoCaptures() {
		if _, err := s.AddCapture(ctx, session.ID, input); err != nil {
			return DemoResult{}, fmt.Errorf("capture %d: %w", index, err)
		}
	}
	updated, err := s.GetSession(ctx, session.ID)
	if err != nil {
		return DemoResult{}, err
	}
	return DemoResult{Session: updated, CaptureCount: updated.CaptureCount}, nil
}
func (s *Service) DemoAnalyze(ctx context.Context) (DemoResult, error) {
	result, err := s.DemoIngest(ctx)
	if err != nil {
		return DemoResult{}, err
	}
	analysis, err := s.AnalyzeSession(ctx, result.Session.ID)
	if err != nil {
		return DemoResult{}, err
	}
	session, err := s.GetSession(ctx, result.Session.ID)
	if err != nil {
		return DemoResult{}, err
	}
	return DemoResult{Session: session, CaptureCount: session.CaptureCount, Analysis: &analysis}, nil
}
func (s *Service) DemoReview(ctx context.Context) (DemoResult, error) {
	result, err := s.DemoAnalyze(ctx)
	if err != nil {
		return DemoResult{}, err
	}
	review, err := s.ReviewSession(ctx, result.Session.ID, domain.ReviewInput{AnalysisVersion: result.Analysis.Version, Reviewer: "Lina", Approved: true, Notes: "candidate set matches the instrument log"})
	if err != nil {
		return DemoResult{}, err
	}
	session, err := s.GetSession(ctx, result.Session.ID)
	if err != nil {
		return DemoResult{}, err
	}
	return DemoResult{Session: session, CaptureCount: session.CaptureCount, Analysis: result.Analysis, Review: &review}, nil
}
func (s *Service) DemoPublish(ctx context.Context) (DemoResult, error) {
	result, err := s.DemoReview(ctx)
	if err != nil {
		return DemoResult{}, err
	}
	release, err := s.PublishSession(ctx, result.Session.ID, domain.PublishInput{PublishedBy: "Lina"})
	if err != nil {
		return DemoResult{}, err
	}
	session, err := s.GetSession(ctx, result.Session.ID)
	if err != nil {
		return DemoResult{}, err
	}
	return DemoResult{Session: session, CaptureCount: session.CaptureCount, Analysis: result.Analysis, Review: result.Review, Release: &release}, nil
}
func demoCaptures() []domain.AddCaptureInput {
	return []domain.AddCaptureInput{{Name: "mosaic-r1", Filter: "R", ExposureSeconds: 240, SkyStability: .91, StarCount: 1340}, {Name: "mosaic-g1", Filter: "G", ExposureSeconds: 260, SkyStability: .86, StarCount: 1220}, {Name: "mosaic-b1", Filter: "B", ExposureSeconds: 190, SkyStability: .78, StarCount: 980}}
}

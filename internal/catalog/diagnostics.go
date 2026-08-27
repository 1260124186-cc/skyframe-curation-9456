package catalog

import (
	"context"
	"errors"
	"fmt"

	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
)

type Diagnostics struct {
	Integrity    domain.IntegrityReport `json:"integrity"`
	Profile      domain.QualityProfile  `json:"profile"`
	Narrative    string                 `json:"narrative"`
	InsightCount int                    `json:"insight_count"`
	EventCount   int                    `json:"event_count"`
}

func (s *Service) Diagnostics(ctx context.Context, sessionID string) (Diagnostics, error) {
	session, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return Diagnostics{}, err
	}
	captures, err := s.repo.ListCaptures(ctx, sessionID)
	if err != nil {
		return Diagnostics{}, err
	}
	analysis, analysisErr := s.repo.GetAnalysis(ctx, sessionID)
	review, reviewErr := s.repo.GetReview(ctx, sessionID)
	release, releaseErr := s.repo.GetRelease(ctx, sessionID)
	var analysisPointer *domain.Analysis
	var reviewPointer *domain.Review
	var releasePointer *domain.Release
	missingAnalysis := false
	if analysisErr == nil {
		if domain.IsAnalysisRecorded(analysis) {
			analysisPointer = &analysis
		} else {
			missingAnalysis = true
		}
	} else if !errors.Is(analysisErr, domain.ErrNotFound) {
		return Diagnostics{}, analysisErr
	} else {
		missingAnalysis = true
	}
	if reviewErr == nil {
		reviewPointer = &review
	}
	if releaseErr == nil {
		releasePointer = &release
	}
	profile := domain.BuildQualityProfile(captures, analysisPointer)
	diagnostics := Diagnostics{
		Integrity:  domain.CheckSessionIntegrity(session, captures, analysisPointer, reviewPointer, releasePointer),
		Profile:    profile,
		Narrative:  domain.ProfileNarrative(profile),
		EventCount: s.eventsForSession(sessionID),
	}
	if missingAnalysis && (session.State == domain.StateReviewing || session.State == domain.StateReady || session.State == domain.StatePublished) {
		diagnostics.Integrity.Valid = false
		diagnostics.Integrity.Issues = append(diagnostics.Integrity.Issues, domain.IntegrityIssue{
			Code:     "missing-analysis",
			Detail:   "analysis record is missing for an advanced session state",
			Severity: "error",
		})
	}
	if analysisPointer != nil {
		diagnostics.InsightCount = len(processing.BuildInsights(*analysisPointer))
	}
	return diagnostics, nil
}

func (s *Service) eventsForSession(sessionID string) int {
	count := 0
	for _, event := range s.events.Recent() {
		if event.SessionID == sessionID {
			count++
		}
	}
	return count
}

func (s *Service) FindCapture(ctx context.Context, sessionID, captureID string) (domain.Capture, error) {
	capture, err := store.FindCapture(ctx, s.repo, sessionID, captureID)
	if err != nil {
		return domain.Capture{}, fmt.Errorf("find capture: %w", err)
	}
	return capture, nil
}

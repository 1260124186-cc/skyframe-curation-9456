package catalog

import (
	"context"
	"testing"

	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
)

func mustCompleteWithoutPanic(t *testing.T, run func() error) {
	t.Helper()
	defer func() {
		if value := recover(); value != nil {
			t.Fatalf("empty candidate sets are valid and must not panic: %v", value)
		}
	}()
	if err := run(); err != nil {
		t.Fatal(err)
	}
}

func emptyCandidateService(t *testing.T) (*Service, *store.MemoryRepository) {
	t.Helper()
	repo := store.NewMemoryRepository()
	return New(repo, processing.New(1), observability.NewMetrics(), observability.NewRecorder(8)), repo
}

func addLowQualityCaptures(t *testing.T, repo *store.MemoryRepository, session domain.Session) {
	t.Helper()
	ctx := context.Background()
	if err := repo.CreateSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	for _, capture := range []domain.Capture{
		{ID: "low-r", SessionID: session.ID, Name: "low-r", Filter: "R", ExposureSeconds: 10, SkyStability: .1, StarCount: 10, Checksum: session.ID + "-r"},
		{ID: "low-g", SessionID: session.ID, Name: "low-g", Filter: "G", ExposureSeconds: 12, SkyStability: .1, StarCount: 12, Checksum: session.ID + "-g"},
	} {
		if err := repo.AddCapture(ctx, capture); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEmptyCandidateAnalysisRemainsAValidCatalogOutcome(t *testing.T) {
	t.Run("analyze", func(t *testing.T) {
		service, repo := emptyCandidateService(t)
		session := domain.Session{ID: "empty-analyze", Target: "Dim Field", Window: "2026-08-24T22:00Z", Instrument: "Array One", State: domain.StateCollecting, Version: 1, CaptureCount: 2}
		addLowQualityCaptures(t, repo, session)
		mustCompleteWithoutPanic(t, func() error { _, err := service.AnalyzeSession(context.Background(), session.ID); return err })
	})
	t.Run("diagnostics", func(t *testing.T) {
		service, repo := emptyCandidateService(t)
		session := domain.Session{ID: "empty-diagnostics", Target: "Dim Field", Window: "2026-08-24T22:00Z", Instrument: "Array One", State: domain.StateReviewing, Version: 2, CaptureCount: 2}
		addLowQualityCaptures(t, repo, session)
		if err := repo.SaveAnalysis(context.Background(), domain.Analysis{SessionID: session.ID, Version: 2, CaptureCount: 2}); err != nil {
			t.Fatal(err)
		}
		mustCompleteWithoutPanic(t, func() error { _, err := service.Diagnostics(context.Background(), session.ID); return err })
	})
	t.Run("publish", func(t *testing.T) {
		service, repo := emptyCandidateService(t)
		ctx := context.Background()
		session := domain.Session{ID: "empty-publish", Target: "Dim Field", Window: "2026-08-24T22:00Z", Instrument: "Array One", State: domain.StateReady, Version: 3, CaptureCount: 2}
		addLowQualityCaptures(t, repo, session)
		analysis := domain.Analysis{SessionID: session.ID, Version: 3, CaptureCount: 2}
		if err := repo.SaveAnalysis(ctx, analysis); err != nil {
			t.Fatal(err)
		}
		if err := repo.SaveReview(ctx, domain.Review{SessionID: session.ID, AnalysisVersion: analysis.Version, Reviewer: "Rae", Approved: true, Notes: "empty result accepted"}); err != nil {
			t.Fatal(err)
		}
		mustCompleteWithoutPanic(t, func() error {
			_, err := service.PublishSession(ctx, session.ID, domain.PublishInput{PublishedBy: "Rae"})
			return err
		})
	})
}

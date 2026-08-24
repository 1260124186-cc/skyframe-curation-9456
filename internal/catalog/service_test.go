package catalog

import (
	"context"
	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
	"testing"
)

func testService() *Service {
	return New(store.NewMemoryRepository(), processing.New(2), observability.NewMetrics(), observability.NewRecorder(10))
}
func TestFullSessionLifecycle(t *testing.T) {
	ctx := context.Background()
	svc := testService()
	session, err := svc.CreateSession(ctx, domain.CreateSessionInput{Target: "Orion Ridge", Window: "2026-08-24T22:00Z", Instrument: "Array One"})
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []domain.AddCaptureInput{{Name: "orion-r", Filter: "R", ExposureSeconds: 260, SkyStability: .92, StarCount: 1400}, {Name: "orion-g", Filter: "G", ExposureSeconds: 220, SkyStability: .85, StarCount: 1100}} {
		if _, err := svc.AddCapture(ctx, session.ID, input); err != nil {
			t.Fatal(err)
		}
	}
	analysis, err := svc.AnalyzeSession(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if analysis.CaptureCount != 2 {
		t.Fatalf("captures=%d", analysis.CaptureCount)
	}
	if _, err := svc.ReviewSession(ctx, session.ID, domain.ReviewInput{AnalysisVersion: analysis.Version, Reviewer: "Rae", Approved: true, Notes: "frames meet release criteria"}); err != nil {
		t.Fatal(err)
	}
	release, err := svc.PublishSession(ctx, session.ID, domain.PublishInput{PublishedBy: "Rae"})
	if err != nil {
		t.Fatal(err)
	}
	if release.CandidateCount == 0 {
		t.Fatal("expected candidates")
	}
	summary, err := svc.Summary(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Release == nil {
		t.Fatal("expected release")
	}
}
func TestReviewVersionMismatch(t *testing.T) {
	svc := testService()
	result, err := svc.DemoAnalyze(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.ReviewSession(context.Background(), result.Session.ID, domain.ReviewInput{AnalysisVersion: 99, Reviewer: "Rae", Approved: true, Notes: "checking candidate version"})
	if err != domain.ErrReviewMismatch {
		t.Fatalf("err=%v", err)
	}
}

package catalog

import (
	"context"
	"testing"

	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
)

func TestRejectedReviewCannotCreateRelease(t *testing.T) {
	ctx := context.Background()
	service := New(store.NewMemoryRepository(), processing.New(2), observability.NewMetrics(), observability.NewRecorder(20))
	session, err := service.CreateSession(ctx, domain.CreateSessionInput{Target: "Orion Ridge", Window: "2026-08-24T22:00Z", Instrument: "Array One"})
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []domain.AddCaptureInput{
		{Name: "orion-r", Filter: "R", ExposureSeconds: 260, SkyStability: .92, StarCount: 1400},
		{Name: "orion-g", Filter: "G", ExposureSeconds: 220, SkyStability: .85, StarCount: 1100},
	} {
		if _, err := service.AddCapture(ctx, session.ID, input); err != nil {
			t.Fatal(err)
		}
	}
	analysis, err := service.AnalyzeSession(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.ReviewSession(ctx, session.ID, domain.ReviewInput{AnalysisVersion: analysis.Version, Reviewer: "Rae", Approved: false, Notes: "candidate set needs another pass"}); err != nil {
		t.Fatal(err)
	}

	_, err = service.PublishSession(ctx, session.ID, domain.PublishInput{PublishedBy: "Rae"})
	if err == nil {
		t.Fatal("rejected review must remain a release gate")
	}
	summary, err := service.Summary(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Session.State != domain.StateCollecting || summary.Release != nil {
		t.Fatalf("rejected session was mutated: state=%s release=%v", summary.Session.State, summary.Release)
	}
}

package processing

import (
	"context"
	"example.com/skyframe-curation/internal/domain"
	"testing"
)

func TestAnalyzeProducesSortedCandidates(t *testing.T) {
	processor := New(2)
	session := domain.Session{ID: "s-1", Version: 2}
	captures := []domain.Capture{{ID: "b", Filter: "B", ExposureSeconds: 300, SkyStability: .9, StarCount: 1500}, {ID: "r", Filter: "R", ExposureSeconds: 300, SkyStability: .94, StarCount: 1600}}
	analysis, err := processor.Analyze(context.Background(), session, captures)
	if err != nil {
		t.Fatal(err)
	}
	if len(analysis.Candidates) != 2 {
		t.Fatalf("candidates=%d", len(analysis.Candidates))
	}
	if analysis.Candidates[0].Score < analysis.Candidates[1].Score {
		t.Fatal("not sorted")
	}
}
func TestAnalyzeHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := New(1).Analyze(ctx, domain.Session{ID: "s", Version: 1}, []domain.Capture{{ID: "a"}, {ID: "b"}})
	if err == nil {
		t.Fatal("expected cancellation")
	}
}

package catalog

import (
	"context"
	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
	"sync"
	"testing"
	"time"
)

func TestCanceledSessionAnalysisStaysCollecting(t *testing.T) {
	ctx := context.Background()
	repo := store.NewMemoryRepository()
	processor := processing.New(1)
	started := make(chan struct{})
	releaseClock := make(chan struct{})
	var once sync.Once
	processor.Clock = func() time.Time {
		once.Do(func() {
			close(started)
			<-releaseClock
		})
		return time.Now()
	}
	service := New(repo, processor, observability.NewMetrics(), observability.NewRecorder(8))
	session, err := service.CreateSession(ctx, domain.CreateSessionInput{Target: "Orion", Window: "2026-08-24T22:00Z", Instrument: "Array"})
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []domain.AddCaptureInput{{Name: "one", Filter: "R", ExposureSeconds: 300, SkyStability: .9, StarCount: 1500}, {Name: "two", Filter: "G", ExposureSeconds: 300, SkyStability: .9, StarCount: 1500}} {
		if _, err := service.AddCapture(ctx, session.ID, input); err != nil {
			t.Fatal(err)
		}
	}
	canceled, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { _, err := service.AnalyzeSession(canceled, session.ID); done <- err }()
	<-started
	cancel()
	close(releaseClock)
	if err := <-done; err == nil {
		t.Fatal("canceled analysis returned success")
	}
	stored, err := repo.GetSession(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.State != domain.StateCollecting {
		t.Fatalf("canceled analysis left state %s", stored.State)
	}
}

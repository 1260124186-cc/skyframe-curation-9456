package catalog

import (
	"context"
	"errors"
	"testing"

	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
)

func canceledReadService(t *testing.T) (*Service, *store.MemoryRepository, context.Context) {
	t.Helper()
	repo := store.NewMemoryRepository()
	ctx := context.Background()
	session := domain.Session{ID: "session-canceled-read", Target: "Orion Basin", Window: "2026-08-24T22:00Z", Instrument: "Array One", State: domain.StateCollecting, Version: 1, CaptureCount: 1}
	if err := repo.CreateSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	capture := domain.Capture{ID: "capture-canceled-read", SessionID: session.ID, Name: "orion-r1", Filter: "R", ExposureSeconds: 240, SkyStability: .91, StarCount: 1300, Checksum: "cancel-read"}
	if err := repo.AddCapture(ctx, capture); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	return New(repo, processing.New(1), observability.NewMetrics(), observability.NewRecorder(8)), repo, canceled
}

func TestCanceledReadContextStopsCatalogReadPaths(t *testing.T) {
	service, _, ctx := canceledReadService(t)
	checks := []struct {
		name string
		run  func() error
	}{
		{"published list", func() error { _, err := service.ListPublished(ctx); return err }},
		{"overview", func() error { _, err := service.Overview(ctx); return err }},
		{"diagnostics", func() error { _, err := service.Diagnostics(ctx, "session-canceled-read"); return err }},
		{"capture details", func() error {
			_, err := service.FindCapture(ctx, "session-canceled-read", "capture-canceled-read")
			return err
		}},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			if err := check.run(); !errors.Is(err, context.Canceled) {
				t.Fatalf("err=%v; canceled request must not continue a repository read", err)
			}
		})
	}
}

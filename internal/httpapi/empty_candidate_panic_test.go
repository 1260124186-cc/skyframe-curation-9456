package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/skyframe-curation/internal/catalog"
	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
)

func TestAnalyzeHTTPAllowsAValidEmptyCandidateResult(t *testing.T) {
	repo := store.NewMemoryRepository()
	ctx := context.Background()
	session := domain.Session{ID: "empty-http-analyze", Target: "Dim Field", Window: "2026-08-24T22:00Z", Instrument: "Array Two", State: domain.StateCollecting, Version: 1, CaptureCount: 2}
	if err := repo.CreateSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	for _, capture := range []domain.Capture{
		{ID: "empty-http-r", SessionID: session.ID, Name: "empty-http-r", Filter: "R", ExposureSeconds: 10, SkyStability: .1, StarCount: 10, Checksum: "empty-http-r"},
		{ID: "empty-http-g", SessionID: session.ID, Name: "empty-http-g", Filter: "G", ExposureSeconds: 12, SkyStability: .1, StarCount: 12, Checksum: "empty-http-g"},
	} {
		if err := repo.AddCapture(ctx, capture); err != nil {
			t.Fatal(err)
		}
	}
	server := New(catalog.New(repo, processing.New(1), observability.NewMetrics(), observability.NewRecorder(8)))
	request := httptest.NewRequest(http.MethodPost, "/v1/sessions/empty-http-analyze/analyze", nil)
	recorder := httptest.NewRecorder()
	defer func() {
		if value := recover(); value != nil {
			t.Fatalf("public analysis endpoint must not panic for an empty candidate result: %v", value)
		}
	}()
	server.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

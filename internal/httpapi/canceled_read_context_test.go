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

func canceledReadServer(t *testing.T) *Server {
	t.Helper()
	repo := store.NewMemoryRepository()
	ctx := context.Background()
	session := domain.Session{ID: "session-http-canceled-read", Target: "Mosaic Field", Window: "2026-08-24T22:00Z", Instrument: "Array Two", State: domain.StateCollecting, Version: 1, CaptureCount: 1}
	if err := repo.CreateSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	capture := domain.Capture{ID: "capture-http-canceled-read", SessionID: session.ID, Name: "mosaic-g1", Filter: "G", ExposureSeconds: 250, SkyStability: .88, StarCount: 1200, Checksum: "http-cancel-read"}
	if err := repo.AddCapture(ctx, capture); err != nil {
		t.Fatal(err)
	}
	return New(catalog.New(repo, processing.New(1), observability.NewMetrics(), observability.NewRecorder(8)))
}

func TestCanceledHTTPReadDoesNotReturnACompletedProjection(t *testing.T) {
	server := canceledReadServer(t)
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, path := range []string{"/v1/overview", "/v1/sessions/session-http-canceled-read/diagnostics", "/v1/sessions/session-http-canceled-read/captures/capture-http-canceled-read", "/v1/releases"} {
		request := httptest.NewRequest(http.MethodGet, path, nil).WithContext(canceled)
		recorder := httptest.NewRecorder()
		server.Handler().ServeHTTP(recorder, request)
		if recorder.Code == http.StatusOK {
			t.Fatalf("path=%s status=%d body=%s; canceled request must not receive a completed read projection", path, recorder.Code, recorder.Body.String())
		}
	}
}

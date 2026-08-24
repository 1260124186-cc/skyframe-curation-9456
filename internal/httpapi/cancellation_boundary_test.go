package httpapi

import (
	"context"
	"example.com/skyframe-curation/internal/catalog"
	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCanceledRequestsDoNotCrossServiceBoundaries(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	repo := store.NewMemoryRepository()
	service := catalog.New(repo, processing.New(1), observability.NewMetrics(), observability.NewRecorder(8))
	if _, err := service.CreateSession(canceled, domain.CreateSessionInput{Target: "Orion", Window: "2026-08-24T22:00Z", Instrument: "Array"}); err == nil {
		t.Fatal("canceled service request created a session")
	}
	if err := repo.CreateSession(canceled, domain.Session{ID: "canceled-store", Target: "Orion", Window: "w", Instrument: "i", State: domain.StateCollecting}); err == nil {
		t.Fatal("canceled repository write succeeded")
	}
	if _, err := processing.New(1).Analyze(canceled, domain.Session{ID: "canceled-analysis", Version: 1}, []domain.Capture{{ID: "a"}, {ID: "b"}}); err == nil {
		t.Fatal("canceled processor run returned an analysis")
	}

	server := New(service)
	request := httptest.NewRequest(http.MethodPost, "/v1/sessions", strings.NewReader(`{"target":"Orion","window":"2026-08-24T22:00Z","instrument":"Array"}`)).WithContext(canceled)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code == http.StatusCreated {
		t.Fatalf("canceled HTTP request was accepted: %s", response.Body.String())
	}
}

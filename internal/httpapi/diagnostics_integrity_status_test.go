package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"example.com/skyframe-curation/internal/catalog"
	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
)

func TestDiagnosticsReportsInvalidIntegrity(t *testing.T) {
	ctx := context.Background()
	repo := store.NewMemoryRepository()
	if err := repo.CreateSession(ctx, domain.Session{ID: "broken-session", Target: "Orion Ridge", Window: "2026-08-24T22:00Z", Instrument: "Array One", State: domain.StatePublished}); err != nil {
		t.Fatal(err)
	}
	handler := New(catalog.New(repo, processing.New(1), observability.NewMetrics(), observability.NewRecorder(5))).Handler()
	response := callJSON(t, handler, http.MethodGet, "/v1/sessions/broken-session/diagnostics", nil)
	if response.Code != http.StatusConflict {
		t.Fatalf("diagnostics status=%d body=%s", response.Code, response.Body.String())
	}
	var body struct {
		IntegrityValid bool `json:"integrity_valid"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.IntegrityValid {
		t.Fatal("diagnostics marked an invalid session as complete")
	}
}

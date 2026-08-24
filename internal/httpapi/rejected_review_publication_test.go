package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/skyframe-curation/internal/catalog"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
)

func TestRejectedReviewCannotPublishThroughHTTP(t *testing.T) {
	service := catalog.New(store.NewMemoryRepository(), processing.New(2), observability.NewMetrics(), observability.NewRecorder(20))
	handler := New(service).Handler()
	sessionID := createRejectedHTTPReview(t, handler)

	response := callJSON(t, handler, http.MethodPost, "/v1/sessions/"+sessionID+"/publish", map[string]any{"published_by": "Rae"})
	if response.Code != http.StatusConflict {
		t.Fatalf("rejected review publish status=%d body=%s; rejected work must not produce a release", response.Code, response.Body.String())
	}
	summary := callJSON(t, handler, http.MethodGet, "/v1/sessions/"+sessionID+"/summary", nil)
	if summary.Code != http.StatusOK {
		t.Fatalf("summary status=%d body=%s", summary.Code, summary.Body.String())
	}
	var body struct {
		Summary struct {
			Session struct {
				State string `json:"state"`
			} `json:"session"`
			Release any `json:"release"`
		} `json:"summary"`
	}
	if err := json.NewDecoder(summary.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Summary.Session.State != "collecting" || body.Summary.Release != nil {
		t.Fatalf("rejected session was mutated: state=%s release=%v", body.Summary.Session.State, body.Summary.Release)
	}
}

func createRejectedHTTPReview(t *testing.T, handler http.Handler) string {
	t.Helper()
	create := callJSON(t, handler, http.MethodPost, "/v1/sessions", map[string]any{"target": "Orion Ridge", "window": "2026-08-24T22:00Z", "instrument": "Array One"})
	if create.Code != http.StatusCreated {
		t.Fatalf("create=%d body=%s", create.Code, create.Body.String())
	}
	var created struct {
		Session struct {
			ID string `json:"id"`
		} `json:"session"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	for _, capture := range []map[string]any{
		{"name": "orion-r", "filter": "R", "exposure_seconds": 260, "sky_stability": .92, "star_count": 1400},
		{"name": "orion-g", "filter": "G", "exposure_seconds": 220, "sky_stability": .85, "star_count": 1100},
	} {
		response := callJSON(t, handler, http.MethodPost, "/v1/sessions/"+created.Session.ID+"/captures", capture)
		if response.Code != http.StatusCreated {
			t.Fatalf("capture=%d body=%s", response.Code, response.Body.String())
		}
	}
	analyzed := callJSON(t, handler, http.MethodPost, "/v1/sessions/"+created.Session.ID+"/analyze", nil)
	if analyzed.Code != http.StatusOK {
		t.Fatalf("analyze=%d body=%s", analyzed.Code, analyzed.Body.String())
	}
	var analysis struct {
		Analysis struct {
			Version int `json:"version"`
		} `json:"analysis"`
	}
	if err := json.NewDecoder(analyzed.Body).Decode(&analysis); err != nil {
		t.Fatal(err)
	}
	reviewed := callJSON(t, handler, http.MethodPost, "/v1/sessions/"+created.Session.ID+"/review", map[string]any{"analysis_version": analysis.Analysis.Version, "reviewer": "Rae", "approved": false, "notes": "candidate set needs another pass"})
	if reviewed.Code != http.StatusOK {
		t.Fatalf("review=%d body=%s", reviewed.Code, reviewed.Body.String())
	}
	return created.Session.ID
}

func callJSON(t *testing.T, handler http.Handler, method, path string, payload any) *httptest.ResponseRecorder {
	t.Helper()
	var body *bytes.Reader
	if payload == nil {
		body = bytes.NewReader(nil)
	} else {
		encoded, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, path, body)
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

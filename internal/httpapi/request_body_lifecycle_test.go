package httpapi

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/skyframe-curation/internal/catalog"
	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
)

type trackedRequestBody struct {
	*bytes.Reader
	closed bool
}

func newTrackedRequestBody(value string) *trackedRequestBody {
	return &trackedRequestBody{Reader: bytes.NewReader([]byte(value))}
}
func (b *trackedRequestBody) Close() error { b.closed = true; return nil }

var _ io.ReadCloser = (*trackedRequestBody)(nil)

func bodyLifecycleServer(t *testing.T) (*Server, *store.MemoryRepository) {
	t.Helper()
	repo := store.NewMemoryRepository()
	return New(catalog.New(repo, processing.New(1), observability.NewMetrics(), observability.NewRecorder(16))), repo
}

func seedBodyLifecycleSession(t *testing.T, repo *store.MemoryRepository, id string, state domain.SessionState) {
	t.Helper()
	ctx := context.Background()
	session := domain.Session{ID: id, Target: "Body Lifecycle Field", Window: "2026-08-24T22:00Z", Instrument: "Array One", State: state, Version: 3, CaptureCount: 2}
	if err := repo.CreateSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	for _, capture := range []domain.Capture{
		{ID: id + "-r", SessionID: id, Name: id + "-r", Filter: "R", ExposureSeconds: 230, SkyStability: .91, StarCount: 1300, Checksum: id + "-r"},
		{ID: id + "-g", SessionID: id, Name: id + "-g", Filter: "G", ExposureSeconds: 240, SkyStability: .88, StarCount: 1200, Checksum: id + "-g"},
	} {
		if err := repo.AddCapture(ctx, capture); err != nil {
			t.Fatal(err)
		}
	}
	if state == domain.StateReviewing || state == domain.StateReady {
		analysis := domain.Analysis{SessionID: id, Version: 3, CaptureCount: 2, Candidates: []domain.Candidate{{CaptureID: id + "-r", Score: 78, Band: "R"}}}
		if err := repo.SaveAnalysis(ctx, analysis); err != nil {
			t.Fatal(err)
		}
	}
	if state == domain.StateReady {
		if err := repo.SaveReview(ctx, domain.Review{SessionID: id, AnalysisVersion: 3, Reviewer: "Rae", Approved: true, Notes: "ready to publish"}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMutatingHTTPHandlersCloseRequestBodies(t *testing.T) {
	tests := []struct {
		name, method, path, payload string
		seed                        func(*testing.T, *store.MemoryRepository)
		want                        int
	}{
		{"create", http.MethodPost, "/v1/sessions", `{"target":"Orion Field","window":"2026-08-24T22:00Z","instrument":"Array One"}`, nil, http.StatusCreated},
		{"capture", http.MethodPost, "/v1/sessions/body-capture/captures", `{"name":"new-body-capture","filter":"B","exposure_seconds":180,"sky_stability":0.8,"star_count":900}`, func(t *testing.T, r *store.MemoryRepository) {
			seedBodyLifecycleSession(t, r, "body-capture", domain.StateCollecting)
		}, http.StatusCreated},
		{"review", http.MethodPost, "/v1/sessions/body-review/review", `{"analysis_version":3,"reviewer":"Rae","approved":true,"notes":"review body lifecycle"}`, func(t *testing.T, r *store.MemoryRepository) {
			seedBodyLifecycleSession(t, r, "body-review", domain.StateReviewing)
		}, http.StatusOK},
		{"publish", http.MethodPost, "/v1/sessions/body-publish/publish", `{"published_by":"Rae"}`, func(t *testing.T, r *store.MemoryRepository) {
			seedBodyLifecycleSession(t, r, "body-publish", domain.StateReady)
		}, http.StatusCreated},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server, repo := bodyLifecycleServer(t)
			if test.seed != nil {
				test.seed(t, repo)
			}
			body := newTrackedRequestBody(test.payload)
			request := httptest.NewRequest(test.method, test.path, body)
			recorder := httptest.NewRecorder()
			server.Handler().ServeHTTP(recorder, request)
			if recorder.Code != test.want {
				t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
			}
			if !body.closed {
				t.Fatalf("%s handler returned without closing its request body", test.name)
			}
		})
	}
}

func TestCreateSessionClosesRequestBodyBeforeReturning(t *testing.T) {
	server, _ := bodyLifecycleServer(t)
	body := newTrackedRequestBody(`{"target":"Body Safety Field","window":"2026-08-24T22:00Z","instrument":"Array Three"}`)
	request := httptest.NewRequest(http.MethodPost, "/v1/sessions", body)
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if !body.closed {
		t.Fatal("create session handler returned without closing its request body")
	}
}

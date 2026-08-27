package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/skyframe-curation/internal/catalog"
	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
)

type missingAnalysisHTTPRepository struct {
	session      domain.Session
	review       domain.Review
	reviewSaved  bool
	releaseSaved bool
}

func (r *missingAnalysisHTTPRepository) CreateSession(context.Context, domain.Session) error {
	return nil
}
func (r *missingAnalysisHTTPRepository) GetSession(context.Context, string) (domain.Session, error) {
	return r.session, nil
}
func (r *missingAnalysisHTTPRepository) UpdateSession(_ context.Context, value domain.Session) error {
	r.session = value
	return nil
}
func (r *missingAnalysisHTTPRepository) AddCapture(context.Context, domain.Capture) error { return nil }
func (r *missingAnalysisHTTPRepository) ListCaptures(context.Context, string) ([]domain.Capture, error) {
	return nil, nil
}
func (r *missingAnalysisHTTPRepository) SaveAnalysis(context.Context, domain.Analysis) error {
	return nil
}
func (r *missingAnalysisHTTPRepository) GetAnalysis(context.Context, string) (domain.Analysis, error) {
	return domain.Analysis{SessionID: r.session.ID}, nil
}
func (r *missingAnalysisHTTPRepository) SaveReview(_ context.Context, value domain.Review) error {
	r.review = value
	r.reviewSaved = true
	return nil
}
func (r *missingAnalysisHTTPRepository) GetReview(context.Context, string) (domain.Review, error) {
	if !r.reviewSaved {
		return domain.Review{}, domain.ErrNotFound
	}
	return r.review, nil
}
func (r *missingAnalysisHTTPRepository) SaveRelease(context.Context, domain.Release) error {
	r.releaseSaved = true
	return nil
}
func (r *missingAnalysisHTTPRepository) GetRelease(context.Context, string) (domain.Release, error) {
	return domain.Release{}, domain.ErrNotFound
}
func (r *missingAnalysisHTTPRepository) Snapshot(context.Context) (store.Snapshot, error) {
	return store.Snapshot{}, nil
}

func newMissingAnalysisHTTPServer(state domain.SessionState) (*Server, *missingAnalysisHTTPRepository) {
	repo := &missingAnalysisHTTPRepository{session: domain.Session{ID: "lost-analysis", State: state, Version: 7, CreatedAt: time.Now(), UpdatedAt: time.Now()}}
	service := catalog.New(repo, processing.New(2), observability.NewMetrics(), observability.NewRecorder(20))
	return New(service), repo
}

func TestMissingAnalysisReviewIsRejectedThroughHTTP(t *testing.T) {
	server, repo := newMissingAnalysisHTTPServer(domain.StateReviewing)
	request := httptest.NewRequest(http.MethodPost, "/v1/sessions/lost-analysis/review", bytes.NewBufferString(`{"analysis_version":8,"reviewer":"Rae","approved":true,"notes":"approve after analysis arrives"}`))
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, request)
	if recorder.Code == http.StatusOK || repo.reviewSaved {
		t.Fatalf("HTTP review crossed a missing analysis boundary: status=%d body=%s saved=%v", recorder.Code, recorder.Body.String(), repo.reviewSaved)
	}
}

func TestMissingAnalysisPublishIsRejectedThroughHTTP(t *testing.T) {
	server, repo := newMissingAnalysisHTTPServer(domain.StateReady)
	repo.review = domain.Review{SessionID: repo.session.ID, AnalysisVersion: 8, Reviewer: "Rae", Approved: true, Notes: "approve after analysis arrives"}
	repo.reviewSaved = true
	request := httptest.NewRequest(http.MethodPost, "/v1/sessions/lost-analysis/publish", bytes.NewBufferString(`{"published_by":"Rae"}`))
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, request)
	if recorder.Code == http.StatusCreated || repo.releaseSaved || repo.session.State != domain.StateReady {
		t.Fatalf("HTTP publish crossed a missing analysis boundary: status=%d body=%s released=%v state=%s", recorder.Code, recorder.Body.String(), repo.releaseSaved, repo.session.State)
	}
}

func TestMissingAnalysisIsInvalidThroughDiagnosticsHTTP(t *testing.T) {
	server, repo := newMissingAnalysisHTTPServer(domain.StatePublished)
	repo.review = domain.Review{SessionID: repo.session.ID, AnalysisVersion: 8, Reviewer: "Rae", Approved: true, Notes: "approve after analysis arrives"}
	repo.reviewSaved = true
	request := httptest.NewRequest(http.MethodGet, "/v1/sessions/lost-analysis/diagnostics", nil)
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, request)
	if recorder.Code < http.StatusOK || recorder.Code >= http.StatusInternalServerError {
		t.Fatalf("diagnostics request did not return a usable integrity response: status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var payload struct {
		Diagnostics struct {
			Integrity domain.IntegrityReport `json:"integrity"`
		} `json:"diagnostics"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&payload); err != nil {
		t.Fatalf("decode diagnostics response: %v", err)
	}
	if payload.Diagnostics.Integrity.Valid {
		t.Fatalf("diagnostics marked a published session with missing analysis valid: body=%s", recorder.Body.String())
	}
}

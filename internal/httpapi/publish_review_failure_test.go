package httpapi

import (
    "bytes"
    "context"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "example.com/skyframe-curation/internal/catalog"
    "example.com/skyframe-curation/internal/domain"
    "example.com/skyframe-curation/internal/observability"
    "example.com/skyframe-curation/internal/processing"
    "example.com/skyframe-curation/internal/store"
)

type publishReviewFailureRepo struct { store.Repository }
func (r publishReviewFailureRepo) GetReview(context.Context, string) (domain.Review, error) { return domain.Review{}, domain.ErrNotFound }

func TestPublishHTTPDoesNotReportSuccessWhenApprovalCannotBeRead(t *testing.T) {
    backing := store.NewMemoryRepository()
    session := domain.Session{ID: "session-http-review-gap", Target: "Orion Basin", Window: "2026-08-24T22:00Z", Instrument: "Array One", State: domain.StateReady, Version: 9}
    if err := backing.CreateSession(context.Background(), session); err != nil { t.Fatal(err) }
    analysis := domain.Analysis{SessionID: session.ID, Version: 9, CaptureCount: 2, Candidates: []domain.Candidate{{CaptureID: "capture-r", Score: 78, Band: "R"}}}
    if err := backing.SaveAnalysis(context.Background(), analysis); err != nil { t.Fatal(err) }
    service := catalog.New(publishReviewFailureRepo{Repository: backing}, processing.New(2), observability.NewMetrics(), observability.NewRecorder(16))
    server := New(service)
    body, _ := json.Marshal(domain.PublishInput{PublishedBy: "Rae"})
    req := httptest.NewRequest(http.MethodPost, "/v1/sessions/"+session.ID+"/publish", bytes.NewReader(body))
    res := httptest.NewRecorder()
    server.Handler().ServeHTTP(res, req)
    if res.Code != http.StatusNotFound {
        t.Fatalf("status=%d body=%s; unreadable approval must not be reported as a published release", res.Code, res.Body.String())
    }
}

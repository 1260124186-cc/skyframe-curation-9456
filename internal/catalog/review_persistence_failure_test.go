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

type reviewPersistenceFailureRepo struct { store.Repository }
func (r reviewPersistenceFailureRepo) SaveReview(context.Context, domain.Review) error { return errors.New("review storage unavailable") }

func reviewFailureService() (*Service, *store.MemoryRepository) {
    backing := store.NewMemoryRepository()
    return New(reviewPersistenceFailureRepo{Repository: backing}, processing.New(2), observability.NewMetrics(), observability.NewRecorder(32)), backing
}

func readySessionWithoutReview(t *testing.T, backing *store.MemoryRepository) domain.Session {
    t.Helper()
    ctx := context.Background()
    session := domain.Session{ID: "session-review-gap", Target: "Orion Basin", Window: "2026-08-24T22:00Z", Instrument: "Array One", State: domain.StateReady, Version: 7}
    if err := backing.CreateSession(ctx, session); err != nil { t.Fatal(err) }
    analysis := domain.Analysis{SessionID: session.ID, Version: 7, CaptureCount: 2, Candidates: []domain.Candidate{{CaptureID: "capture-r", Score: 78, Band: "R"}}}
    if err := backing.SaveAnalysis(ctx, analysis); err != nil { t.Fatal(err) }
    return session
}

func TestReviewPersistenceFailureDoesNotBecomeApproval(t *testing.T) {
    ctx := context.Background()
    service, backing := reviewFailureService()
    session := readySessionWithoutReview(t, backing)
    session.State = domain.StateReviewing
    if err := backing.UpdateSession(ctx, session); err != nil { t.Fatal(err) }
    if _, err := service.ReviewSession(ctx, session.ID, domain.ReviewInput{AnalysisVersion: 7, Reviewer: "Rae", Approved: true, Notes: "ready for release"}); err == nil {
        t.Fatal("review storage failure must be returned instead of advancing the session")
    }
}

func TestMissingPersistedReviewBlocksReleaseAndSummary(t *testing.T) {
    ctx := context.Background()
    service, backing := reviewFailureService()
    session := readySessionWithoutReview(t, backing)
    if _, err := service.PublishSession(ctx, session.ID, domain.PublishInput{PublishedBy: "Rae"}); err == nil {
        t.Fatal("a session without a persisted approval must not publish")
    }
    summary, err := service.Summary(ctx, session.ID)
    if err != nil { t.Fatal(err) }
    if summary.Review != nil {
        t.Fatal("summary must not fabricate an approved review when persistence failed")
    }
}

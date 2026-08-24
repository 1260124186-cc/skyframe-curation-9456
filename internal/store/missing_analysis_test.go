package store

import (
	"context"
	"testing"

	"example.com/skyframe-curation/internal/domain"
)

type absentAnalysisRepository struct{}

func (absentAnalysisRepository) CreateSession(context.Context, domain.Session) error { return nil }
func (absentAnalysisRepository) GetSession(context.Context, string) (domain.Session, error) {
	return domain.Session{}, domain.ErrNotFound
}
func (absentAnalysisRepository) UpdateSession(context.Context, domain.Session) error { return nil }
func (absentAnalysisRepository) AddCapture(context.Context, domain.Capture) error    { return nil }
func (absentAnalysisRepository) ListCaptures(context.Context, string) ([]domain.Capture, error) {
	return nil, nil
}
func (absentAnalysisRepository) SaveAnalysis(context.Context, domain.Analysis) error { return nil }
func (absentAnalysisRepository) GetAnalysis(context.Context, string) (domain.Analysis, error) {
	return domain.Analysis{}, domain.ErrNotFound
}
func (absentAnalysisRepository) SaveReview(context.Context, domain.Review) error { return nil }
func (absentAnalysisRepository) GetReview(context.Context, string) (domain.Review, error) {
	return domain.Review{}, domain.ErrNotFound
}
func (absentAnalysisRepository) SaveRelease(context.Context, domain.Release) error { return nil }
func (absentAnalysisRepository) GetRelease(context.Context, string) (domain.Release, error) {
	return domain.Release{}, domain.ErrNotFound
}
func (absentAnalysisRepository) Snapshot(context.Context) (Snapshot, error) { return Snapshot{}, nil }

func TestMissingAnalysisCannotBeReadOrReviewed(t *testing.T) {
	repo := NewMemoryRepository()
	if _, err := repo.GetAnalysis(context.Background(), "lost-analysis"); err == nil {
		t.Fatal("a missing analysis must remain observable as an error")
	}
	err := repo.SaveReview(context.Background(), domain.Review{SessionID: "lost-analysis", AnalysisVersion: 4, Reviewer: "Rae", Approved: true, Notes: "awaiting persisted analysis"})
	if err == nil {
		t.Fatal("a review must not be stored without a persisted analysis")
	}
}

func TestMissingAnalysisCannotBypassStoreGuard(t *testing.T) {
	if _, err := RequireAnalysis(context.Background(), absentAnalysisRepository{}, "lost-analysis"); err == nil {
		t.Fatal("store guard must preserve the missing-analysis error")
	}
}

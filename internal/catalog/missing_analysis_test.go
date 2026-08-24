package catalog

import (
	"context"
	"testing"
	"time"

	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
)

type missingAnalysisRepository struct {
	session  domain.Session
	review   domain.Review
	release  domain.Release
	reviewed bool
	released bool
}

func (r *missingAnalysisRepository) CreateSession(context.Context, domain.Session) error { return nil }
func (r *missingAnalysisRepository) GetSession(context.Context, string) (domain.Session, error) {
	return r.session, nil
}
func (r *missingAnalysisRepository) UpdateSession(_ context.Context, value domain.Session) error {
	r.session = value
	return nil
}
func (r *missingAnalysisRepository) AddCapture(context.Context, domain.Capture) error { return nil }
func (r *missingAnalysisRepository) ListCaptures(context.Context, string) ([]domain.Capture, error) {
	return []domain.Capture{{ID: "frame-1", SessionID: r.session.ID, Name: "frame-r", Filter: "R", ExposureSeconds: 240, SkyStability: .91, StarCount: 1300, Checksum: "frame-r"}, {ID: "frame-2", SessionID: r.session.ID, Name: "frame-g", Filter: "G", ExposureSeconds: 220, SkyStability: .86, StarCount: 1200, Checksum: "frame-g"}}, nil
}
func (r *missingAnalysisRepository) SaveAnalysis(context.Context, domain.Analysis) error { return nil }
func (r *missingAnalysisRepository) GetAnalysis(context.Context, string) (domain.Analysis, error) {
	return domain.Analysis{SessionID: r.session.ID}, nil
}
func (r *missingAnalysisRepository) SaveReview(_ context.Context, value domain.Review) error {
	r.review = value
	r.reviewed = true
	return nil
}
func (r *missingAnalysisRepository) GetReview(context.Context, string) (domain.Review, error) {
	if !r.reviewed {
		return domain.Review{}, domain.ErrNotFound
	}
	return r.review, nil
}
func (r *missingAnalysisRepository) SaveRelease(_ context.Context, value domain.Release) error {
	r.release = value
	r.released = true
	return nil
}
func (r *missingAnalysisRepository) GetRelease(context.Context, string) (domain.Release, error) {
	if !r.released {
		return domain.Release{}, domain.ErrNotFound
	}
	return r.release, nil
}
func (r *missingAnalysisRepository) Snapshot(context.Context) (store.Snapshot, error) {
	return store.Snapshot{}, nil
}

func newMissingAnalysisService(state domain.SessionState) (*Service, *missingAnalysisRepository) {
	repo := &missingAnalysisRepository{session: domain.Session{ID: "lost-analysis", State: state, Version: 7, CaptureCount: 2, CreatedAt: time.Now(), UpdatedAt: time.Now()}}
	service := New(repo, processing.New(2), observability.NewMetrics(), observability.NewRecorder(20))
	return service, repo
}

func TestMissingAnalysisCannotAdvanceReview(t *testing.T) {
	service, repo := newMissingAnalysisService(domain.StateReviewing)
	_, err := service.ReviewSession(context.Background(), repo.session.ID, domain.ReviewInput{AnalysisVersion: 8, Reviewer: "Rae", Approved: true, Notes: "approve after analysis arrives"})
	if err == nil || repo.reviewed || repo.session.State != domain.StateReviewing {
		t.Fatalf("review advanced through a missing analysis: err=%v reviewed=%v state=%s", err, repo.reviewed, repo.session.State)
	}
}

func TestMissingAnalysisCannotPublish(t *testing.T) {
	service, repo := newMissingAnalysisService(domain.StateReady)
	repo.review = domain.Review{SessionID: repo.session.ID, AnalysisVersion: 8, Reviewer: "Rae", Approved: true, Notes: "approve after analysis arrives"}
	repo.reviewed = true
	_, err := service.PublishSession(context.Background(), repo.session.ID, domain.PublishInput{PublishedBy: "Rae"})
	if err == nil || repo.released || repo.session.State != domain.StateReady {
		t.Fatalf("release advanced through a missing analysis: err=%v released=%v state=%s", err, repo.released, repo.session.State)
	}
}

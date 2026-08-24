package store

import (
	"context"
	"example.com/skyframe-curation/internal/domain"
)

type Repository interface {
	CreateSession(context.Context, domain.Session) error
	GetSession(context.Context, string) (domain.Session, error)
	UpdateSession(context.Context, domain.Session) error
	AddCapture(context.Context, domain.Capture) error
	ListCaptures(context.Context, string) ([]domain.Capture, error)
	SaveAnalysis(context.Context, domain.Analysis) error
	GetAnalysis(context.Context, string) (domain.Analysis, error)
	SaveReview(context.Context, domain.Review) error
	GetReview(context.Context, string) (domain.Review, error)
	SaveRelease(context.Context, domain.Release) error
	GetRelease(context.Context, string) (domain.Release, error)
	Snapshot(context.Context) (Snapshot, error)
}

package catalog

import (
	"context"
	"strings"

	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/store"
)

func (s *Service) CreateSession(ctx context.Context, input domain.CreateSessionInput) (domain.Session, error) {
	if err := s.contextError(ctx); err != nil {
		return domain.Session{}, err
	}
	if err := input.Validate(); err != nil {
		return domain.Session{}, err
	}
	now := s.Clock()
	value := domain.Session{ID: s.ID("session"), Target: strings.TrimSpace(input.Target), Window: strings.TrimSpace(input.Window), Instrument: strings.TrimSpace(input.Instrument), State: domain.StateCollecting, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateSession(ctx, value); err != nil {
		return domain.Session{}, err
	}
	s.metrics.Inc("sessions_created")
	s.events.Record("session-created", value.ID, value.Target)
	return value, nil
}
func (s *Service) GetSession(ctx context.Context, id string) (domain.Session, error) {
	if err := s.contextError(ctx); err != nil {
		return domain.Session{}, err
	}
	return s.repo.GetSession(ctx, id)
}
func (s *Service) ListPublished(ctx context.Context) ([]domain.Release, error) {
	if err := s.contextError(ctx); err != nil {
		return nil, err
	}
	return store.ListPublished(ctx, s.repo)
}

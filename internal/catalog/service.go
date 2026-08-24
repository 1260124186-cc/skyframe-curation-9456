package catalog

import (
	"context"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
	"sync/atomic"
	"time"
)

type Service struct {
	repo      store.Repository
	processor *processing.Processor
	metrics   *observability.Metrics
	events    *observability.Recorder
	next      atomic.Uint64
	now       func() time.Time
}

func New(repo store.Repository, processor *processing.Processor, metrics *observability.Metrics, events *observability.Recorder) *Service {
	return &Service{repo: repo, processor: processor, metrics: metrics, events: events, now: func() time.Time { return time.Now().UTC() }}
}
func (s *Service) ID(prefix string) string {
	value := s.next.Add(1)
	return prefix + "-" + formatID(value)
}
func (s *Service) Repository() store.Repository    { return s.repo }
func (s *Service) Metrics() *observability.Metrics { return s.metrics }
func (s *Service) Events() *observability.Recorder { return s.events }
func (s *Service) Clock() time.Time                { return s.now() }
// contextError gates service-level work on the request context so that a
// canceled request is never turned into a successful persistence or compute
// operation. Callers consult this before any state mutation so that a late
// cancellation cannot leave behind a session, capture, analysis, review, or
// release.
func (s *Service) contextError(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}

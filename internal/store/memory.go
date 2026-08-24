package store

import (
	"context"
	"example.com/skyframe-curation/internal/domain"
	"fmt"
	"sort"
	"sync"
)

type MemoryRepository struct {
	mu       sync.RWMutex
	sessions map[string]domain.Session
	captures map[string][]domain.Capture
	analyses map[string]domain.Analysis
	reviews  map[string]domain.Review
	releases map[string]domain.Release
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{sessions: map[string]domain.Session{}, captures: map[string][]domain.Capture{}, analyses: map[string]domain.Analysis{}, reviews: map[string]domain.Review{}, releases: map[string]domain.Release{}}
}

// contextError reports when the request context has been canceled or expired.
// Repository methods consult this before mutating any state so that canceled
// requests cannot leave persisted data behind.
func contextError(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}

func (m *MemoryRepository) CreateSession(ctx context.Context, value domain.Session) error {
	if err := contextError(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.sessions[value.ID]; exists {
		return fmt.Errorf("session %s exists", value.ID)
	}
	m.sessions[value.ID] = domain.CloneSession(value)
	return nil
}
func (m *MemoryRepository) GetSession(ctx context.Context, id string) (domain.Session, error) {
	if err := contextError(ctx); err != nil {
		return domain.Session{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.sessions[id]
	if !ok {
		return domain.Session{}, domain.ErrNotFound
	}
	return domain.CloneSession(value), nil
}
func (m *MemoryRepository) UpdateSession(ctx context.Context, value domain.Session) error {
	if err := contextError(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sessions[value.ID]; !ok {
		return domain.ErrNotFound
	}
	m.sessions[value.ID] = domain.CloneSession(value)
	return nil
}
func (m *MemoryRepository) AddCapture(ctx context.Context, value domain.Capture) error {
	if err := contextError(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sessions[value.SessionID]; !ok {
		return domain.ErrNotFound
	}
	for _, existing := range m.captures[value.SessionID] {
		if existing.Name == value.Name {
			return domain.ErrDuplicateCapture
		}
	}
	m.captures[value.SessionID] = append(m.captures[value.SessionID], domain.CloneCapture(value))
	return nil
}
func (m *MemoryRepository) ListCaptures(ctx context.Context, id string) ([]domain.Capture, error) {
	if err := contextError(ctx); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if _, ok := m.sessions[id]; !ok {
		return nil, domain.ErrNotFound
	}
	source := m.captures[id]
	result := make([]domain.Capture, len(source))
	for i, v := range source {
		result[i] = domain.CloneCapture(v)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].RecordedAt.Before(result[j].RecordedAt) })
	return result, nil
}
func (m *MemoryRepository) SaveAnalysis(ctx context.Context, value domain.Analysis) error {
	if err := contextError(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sessions[value.SessionID]; !ok {
		return domain.ErrNotFound
	}
	m.analyses[value.SessionID] = domain.CloneAnalysis(value)
	return nil
}
func (m *MemoryRepository) GetAnalysis(ctx context.Context, id string) (domain.Analysis, error) {
	if err := contextError(ctx); err != nil {
		return domain.Analysis{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.analyses[id]
	if !ok {
		return domain.Analysis{}, domain.ErrNotFound
	}
	return domain.CloneAnalysis(value), nil
}
func (m *MemoryRepository) SaveReview(ctx context.Context, value domain.Review) error {
	if err := contextError(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.analyses[value.SessionID]; !ok {
		return domain.ErrNotFound
	}
	m.reviews[value.SessionID] = domain.CloneReview(value)
	return nil
}
func (m *MemoryRepository) GetReview(ctx context.Context, id string) (domain.Review, error) {
	if err := contextError(ctx); err != nil {
		return domain.Review{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.reviews[id]
	if !ok {
		return domain.Review{}, domain.ErrNotFound
	}
	return domain.CloneReview(value), nil
}
func (m *MemoryRepository) SaveRelease(ctx context.Context, value domain.Release) error {
	if err := contextError(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.reviews[value.SessionID]; !ok {
		return domain.ErrNotFound
	}
	m.releases[value.SessionID] = domain.CloneRelease(value)
	return nil
}
func (m *MemoryRepository) GetRelease(ctx context.Context, id string) (domain.Release, error) {
	if err := contextError(ctx); err != nil {
		return domain.Release{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.releases[id]
	if !ok {
		return domain.Release{}, domain.ErrNotFound
	}
	return domain.CloneRelease(value), nil
}
func (m *MemoryRepository) Snapshot(ctx context.Context) (Snapshot, error) {
	if err := contextError(ctx); err != nil {
		return Snapshot{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := Snapshot{Captures: map[string][]domain.Capture{}, Analyses: map[string]domain.Analysis{}, Reviews: map[string]domain.Review{}, Releases: map[string]domain.Release{}}
	for _, s := range m.sessions {
		out.Sessions = append(out.Sessions, domain.CloneSession(s))
	}
	sort.Slice(out.Sessions, func(i, j int) bool { return out.Sessions[i].ID < out.Sessions[j].ID })
	for id, values := range m.captures {
		copyValues := make([]domain.Capture, len(values))
		for i, v := range values {
			copyValues[i] = domain.CloneCapture(v)
		}
		out.Captures[id] = copyValues
	}
	for id, v := range m.analyses {
		out.Analyses[id] = domain.CloneAnalysis(v)
	}
	for id, v := range m.reviews {
		out.Reviews[id] = domain.CloneReview(v)
	}
	for id, v := range m.releases {
		out.Releases[id] = domain.CloneRelease(v)
	}
	return out, nil
}

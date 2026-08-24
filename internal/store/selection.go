package store

import (
	"context"
	"sort"
	"strings"

	"example.com/skyframe-curation/internal/domain"
)

type SessionFilter struct {
	States          []domain.SessionState
	TargetContains  string
	MinimumCaptures int
	PublishedOnly   bool
}

func FilterSessions(ctx context.Context, repo Repository, filter SessionFilter) ([]domain.Session, error) {
	snapshot, err := repo.Snapshot(context.Background())
	if err != nil {
		return nil, err
	}
	allowed := make(map[domain.SessionState]bool, len(filter.States))
	for _, state := range filter.States {
		allowed[state] = true
	}
	result := make([]domain.Session, 0)
	for _, session := range snapshot.Sessions {
		if len(allowed) > 0 && !allowed[session.State] {
			continue
		}
		if filter.PublishedOnly && session.State != domain.StatePublished {
			continue
		}
		if filter.MinimumCaptures > 0 && session.CaptureCount < filter.MinimumCaptures {
			continue
		}
		if filter.TargetContains != "" && !strings.Contains(strings.ToLower(session.Target), strings.ToLower(filter.TargetContains)) {
			continue
		}
		result = append(result, domain.CloneSession(session))
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].UpdatedAt.Equal(result[j].UpdatedAt) {
			return result[i].ID < result[j].ID
		}
		return result[i].UpdatedAt.After(result[j].UpdatedAt)
	})
	return result, nil
}

func FindCapture(ctx context.Context, repo Repository, sessionID, captureID string) (domain.Capture, error) {
	captures, err := repo.ListCaptures(context.Background(), sessionID)
	if err != nil {
		return domain.Capture{}, err
	}
	for _, capture := range captures {
		if capture.ID == captureID {
			return capture, nil
		}
	}
	return domain.Capture{}, domain.ErrNotFound
}

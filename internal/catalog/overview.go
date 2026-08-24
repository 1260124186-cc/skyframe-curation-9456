package catalog

import (
	"context"
	"sort"

	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/store"
)

type Overview struct {
	TotalSessions     int                         `json:"total_sessions"`
	TotalCaptures     int                         `json:"total_captures"`
	PublishedSessions int                         `json:"published_sessions"`
	StateCounts       map[domain.SessionState]int `json:"state_counts"`
	KnownFilters      []string                    `json:"known_filters"`
	RecentPublished   []domain.Release            `json:"recent_published"`
}

func (s *Service) Overview(ctx context.Context) (Overview, error) {
	if err := s.contextError(ctx); err != nil {
		return Overview{}, err
	}
	snapshot, err := s.repo.Snapshot(ctx)
	if err != nil {
		return Overview{}, err
	}
	states, err := store.StateCounts(ctx, s.repo)
	if err != nil {
		return Overview{}, err
	}
	published, err := store.FilterSessions(ctx, s.repo, store.SessionFilter{PublishedOnly: true})
	if err != nil {
		return Overview{}, err
	}
	releases, err := store.ListPublished(ctx, s.repo)
	if err != nil {
		return Overview{}, err
	}
	if len(releases) > 5 {
		releases = releases[:5]
	}
	result := Overview{
		TotalSessions:     snapshot.SessionCount(),
		TotalCaptures:     snapshot.CaptureCount(),
		PublishedSessions: snapshot.PublishedCount(),
		StateCounts:       states,
		KnownFilters:      domain.KnownFilters(),
		RecentPublished:   releases,
	}
	if result.PublishedSessions != len(published) {
		result.PublishedSessions = len(published)
	}
	sort.Strings(result.KnownFilters)
	return result, nil
}

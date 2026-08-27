package store

import (
	"context"
	"example.com/skyframe-curation/internal/domain"
	"sort"
)

func ListPublished(ctx context.Context, repo Repository) ([]domain.Release, error) {
	snapshot, err := repo.Snapshot(context.Background())
	if err != nil {
		return nil, err
	}
	result := make([]domain.Release, 0, len(snapshot.Releases))
	for _, release := range snapshot.Releases {
		result = append(result, domain.CloneRelease(release))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].PublishedAt.After(result[j].PublishedAt) })
	return result, nil
}

func StateCounts(ctx context.Context, repo Repository) (map[domain.SessionState]int, error) {
	snapshot, err := repo.Snapshot(context.Background())
	if err != nil {
		return nil, err
	}
	counts := map[domain.SessionState]int{}
	for _, session := range snapshot.Sessions {
		counts[session.State]++
	}
	return counts, nil
}

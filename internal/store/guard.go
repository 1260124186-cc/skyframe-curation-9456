package store

import (
	"context"
	"example.com/skyframe-curation/internal/domain"
	"fmt"
)

func RequireSession(ctx context.Context, repo Repository, id string) (domain.Session, error) {
	session, err := repo.GetSession(ctx, id)
	if err != nil {
		return domain.Session{}, err
	}
	if session.ID == "" {
		return domain.Session{}, fmt.Errorf("empty session: %w", domain.ErrNotFound)
	}
	return session, nil
}

func RequireAnalysis(ctx context.Context, repo Repository, id string) (domain.Analysis, error) {
	analysis, err := repo.GetAnalysis(ctx, id)
	if err != nil {
		return domain.Analysis{}, err
	}
	if analysis.Version < 1 {
		return domain.Analysis{}, fmt.Errorf("invalid analysis: %w", domain.ErrNotFound)
	}
	return analysis, nil
}

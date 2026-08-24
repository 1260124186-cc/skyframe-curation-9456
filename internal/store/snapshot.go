package store

import "example.com/skyframe-curation/internal/domain"

type Snapshot struct {
	Sessions []domain.Session            `json:"sessions"`
	Captures map[string][]domain.Capture `json:"captures"`
	Analyses map[string]domain.Analysis  `json:"analyses"`
	Reviews  map[string]domain.Review    `json:"reviews"`
	Releases map[string]domain.Release   `json:"releases"`
}

func (s Snapshot) SessionCount() int { return len(s.Sessions) }
func (s Snapshot) CaptureCount() int {
	total := 0
	for _, values := range s.Captures {
		total += len(values)
	}
	return total
}
func (s Snapshot) PublishedCount() int { return len(s.Releases) }

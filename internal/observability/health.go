package observability

import "time"

type Health struct {
	Status    string           `json:"status"`
	StartedAt time.Time        `json:"started_at"`
	Metrics   map[string]int64 `json:"metrics"`
}

func NewHealth(start time.Time, metrics *Metrics) Health {
	return Health{Status: "ok", StartedAt: start, Metrics: metrics.Snapshot()}
}

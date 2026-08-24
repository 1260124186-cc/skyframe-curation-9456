package observability

import "sync"

type Metrics struct {
	mu     sync.RWMutex
	counts map[string]int64
}

func NewMetrics() *Metrics         { return &Metrics{counts: map[string]int64{}} }
func (m *Metrics) Inc(name string) { m.mu.Lock(); defer m.mu.Unlock(); m.counts[name]++ }
func (m *Metrics) Add(name string, value int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counts[name] += value
}
func (m *Metrics) Get(name string) int64 { m.mu.RLock(); defer m.mu.RUnlock(); return m.counts[name] }
func (m *Metrics) Snapshot() map[string]int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := map[string]int64{}
	for k, v := range m.counts {
		out[k] = v
	}
	return out
}

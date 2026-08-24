package observability

import (
	"sync"
	"time"
)

type Event struct {
	Name      string    `json:"name"`
	SessionID string    `json:"session_id"`
	At        time.Time `json:"at"`
	Detail    string    `json:"detail"`
}
type Recorder struct {
	mu       sync.RWMutex
	events   []Event
	capacity int
}

func NewRecorder(capacity int) *Recorder {
	if capacity < 1 {
		capacity = 100
	}
	return &Recorder{capacity: capacity}
}
func (r *Recorder) Record(name, sessionID, detail string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, Event{Name: name, SessionID: sessionID, At: time.Now().UTC(), Detail: detail})
	if len(r.events) > r.capacity {
		r.events = append([]Event(nil), r.events[len(r.events)-r.capacity:]...)
	}
}
func (r *Recorder) Recent() []Event {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Event, len(r.events))
	copy(out, r.events)
	return out
}

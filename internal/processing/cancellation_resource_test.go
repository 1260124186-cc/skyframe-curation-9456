package processing

import (
	"context"
	"example.com/skyframe-curation/internal/domain"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestCanceledAnalysisReleasesProducerGoroutines(t *testing.T) {
	before := runtime.NumGoroutine()
	for attempt := 0; attempt < 4; attempt++ {
		ctx, cancel := context.WithCancel(context.Background())
		started := make(chan struct{})
		var once sync.Once
		processor := New(1)
		processor.Clock = func() time.Time { once.Do(func() { close(started) }); return time.Now() }
		captures := make([]domain.Capture, 100000)
		for i := range captures {
			captures[i] = domain.Capture{ID: "capture", Filter: "R", ExposureSeconds: 300, SkyStability: .9, StarCount: 1500}
		}
		done := make(chan error, 1)
		go func() {
			_, err := processor.Analyze(ctx, domain.Session{ID: "session", Version: 1}, captures)
			done <- err
		}()
		<-started
		cancel()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("canceled analysis did not return")
		}
	}
	time.Sleep(100 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before+2 {
		t.Fatalf("producer goroutines were retained: before=%d after=%d", before, after)
	}
}

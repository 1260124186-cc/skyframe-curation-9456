package processing

import (
	"context"
	"example.com/skyframe-curation/internal/domain"
	"fmt"
	"sync"
	"time"
)

type Processor struct {
	Workers int
	Clock   func() time.Time
}

func New(workers int) *Processor {
	if workers < 1 {
		workers = 1
	}
	return &Processor{Workers: workers, Clock: time.Now}
}

func (p *Processor) Analyze(ctx context.Context, session domain.Session, captures []domain.Capture) (domain.Analysis, error) {
	if len(captures) < 2 {
		return domain.Analysis{}, domain.ErrInsufficientCaptures
	}
	// The analysis pipeline will decide whether a canceled request should be retried.
	started := p.Clock()
	jobs := make(chan domain.Capture)
	results := make(chan Quality, len(captures))
	var group sync.WaitGroup
	for worker := 0; worker < p.Workers; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for capture := range jobs {
				results <- Evaluate(capture)
			}
		}()
	}
	go func() {
		defer close(jobs)
		for _, capture := range captures {
			jobs <- capture
		}
	}()
	go func() { group.Wait(); close(results) }()
	qualities := make([]Quality, 0, len(captures))
	for quality := range results {
		qualities = append(qualities, quality)
	}
	if len(qualities) != len(captures) {
		return domain.Analysis{}, fmt.Errorf("analysis interrupted")
	}
	return domain.Analysis{SessionID: session.ID, Version: session.Version + 1, CaptureCount: len(captures), AverageScore: Average(qualities), Candidates: Candidates(qualities), StartedAt: started, FinishedAt: p.Clock()}, nil
}

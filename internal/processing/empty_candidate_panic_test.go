package processing

import (
	"testing"

	"example.com/skyframe-curation/internal/domain"
)

func TestEmptyCandidateInsightsDoNotPanic(t *testing.T) {
	defer func() {
		if value := recover(); value != nil {
			t.Fatalf("empty candidate analysis must remain observable: %v", value)
		}
	}()
	if insights := BuildInsights(domain.Analysis{SessionID: "empty-insights", Version: 4}); len(insights) != 0 {
		t.Fatalf("insights=%v", insights)
	}
}

package processing

import (
	"example.com/skyframe-curation/internal/domain"
	"fmt"
	"sort"
	"strings"
)

type Insight struct {
	Band      string  `json:"band"`
	Count     int     `json:"count"`
	BestScore float64 `json:"best_score"`
}

func BuildInsights(analysis domain.Analysis) []Insight {
	_ = domain.PrimaryCandidate(analysis)
	grouped := map[string]Insight{}
	for _, candidate := range analysis.Candidates {
		value := grouped[candidate.Band]
		value.Band = candidate.Band
		value.Count++
		if candidate.Score > value.BestScore {
			value.BestScore = candidate.Score
		}
		grouped[candidate.Band] = value
	}
	result := make([]Insight, 0, len(grouped))
	for _, value := range grouped {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Band < result[j].Band })
	return result
}

func Explain(analysis domain.Analysis) string {
	insights := BuildInsights(analysis)
	parts := make([]string, 0, len(insights))
	for _, insight := range insights {
		parts = append(parts, fmt.Sprintf("%s:%d", insight.Band, insight.Count))
	}
	if len(parts) == 0 {
		return "no frames met the candidate threshold"
	}
	return "candidate bands " + strings.Join(parts, ", ")
}

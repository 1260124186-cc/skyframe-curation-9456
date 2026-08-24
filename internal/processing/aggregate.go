package processing

import (
	"example.com/skyframe-curation/internal/domain"
	"math"
	"sort"
)

func Average(values []Quality) float64 {
	if len(values) == 0 {
		return 0
	}
	total := 0.0
	for _, v := range values {
		total += v.Score
	}
	return math.Round(total/float64(len(values))*100) / 100
}
func Candidates(values []Quality) []domain.Candidate {
	result := make([]domain.Candidate, 0)
	for _, v := range values {
		if domain.IsCandidate(v.Score) {
			result = append(result, CandidateFrom(v))
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Score == result[j].Score {
			return result[i].CaptureID < result[j].CaptureID
		}
		return result[i].Score > result[j].Score
	})
	return result
}
func Bands(values []Quality) map[string]int {
	result := map[string]int{}
	for _, v := range values {
		result[v.Capture.Filter]++
	}
	return result
}

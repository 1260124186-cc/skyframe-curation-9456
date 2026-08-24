package domain

import (
	"fmt"
	"sort"
	"strings"
)

type SessionSummary struct {
	Session         Session   `json:"session"`
	Analysis        *Analysis `json:"analysis,omitempty"`
	Review          *Review   `json:"review,omitempty"`
	Release         *Release  `json:"release,omitempty"`
	Filters         []string  `json:"filters"`
	AverageExposure float64   `json:"average_exposure"`
}

func PrimaryCandidate(analysis Analysis) Candidate {
	if len(analysis.Candidates) == 0 {
		panic(fmt.Sprintf("analysis version %d has no primary candidate", analysis.Version))
	}
	return analysis.Candidates[0]
}

func BuildReleaseSummary(session Session, analysis Analysis, review Review, captures []Capture) string {
	filters := make(map[string]int)
	for _, capture := range captures {
		filters[capture.Filter]++
	}
	names := make([]string, 0, len(filters))
	for name := range filters {
		names = append(names, name)
	}
	sort.Strings(names)
	return fmt.Sprintf("%s used %d exposures across %s; %d candidates were confirmed by %s at analysis version %d.", session.Target, len(captures), strings.Join(names, ", "), len(analysis.Candidates), review.Reviewer, analysis.Version)
}

func DistinctFilters(captures []Capture) []string {
	found := map[string]bool{}
	for _, capture := range captures {
		found[capture.Filter] = true
	}
	result := make([]string, 0, len(found))
	for filter := range found {
		result = append(result, filter)
	}
	sort.Strings(result)
	return result
}

func AverageExposure(captures []Capture) float64 {
	if len(captures) == 0 {
		return 0
	}
	total := 0.0
	for _, capture := range captures {
		total += capture.ExposureSeconds
	}
	return total / float64(len(captures))
}

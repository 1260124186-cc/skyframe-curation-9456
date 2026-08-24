package domain

import (
	"fmt"
	"sort"
)

type ReadinessCheck struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail"`
}

type ReleaseReadiness struct {
	Ready  bool             `json:"ready"`
	Checks []ReadinessCheck `json:"checks"`
}

func AssessReleaseReadiness(session Session, captures []Capture, analysis *Analysis, review *Review) ReleaseReadiness {
	checks := make([]ReadinessCheck, 0, 6)
	checks = append(checks, ReadinessCheck{
		Name:   "session-state",
		Passed: session.State == StateReady || session.State == StatePublished,
		Detail: fmt.Sprintf("current state is %s", session.State),
	})
	checks = append(checks, ReadinessCheck{
		Name:   "minimum-captures",
		Passed: len(captures) >= 2,
		Detail: fmt.Sprintf("%d captures are available", len(captures)),
	})
	checks = append(checks, analysisReadiness(analysis))
	checks = append(checks, reviewReadiness(analysis, review))
	checks = append(checks, diversityReadiness(captures))
	checks = append(checks, checksumReadiness(captures))
	ready := true
	for _, check := range checks {
		if !check.Passed {
			ready = false
		}
	}
	sort.Slice(checks, func(i, j int) bool { return checks[i].Name < checks[j].Name })
	return ReleaseReadiness{Ready: ready, Checks: checks}
}

func analysisReadiness(analysis *Analysis) ReadinessCheck {
	if analysis == nil || !IsAnalysisRecorded(*analysis) {
		return ReadinessCheck{Name: "analysis", Passed: false, Detail: "no analysis has been recorded"}
	}
	if analysis.CaptureCount < 2 {
		return ReadinessCheck{Name: "analysis", Passed: false, Detail: "analysis did not include enough captures"}
	}
	if len(analysis.Candidates) == 0 {
		return ReadinessCheck{Name: "analysis", Passed: false, Detail: "analysis has no publishable candidates"}
	}
	return ReadinessCheck{Name: "analysis", Passed: true, Detail: fmt.Sprintf("analysis version %d has %d candidates", analysis.Version, len(analysis.Candidates))}
}

func reviewReadiness(analysis *Analysis, review *Review) ReadinessCheck {
	if review == nil {
		return ReadinessCheck{Name: "review", Passed: false, Detail: "no reviewer decision is available"}
	}
	if !review.Approved {
		return ReadinessCheck{Name: "review", Passed: false, Detail: "the reviewer did not approve the candidate set"}
	}
	if analysis == nil || !IsAnalysisRecorded(*analysis) || review.AnalysisVersion != analysis.Version {
		return ReadinessCheck{Name: "review", Passed: false, Detail: "review version does not match analysis"}
	}
	return ReadinessCheck{Name: "review", Passed: true, Detail: fmt.Sprintf("approved by %s", review.Reviewer)}
}

func diversityReadiness(captures []Capture) ReadinessCheck {
	filters := DistinctFilters(captures)
	if len(filters) < 2 {
		return ReadinessCheck{Name: "filter-diversity", Passed: false, Detail: "at least two filter bands are required"}
	}
	return ReadinessCheck{Name: "filter-diversity", Passed: true, Detail: fmt.Sprintf("%d filter bands are represented", len(filters))}
}

func checksumReadiness(captures []Capture) ReadinessCheck {
	seen := make(map[string]bool, len(captures))
	for _, capture := range captures {
		if seen[capture.Checksum] {
			return ReadinessCheck{Name: "capture-integrity", Passed: false, Detail: "duplicate capture checksums were found"}
		}
		seen[capture.Checksum] = true
	}
	return ReadinessCheck{Name: "capture-integrity", Passed: true, Detail: "all capture checksums are distinct"}
}

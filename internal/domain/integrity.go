package domain

import (
	"fmt"
	"sort"
)

type IntegrityIssue struct {
	Code     string `json:"code"`
	Detail   string `json:"detail"`
	Severity string `json:"severity"`
}

type IntegrityReport struct {
	SessionID string           `json:"session_id"`
	Valid     bool             `json:"valid"`
	Issues    []IntegrityIssue `json:"issues"`
}

func CheckSessionIntegrity(session Session, captures []Capture, analysis *Analysis, review *Review, release *Release) IntegrityReport {
	report := IntegrityReport{SessionID: session.ID, Valid: true, Issues: make([]IntegrityIssue, 0)}
	if session.ID == "" {
		report.add("missing-session-id", "the session has no identifier", "error")
	}
	if session.CaptureCount != len(captures) {
		report.add("capture-count-mismatch", fmt.Sprintf("session records %d captures but repository returned %d", session.CaptureCount, len(captures)), "error")
	}
	seenNames := map[string]bool{}
	seenChecksums := map[string]bool{}
	for _, capture := range captures {
		if capture.SessionID != session.ID {
			report.add("foreign-capture", fmt.Sprintf("capture %s belongs to %s", capture.ID, capture.SessionID), "error")
		}
		if seenNames[capture.Name] {
			report.add("duplicate-capture-name", capture.Name, "error")
		}
		seenNames[capture.Name] = true
		if seenChecksums[capture.Checksum] {
			report.add("duplicate-capture-checksum", capture.Checksum, "warning")
		}
		seenChecksums[capture.Checksum] = true
		if CaptureScore(capture) < 40 {
			report.add("low-quality-capture", capture.ID, "warning")
		}
	}
	if analysis != nil && IsAnalysisRecorded(*analysis) {
		checkAnalysisIntegrity(&report, session, captures, *analysis)
	} else if session.State == StateReviewing || session.State == StateReady || session.State == StatePublished {
		report.add("missing-analysis", "advanced session state requires an analysis", "error")
	}
	if review != nil {
		if analysis == nil || !IsAnalysisRecorded(*analysis) || review.AnalysisVersion != analysis.Version {
			report.add("review-version-mismatch", "review does not reference the available analysis", "error")
		}
	} else if session.State == StateReady || session.State == StatePublished {
		report.add("missing-review", "ready and published sessions require a review", "error")
	}
	if release != nil {
		if session.State != StatePublished {
			report.add("release-before-state", "release exists but session is not published", "error")
		}
		if review == nil || !review.Approved {
			report.add("unapproved-release", "release exists without an approved review", "error")
		}
		if analysis == nil || !IsAnalysisRecorded(*analysis) {
			report.add("release-without-analysis", "release exists without a recorded analysis", "error")
		} else if release.CandidateCount != len(analysis.Candidates) {
			report.add("release-candidate-mismatch", fmt.Sprintf("release=%d analysis=%d", release.CandidateCount, len(analysis.Candidates)), "error")
		}
	}
	sort.Slice(report.Issues, func(i, j int) bool {
		if report.Issues[i].Severity == report.Issues[j].Severity {
			return report.Issues[i].Code < report.Issues[j].Code
		}
		return report.Issues[i].Severity < report.Issues[j].Severity
	})
	return report
}

func checkAnalysisIntegrity(report *IntegrityReport, session Session, captures []Capture, analysis Analysis) {
	if analysis.SessionID != session.ID {
		report.add("analysis-session-mismatch", "analysis belongs to a different session", "error")
	}
	if analysis.CaptureCount != len(captures) {
		report.add("analysis-capture-count-mismatch", "analysis does not cover the available captures", "error")
	}
	captureIDs := map[string]bool{}
	for _, capture := range captures {
		captureIDs[capture.ID] = true
	}
	for _, candidate := range analysis.Candidates {
		if !captureIDs[candidate.CaptureID] {
			report.add("orphan-candidate", candidate.CaptureID, "error")
		}
		if candidate.Score < 65 {
			report.add("below-threshold-candidate", candidate.CaptureID, "error")
		}
	}
	if session.CandidateCount != len(analysis.Candidates) {
		report.add("candidate-count-mismatch", fmt.Sprintf("session=%d analysis=%d", session.CandidateCount, len(analysis.Candidates)), "warning")
	}
}

func (r *IntegrityReport) add(code, detail, severity string) {
	r.Issues = append(r.Issues, IntegrityIssue{Code: code, Detail: detail, Severity: severity})
	if severity == "error" {
		r.Valid = false
	}
}

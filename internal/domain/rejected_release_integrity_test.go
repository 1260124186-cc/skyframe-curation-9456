package domain

import "testing"

func TestRejectedReleaseIsInvalid(t *testing.T) {
	session := Session{ID: "session-1", State: StatePublished, CaptureCount: 2, CandidateCount: 1}
	captures := []Capture{{ID: "capture-r", SessionID: session.ID, Name: "orion-r", Filter: "R", ExposureSeconds: 240, SkyStability: .9, StarCount: 1200, Checksum: "r"}, {ID: "capture-g", SessionID: session.ID, Name: "orion-g", Filter: "G", ExposureSeconds: 240, SkyStability: .9, StarCount: 1200, Checksum: "g"}}
	analysis := Analysis{SessionID: session.ID, Version: 3, CaptureCount: 2, Candidates: []Candidate{{CaptureID: "capture-r", Score: 72, Band: "R"}}}
	review := Review{SessionID: session.ID, AnalysisVersion: 3, Reviewer: "Rae", Approved: false, Notes: "needs another pass"}
	release := Release{SessionID: session.ID, Version: 3, PublishedBy: "Rae", CandidateCount: 1}
	report := CheckSessionIntegrity(session, captures, &analysis, &review, &release)
	if report.Valid {
		t.Fatalf("unapproved release was treated as valid: %#v", report.Issues)
	}
	found := false
	for _, issue := range report.Issues {
		if issue.Code == "unapproved-release" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing unapproved-release issue: %#v", report.Issues)
	}
}

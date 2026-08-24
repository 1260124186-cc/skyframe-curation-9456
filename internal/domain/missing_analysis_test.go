package domain

import "testing"

func TestMissingAnalysisKeepsPublishedSessionInvalid(t *testing.T) {
	session := Session{ID: "lost-analysis", State: StatePublished, Version: 7, CaptureCount: 2}
	captures := []Capture{{ID: "frame-1", SessionID: session.ID, Name: "frame-r", Filter: "R", Checksum: "frame-r"}, {ID: "frame-2", SessionID: session.ID, Name: "frame-g", Filter: "G", Checksum: "frame-g"}}
	placeholder := Analysis{SessionID: session.ID}
	review := Review{SessionID: session.ID, AnalysisVersion: 8, Reviewer: "Rae", Approved: true}
	release := Release{SessionID: session.ID, Version: 8, PublishedBy: "Rae"}
	report := CheckSessionIntegrity(session, captures, &placeholder, &review, &release)
	if report.Valid {
		t.Fatal("published data without a materialized analysis must be invalid")
	}
}

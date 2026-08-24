package domain

import "testing"

func TestDuplicateCaptureIntegrityRemainsInvalid(t *testing.T) {
	session := Session{ID: "session-duplicate", State: StateCollecting, CaptureCount: 2}
	captures := []Capture{
		{ID: "capture-1", SessionID: session.ID, Name: "orion-r-repeat", Filter: "R", Checksum: "one"},
		{ID: "capture-2", SessionID: session.ID, Name: "orion-r-repeat", Filter: "R", Checksum: "two"},
	}
	report := CheckSessionIntegrity(session, captures, nil, nil, nil)
	if report.Valid {
		t.Fatal("duplicate persisted captures must invalidate the session")
	}
	for _, issue := range report.Issues {
		if issue.Code == "duplicate-capture-name" && issue.Severity == "error" {
			return
		}
	}
	t.Fatalf("duplicate capture issue was not reported as an error: %#v", report.Issues)
}

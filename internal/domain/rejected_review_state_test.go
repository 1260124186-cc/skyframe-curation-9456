package domain

import "testing"

func TestRejectedReviewStateGate(t *testing.T) {
	if CanPublish(StateCollecting) {
		t.Fatal("collecting session must not be publishable after a rejected review")
	}
	session := Session{ID: "session-1", State: StateCollecting}
	if err := Transition(&session, StatePublished); err == nil {
		t.Fatal("collecting session must not transition directly to published")
	}
}

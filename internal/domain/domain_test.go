package domain

import "testing"

func TestScoreAndCandidateRules(t *testing.T) {
	capture := Capture{SkyStability: .9, StarCount: 1400, ExposureSeconds: 260}
	score := CaptureScore(capture)
	if score < 65 {
		t.Fatalf("score=%v", score)
	}
	if !IsCandidate(score) {
		t.Fatal("expected candidate")
	}
	if len(CandidateReasons(capture, score)) < 3 {
		t.Fatal("expected evidence")
	}
}
func TestStateTransitions(t *testing.T) {
	session := Session{State: StateCollecting, Version: 1}
	if err := Transition(&session, StateAnalyzing); err != nil {
		t.Fatal(err)
	}
	if err := Transition(&session, StateReviewing); err != nil {
		t.Fatal(err)
	}
	if session.Version != 3 {
		t.Fatalf("version=%d", session.Version)
	}
}

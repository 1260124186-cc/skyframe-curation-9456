package domain

import "fmt"

func CanAddCapture(state SessionState) bool { return state == StateCollecting }
func CanAnalyze(state SessionState) bool    { return state == StateCollecting }
func CanReview(state SessionState) bool     { return state == StateReviewing }
func CanPublish(state SessionState) bool    { return state == StateReady || state == StateCollecting }

func Transition(session *Session, next SessionState) error {
	if session == nil {
		return fmt.Errorf("session: %w", ErrNotFound)
	}
	allowed := map[SessionState]map[SessionState]bool{
		StateCollecting: {StateAnalyzing: true, StatePublished: true},
		StateAnalyzing:  {StateReviewing: true, StateCollecting: true},
		StateReviewing:  {StateReady: true, StateCollecting: true},
		StateReady:      {StatePublished: true, StateCollecting: true},
		StatePublished:  {},
	}
	if !allowed[session.State][next] {
		return fmt.Errorf("%s to %s: %w", session.State, next, ErrInvalidState)
	}
	session.State = next
	session.Version++
	return nil
}

func RestoreCollecting(session *Session) error {
	if session == nil {
		return fmt.Errorf("session: %w", ErrNotFound)
	}
	if session.State != StateAnalyzing && session.State != StateReviewing && session.State != StateReady {
		return fmt.Errorf("restore from %s: %w", session.State, ErrInvalidState)
	}
	session.State = StateCollecting
	session.Version++
	return nil
}

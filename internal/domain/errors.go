package domain

import "errors"

var (
	ErrNotFound             = errors.New("resource not found")
	ErrInvalidInput         = errors.New("invalid input")
	ErrInvalidState         = errors.New("invalid session state")
	ErrInsufficientCaptures = errors.New("insufficient captures for analysis")
	ErrReviewMismatch       = errors.New("review does not match current analysis")
	ErrReviewRequired       = errors.New("approved review required before publish")
	ErrDuplicateCapture     = errors.New("capture name already exists in session")
	ErrAnalysisMissing      = errors.New("analysis record is missing")
	ErrNoCandidates         = errors.New("analysis has no publishable candidates")
)

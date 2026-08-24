package domain

import "time"

type SessionState string

const (
	StateCollecting SessionState = "collecting"
	StateAnalyzing  SessionState = "analyzing"
	StateReviewing  SessionState = "reviewing"
	StateReady      SessionState = "ready"
	StatePublished  SessionState = "published"
)

type Session struct {
	ID             string       `json:"id"`
	Target         string       `json:"target"`
	Window         string       `json:"window"`
	Instrument     string       `json:"instrument"`
	State          SessionState `json:"state"`
	Version        int          `json:"version"`
	CaptureCount   int          `json:"capture_count"`
	CandidateCount int          `json:"candidate_count"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

type Capture struct {
	ID              string    `json:"id"`
	SessionID       string    `json:"session_id"`
	Name            string    `json:"name"`
	Filter          string    `json:"filter"`
	ExposureSeconds float64   `json:"exposure_seconds"`
	SkyStability    float64   `json:"sky_stability"`
	StarCount       int       `json:"star_count"`
	Checksum        string    `json:"checksum"`
	RecordedAt      time.Time `json:"recorded_at"`
}

type Candidate struct {
	CaptureID string   `json:"capture_id"`
	Score     float64  `json:"score"`
	Band      string   `json:"band"`
	Reasons   []string `json:"reasons"`
}

type Analysis struct {
	SessionID    string      `json:"session_id"`
	Version      int         `json:"version"`
	CaptureCount int         `json:"capture_count"`
	AverageScore float64     `json:"average_score"`
	Candidates   []Candidate `json:"candidates"`
	StartedAt    time.Time   `json:"started_at"`
	FinishedAt   time.Time   `json:"finished_at"`
}

type Review struct {
	SessionID       string    `json:"session_id"`
	AnalysisVersion int       `json:"analysis_version"`
	Reviewer        string    `json:"reviewer"`
	Approved        bool      `json:"approved"`
	Notes           string    `json:"notes"`
	ReviewedAt      time.Time `json:"reviewed_at"`
}

type Release struct {
	SessionID      string    `json:"session_id"`
	Version        int       `json:"version"`
	PublishedBy    string    `json:"published_by"`
	Summary        string    `json:"summary"`
	CandidateCount int       `json:"candidate_count"`
	PublishedAt    time.Time `json:"published_at"`
}

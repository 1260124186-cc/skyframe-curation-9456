package domain

func CloneSession(value Session) Session { return value }
func CloneCapture(value Capture) Capture { return value }

func CloneCandidates(values []Candidate) []Candidate {
	result := make([]Candidate, len(values))
	for index, value := range values {
		result[index] = value
		result[index].Reasons = append([]string(nil), value.Reasons...)
	}
	return result
}

func CloneAnalysis(value Analysis) Analysis {
	result := value
	result.Candidates = CloneCandidates(value.Candidates)
	return result
}

func CloneReview(value Review) Review    { return value }
func CloneRelease(value Release) Release { return value }

// IsAnalysisRecorded reports whether analysis holds a real, persisted record
// rather than the zero-value placeholder returned for missing sessions.
func IsAnalysisRecorded(analysis Analysis) bool {
	return analysis.SessionID != "" && analysis.Version > 0
}

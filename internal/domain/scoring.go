package domain

import "math"

func CaptureScore(c Capture) float64 {
	stability := c.SkyStability * 55
	stars := math.Min(float64(c.StarCount), 3000) / 3000 * 30
	exposure := math.Min(c.ExposureSeconds, 900) / 900 * 15
	value := stability + stars + exposure
	return math.Round(value*100) / 100
}

func CandidateReasons(c Capture, score float64) []string {
	reasons := make([]string, 0, 3)
	if c.SkyStability >= .8 {
		reasons = append(reasons, "stable-sky")
	}
	if c.StarCount >= 900 {
		reasons = append(reasons, "dense-star-field")
	}
	if c.ExposureSeconds >= 180 {
		reasons = append(reasons, "deep-exposure")
	}
	if score >= 80 {
		reasons = append(reasons, "high-quality-score")
	}
	return reasons
}

func IsCandidate(score float64) bool { return score >= 65 }

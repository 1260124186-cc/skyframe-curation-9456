package domain

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type FilterProfile struct {
	Filter           string  `json:"filter"`
	CaptureCount     int     `json:"capture_count"`
	AverageExposure  float64 `json:"average_exposure"`
	AverageStability float64 `json:"average_stability"`
	AverageStarCount float64 `json:"average_star_count"`
	BestCaptureID    string  `json:"best_capture_id"`
	BestScore        float64 `json:"best_score"`
	CandidateCount   int     `json:"candidate_count"`
}

type QualityProfile struct {
	CaptureCount   int             `json:"capture_count"`
	CandidateCount int             `json:"candidate_count"`
	CandidateRate  float64         `json:"candidate_rate"`
	OverallScore   float64         `json:"overall_score"`
	Bands          []FilterProfile `json:"bands"`
	Warnings       []string        `json:"warnings"`
}

type profileAccumulator struct {
	filter     string
	count      int
	exposure   float64
	stability  float64
	stars      int
	bestID     string
	bestScore  float64
	candidates int
}

func BuildQualityProfile(captures []Capture, analysis *Analysis) QualityProfile {
	accumulators := map[string]*profileAccumulator{}
	candidateIDs := map[string]float64{}
	if analysis != nil {
		for _, candidate := range analysis.Candidates {
			candidateIDs[candidate.CaptureID] = candidate.Score
		}
	}
	allScore := 0.0
	for _, capture := range captures {
		acc := accumulators[capture.Filter]
		if acc == nil {
			acc = &profileAccumulator{filter: capture.Filter}
			accumulators[capture.Filter] = acc
		}
		score := CaptureScore(capture)
		acc.count++
		acc.exposure += capture.ExposureSeconds
		acc.stability += capture.SkyStability
		acc.stars += capture.StarCount
		if score > acc.bestScore || acc.bestID == "" {
			acc.bestScore = score
			acc.bestID = capture.ID
		}
		if _, ok := candidateIDs[capture.ID]; ok {
			acc.candidates++
		}
		allScore += score
	}
	bands := make([]FilterProfile, 0, len(accumulators))
	for _, acc := range accumulators {
		bands = append(bands, FilterProfile{
			Filter:           acc.filter,
			CaptureCount:     acc.count,
			AverageExposure:  roundMetric(acc.exposure / float64(acc.count)),
			AverageStability: roundMetric(acc.stability / float64(acc.count)),
			AverageStarCount: roundMetric(float64(acc.stars) / float64(acc.count)),
			BestCaptureID:    acc.bestID,
			BestScore:        roundMetric(acc.bestScore),
			CandidateCount:   acc.candidates,
		})
	}
	sort.Slice(bands, func(i, j int) bool { return bands[i].Filter < bands[j].Filter })
	profile := QualityProfile{CaptureCount: len(captures), Bands: bands}
	if len(captures) > 0 {
		profile.OverallScore = roundMetric(allScore / float64(len(captures)))
	}
	if analysis != nil {
		profile.CandidateCount = len(analysis.Candidates)
	}
	if profile.CaptureCount > 0 {
		profile.CandidateRate = roundMetric(float64(profile.CandidateCount) / float64(profile.CaptureCount))
	}
	profile.Warnings = ProfileWarnings(profile)
	return profile
}

func ProfileWarnings(profile QualityProfile) []string {
	warnings := make([]string, 0, 4)
	if profile.CaptureCount == 0 {
		return []string{"no captures have been recorded"}
	}
	if len(profile.Bands) < 2 {
		warnings = append(warnings, "only one filter band is represented")
	}
	if profile.OverallScore < 58 {
		warnings = append(warnings, "overall frame quality is below the research baseline")
	}
	if profile.CandidateCount == 0 {
		warnings = append(warnings, "no frame reached the candidate threshold")
	}
	for _, band := range profile.Bands {
		if band.AverageStability < .55 {
			warnings = append(warnings, fmt.Sprintf("%s band has unstable sky conditions", band.Filter))
		}
	}
	sort.Strings(warnings)
	return warnings
}

func ProfileNarrative(profile QualityProfile) string {
	if profile.CaptureCount == 0 {
		return "No exposures are available for quality profiling."
	}
	bands := make([]string, 0, len(profile.Bands))
	for _, band := range profile.Bands {
		bands = append(bands, fmt.Sprintf("%s:%d", FilterDisplayName(band.Filter), band.CaptureCount))
	}
	base := fmt.Sprintf("%d exposures across %s have an overall quality score of %.2f with %d candidates.", profile.CaptureCount, strings.Join(bands, ", "), profile.OverallScore, profile.CandidateCount)
	if len(profile.Warnings) == 0 {
		return base + " The profile has no quality warnings."
	}
	return base + " Warnings: " + strings.Join(profile.Warnings, "; ") + "."
}

func roundMetric(value float64) float64 { return math.Round(value*100) / 100 }

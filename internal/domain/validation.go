package domain

import (
	"fmt"
	"strings"
)

type CreateSessionInput struct {
	Target     string `json:"target"`
	Window     string `json:"window"`
	Instrument string `json:"instrument"`
}

type AddCaptureInput struct {
	Name            string  `json:"name"`
	Filter          string  `json:"filter"`
	ExposureSeconds float64 `json:"exposure_seconds"`
	SkyStability    float64 `json:"sky_stability"`
	StarCount       int     `json:"star_count"`
}

type ReviewInput struct {
	AnalysisVersion int    `json:"analysis_version"`
	Reviewer        string `json:"reviewer"`
	Approved        bool   `json:"approved"`
	Notes           string `json:"notes"`
}

type PublishInput struct {
	PublishedBy string `json:"published_by"`
}

func (in CreateSessionInput) Validate() error {
	if len(strings.TrimSpace(in.Target)) < 3 {
		return fmt.Errorf("target: %w", ErrInvalidInput)
	}
	if len(strings.TrimSpace(in.Window)) < 4 {
		return fmt.Errorf("window: %w", ErrInvalidInput)
	}
	if len(strings.TrimSpace(in.Instrument)) < 3 {
		return fmt.Errorf("instrument: %w", ErrInvalidInput)
	}
	return nil
}

func (in AddCaptureInput) Validate() error {
	if len(strings.TrimSpace(in.Name)) < 3 {
		return fmt.Errorf("capture name: %w", ErrInvalidInput)
	}
	if !IsKnownFilter(in.Filter) {
		return fmt.Errorf("filter: %w", ErrInvalidInput)
	}
	if in.ExposureSeconds <= 0 || in.ExposureSeconds > 7200 {
		return fmt.Errorf("exposure_seconds: %w", ErrInvalidInput)
	}
	if in.SkyStability < 0 || in.SkyStability > 1 {
		return fmt.Errorf("sky_stability: %w", ErrInvalidInput)
	}
	if in.StarCount < 1 {
		return fmt.Errorf("star_count: %w", ErrInvalidInput)
	}
	return nil
}

func (in ReviewInput) Validate() error {
	if in.AnalysisVersion < 1 {
		return fmt.Errorf("analysis_version: %w", ErrInvalidInput)
	}
	if len(strings.TrimSpace(in.Reviewer)) < 2 {
		return fmt.Errorf("reviewer: %w", ErrInvalidInput)
	}
	if len(strings.TrimSpace(in.Notes)) < 3 {
		return fmt.Errorf("notes: %w", ErrInvalidInput)
	}
	return nil
}

func (in PublishInput) Validate() error {
	if len(strings.TrimSpace(in.PublishedBy)) < 2 {
		return fmt.Errorf("published_by: %w", ErrInvalidInput)
	}
	return nil
}

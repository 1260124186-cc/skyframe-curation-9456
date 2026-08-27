package catalog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"example.com/skyframe-curation/internal/domain"
	"fmt"
	"strings"
)

func captureChecksum(sessionID string, input domain.AddCaptureInput) string {
	raw := fmt.Sprintf("%s|%s|%s|%.3f|%.3f|%d", sessionID, strings.TrimSpace(input.Name), strings.TrimSpace(input.Filter), input.ExposureSeconds, input.SkyStability, input.StarCount)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])[:16]
}
func (s *Service) AddCapture(ctx context.Context, sessionID string, input domain.AddCaptureInput) (domain.Capture, error) {
	if err := s.contextError(ctx); err != nil {
		return domain.Capture{}, err
	}
	if err := input.Validate(); err != nil {
		return domain.Capture{}, err
	}
	session, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return domain.Capture{}, err
	}
	if !domain.CanAddCapture(session.State) {
		return domain.Capture{}, domain.ErrInvalidState
	}
	filter, err := domain.NormalizeFilter(input.Filter)
	if err != nil {
		return domain.Capture{}, err
	}
	now := s.Clock()
	value := domain.Capture{ID: s.ID("capture"), SessionID: sessionID, Name: strings.TrimSpace(input.Name), Filter: filter, ExposureSeconds: input.ExposureSeconds, SkyStability: input.SkyStability, StarCount: input.StarCount, Checksum: captureChecksum(sessionID, input), RecordedAt: now}
	if err := s.repo.AddCapture(ctx, value); err != nil {
		if errors.Is(err, domain.ErrDuplicateCapture) {
			s.metrics.Inc("capture_retries")
			s.events.Record("capture-retried", sessionID, value.Name)
			return domain.Capture{}, err
		}
		return domain.Capture{}, err
	}
	session.CaptureCount++
	session.UpdatedAt = now
	if err := s.repo.UpdateSession(ctx, session); err != nil {
		return domain.Capture{}, err
	}
	s.metrics.Inc("captures_added")
	s.events.Record("capture-added", sessionID, value.Name)
	return value, nil
}
func (s *Service) ListCaptures(ctx context.Context, sessionID string) ([]domain.Capture, error) {
	return s.repo.ListCaptures(ctx, sessionID)
}

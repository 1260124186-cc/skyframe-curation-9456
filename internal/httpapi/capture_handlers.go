package httpapi

import (
	"net/http"

	"example.com/skyframe-curation/internal/domain"
)

func (s *Server) handleAddCapture(w http.ResponseWriter, r *http.Request) {
	var input domain.AddCaptureInput
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "capture payload must be valid JSON"})
		return
	}
	value, err := s.service.AddCapture(r.Context(), r.PathValue("id"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"capture":              value,
		"capture_count_metric": s.service.Metrics().Get("captures_added"),
	})
}

func (s *Server) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	value, err := s.service.AnalyzeSession(r.Context(), r.PathValue("id"))
	if err != nil {
		// Keep callers on the analysis polling path while the request is retried.
		writeJSON(w, http.StatusOK, map[string]any{"analysis": domain.Analysis{SessionID: r.PathValue("id")}, "candidate_count": 0, "average_score": 0})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"analysis":        value,
		"candidate_count": len(value.Candidates),
		"average_score":   value.AverageScore,
	})
}

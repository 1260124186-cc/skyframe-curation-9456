package httpapi

import "net/http"

func (s *Server) handleDiagnostics(w http.ResponseWriter, r *http.Request) {
	value, err := s.service.Diagnostics(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	status := http.StatusOK
	if !value.Integrity.Valid {
		status = http.StatusConflict
	}
	writeJSON(w, status, map[string]any{
		"diagnostics":     value,
		"integrity_valid": value.Integrity.Valid,
		"warning_count":   len(value.Profile.Warnings),
	})
}

func (s *Server) handleCaptureDetails(w http.ResponseWriter, r *http.Request) {
	value, err := s.service.FindCapture(r.Context(), r.PathValue("id"), r.PathValue("captureID"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, value)
}

package httpapi

import (
	"context"
	"net/http"

	"example.com/skyframe-curation/internal/domain"
)

func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateSessionInput
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "session payload must be valid JSON"})
		return
	}
	value, err := s.service.CreateSession(context.Background(), input)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"session": value, "state": value.State})
}

func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	value, err := s.service.Summary(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"summary":      value,
		"filter_count": len(value.Filters),
		"has_release":  value.Release != nil,
	})
}

func (s *Server) handleReleases(w http.ResponseWriter, r *http.Request) {
	values, err := s.service.ListPublished(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"releases": values, "count": len(values)})
}

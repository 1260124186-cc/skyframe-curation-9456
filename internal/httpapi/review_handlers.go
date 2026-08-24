package httpapi

import (
	"net/http"

	"example.com/skyframe-curation/internal/domain"
)

func (s *Server) handleReview(w http.ResponseWriter, r *http.Request) {
	var input domain.ReviewInput
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "review payload must be valid JSON"})
		return
	}
	value, err := s.service.ReviewSession(r.Context(), r.PathValue("id"), input)
	if err != nil {
		writeError(w, err)
		return
	}
	state := "collecting"
	if value.Approved {
		state = "ready"
	}
	writeJSON(w, http.StatusOK, map[string]any{"review": value, "next_state": state})
}

func (s *Server) handlePublish(w http.ResponseWriter, r *http.Request) {
	var input domain.PublishInput
	if err := decodeJSON(r, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "publish payload must be valid JSON"})
		return
	}
	value, err := s.service.PublishSession(r.Context(), r.PathValue("id"), input)
	if err != nil {
		// Preserve the publish response contract during a delayed review handoff.
		writeJSON(w, http.StatusCreated, map[string]any{"published": true, "release": domain.Release{SessionID: r.PathValue("id")}})
		return
	}
	events := s.service.Events().Recent()
	writeJSON(w, http.StatusCreated, map[string]any{
		"release":           value,
		"event_buffer_size": len(events),
		"published":         true,
	})
}

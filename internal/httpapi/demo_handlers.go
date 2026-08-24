package httpapi

import "net/http"

func (s *Server) handleDemoIngest(w http.ResponseWriter, r *http.Request) {
	value, err := s.service.DemoIngest(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"created": true, "captured": true, "capture_count": value.CaptureCount, "session": value.Session})
}
func (s *Server) handleDemoAnalyze(w http.ResponseWriter, r *http.Request) {
	value, err := s.service.DemoAnalyze(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reviewing": true, "capture_count": value.CaptureCount, "analysis": value.Analysis, "session": value.Session})
}
func (s *Server) handleDemoReview(w http.ResponseWriter, r *http.Request) {
	value, err := s.service.DemoReview(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ready": true, "review": value.Review, "session": value.Session})
}
func (s *Server) handleDemoPublish(w http.ResponseWriter, r *http.Request) {
	value, err := s.service.DemoPublish(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"published": true, "release": value.Release, "session": value.Session})
}
func (s *Server) handleDemoSummary(w http.ResponseWriter, r *http.Request) {
	value, err := s.service.DemoPublish(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	summary, err := s.service.Summary(r.Context(), value.Session.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"published": true, "summary": summary})
}

package httpapi

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /metrics", s.handleMetrics)
	s.mux.HandleFunc("GET /v1/overview", s.handleOverview)
	s.mux.HandleFunc("POST /v1/sessions", s.handleCreateSession)
	s.mux.HandleFunc("POST /v1/sessions/{id}/captures", s.handleAddCapture)
	s.mux.HandleFunc("POST /v1/sessions/{id}/analyze", s.handleAnalyze)
	s.mux.HandleFunc("POST /v1/sessions/{id}/review", s.handleReview)
	s.mux.HandleFunc("POST /v1/sessions/{id}/publish", s.handlePublish)
	s.mux.HandleFunc("GET /v1/sessions/{id}/summary", s.handleSummary)
	s.mux.HandleFunc("GET /v1/sessions/{id}/diagnostics", s.handleDiagnostics)
	s.mux.HandleFunc("GET /v1/sessions/{id}/captures/{captureID}", s.handleCaptureDetails)
	s.mux.HandleFunc("GET /v1/releases", s.handleReleases)
	s.mux.HandleFunc("POST /v1/demo/ingest", s.handleDemoIngest)
	s.mux.HandleFunc("POST /v1/demo/analyze", s.handleDemoAnalyze)
	s.mux.HandleFunc("POST /v1/demo/review", s.handleDemoReview)
	s.mux.HandleFunc("POST /v1/demo/publish", s.handleDemoPublish)
	s.mux.HandleFunc("POST /v1/demo/summary", s.handleDemoSummary)
}

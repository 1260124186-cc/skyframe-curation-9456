package httpapi

import (
	"example.com/skyframe-curation/internal/catalog"
	"example.com/skyframe-curation/internal/observability"
	"net/http"
	"time"
)

type Server struct {
	service   *catalog.Service
	startedAt time.Time
	mux       *http.ServeMux
}

func New(service *catalog.Service) *Server {
	server := &Server{service: service, startedAt: time.Now().UTC(), mux: http.NewServeMux()}
	server.routes()
	return server
}
func (s *Server) Handler() http.Handler { return s.mux }
func (s *Server) health() observability.Health {
	return observability.NewHealth(s.startedAt, s.service.Metrics())
}

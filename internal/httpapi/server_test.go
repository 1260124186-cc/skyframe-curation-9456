package httpapi

import (
	"example.com/skyframe-curation/internal/catalog"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDemoPublish(t *testing.T) {
	service := catalog.New(store.NewMemoryRepository(), processing.New(2), observability.NewMetrics(), observability.NewRecorder(10))
	server := New(service)
	request := httptest.NewRequest(http.MethodPost, "/v1/demo/publish", nil)
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
func TestHealth(t *testing.T) {
	service := catalog.New(store.NewMemoryRepository(), processing.New(1), observability.NewMetrics(), observability.NewRecorder(10))
	server := New(service)
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatal(recorder.Code)
	}
}

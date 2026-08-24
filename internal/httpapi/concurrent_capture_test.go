package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"example.com/skyframe-curation/internal/catalog"
	"example.com/skyframe-curation/internal/domain"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
)

func TestConcurrentDuplicateCaptureRequestsStayConsistent(t *testing.T) {
	service := catalog.New(store.NewMemoryRepository(), processing.New(2), observability.NewMetrics(), observability.NewRecorder(128))
	server := New(service)
	sessionID := createConcurrentCaptureSession(t, server)
	body := marshalConcurrentCapture(t, domain.AddCaptureInput{Name: "orion-r-repeat", Filter: "R", ExposureSeconds: 240, SkyStability: .91, StarCount: 1400})

	const attempts = 24
	start := make(chan struct{})
	statuses := make(chan int, attempts)
	var workers sync.WaitGroup
	for index := 0; index < attempts; index++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/v1/sessions/"+sessionID+"/captures", bytes.NewReader(body))
			server.Handler().ServeHTTP(recorder, request)
			statuses <- recorder.Code
		}()
	}
	close(start)
	workers.Wait()
	close(statuses)

	created, conflicts := 0, 0
	for status := range statuses {
		switch status {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			conflicts++
		default:
			t.Errorf("capture status=%d", status)
		}
	}
	if created != 1 || conflicts != attempts-1 {
		t.Fatalf("created=%d conflicts=%d attempts=%d", created, conflicts, attempts)
	}
	captures, err := service.ListCaptures(t.Context(), sessionID)
	if err != nil {
		t.Fatal(err)
	}
	if len(captures) != 1 {
		t.Fatalf("stored captures=%d", len(captures))
	}
	diagnostics := httptest.NewRecorder()
	server.Handler().ServeHTTP(diagnostics, httptest.NewRequest(http.MethodGet, "/v1/sessions/"+sessionID+"/diagnostics", nil))
	if diagnostics.Code != http.StatusOK {
		t.Fatalf("diagnostics status=%d body=%s", diagnostics.Code, diagnostics.Body.String())
	}
}

func createConcurrentCaptureSession(t *testing.T, server *Server) string {
	t.Helper()
	body := marshalConcurrentCapture(t, domain.CreateSessionInput{Target: "Orion Nebula", Window: "2026-08-24T22:00Z", Instrument: "North Array"})
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/v1/sessions", bytes.NewReader(body)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create session status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		Session domain.Session `json:"session"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	return response.Session.ID
}

func marshalConcurrentCapture(t *testing.T, value any) []byte {
	t.Helper()
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

package main

import (
	"example.com/skyframe-curation/internal/catalog"
	"example.com/skyframe-curation/internal/config"
	"example.com/skyframe-curation/internal/httpapi"
	"example.com/skyframe-curation/internal/observability"
	"example.com/skyframe-curation/internal/processing"
	"example.com/skyframe-curation/internal/store"
	"log"
	"net/http"
)

func main() {
	cfg := config.Parse()
	repo := store.NewMemoryRepository()
	metrics := observability.NewMetrics()
	events := observability.NewRecorder(200)
	service := catalog.New(repo, processing.New(3), metrics, events)
	server := httpapi.New(service)
	log.Printf("skyframe listening on %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, server.Handler()); err != nil {
		log.Fatal(err)
	}
}

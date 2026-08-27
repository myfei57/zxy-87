package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"gasturbine/internal/console"
	"gasturbine/internal/store"
)

func main() {
	addr := envOr("GASTURBINE_ADDR", "127.0.0.1:8080")
	dataDir := envOr("GASTURBINE_DATA", filepath.Join(".", "data"))
	storage, err := store.New(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	server, err := console.New(storage, ".")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("gasturbine listening on %s", addr)
	if err := http.ListenAndServe(addr, server.Router()); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

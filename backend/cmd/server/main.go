package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"calculator/backend/internal/httpapi"
)

// resolveAddr returns the listen address using PORT or the default 8080 port.
func resolveAddr() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return ":" + port
}

func main() {
	addr := resolveAddr()
	srv := &http.Server{
		Addr:              addr,
		Handler:           httpapi.NewHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("calculator backend listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}

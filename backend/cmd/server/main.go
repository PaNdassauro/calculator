package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"calculator/backend/internal/httpapi"
)

// resolveAddr returns the listen address using HOST and PORT (defaulting to ":8080").
func resolveAddr() string {
	host := strings.TrimSpace(os.Getenv("HOST"))
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	return host + ":" + port
}

func main() {
	addr := resolveAddr()
	srv := &http.Server{
		Addr:              addr,
		Handler:           httpapi.NewHandler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("calculator backend listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}

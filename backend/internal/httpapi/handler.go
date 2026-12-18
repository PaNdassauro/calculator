package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"calculator/backend/internal/calculator"
)

const maxRequestBodyBytes = 1 << 20 // 1 MiB

// CalculateRequest represents the JSON payload for POST /api/calculate.
type CalculateRequest struct {
	Operation calculator.Operation `json:"operation"`
	A         *float64             `json:"a"`
	B         *float64             `json:"b"`
}

// CalculateResponse represents a successful calculation result.
type CalculateResponse struct {
	Result float64 `json:"result"`
}

// ErrorResponse represents an error returned by the HTTP API.
type ErrorResponse struct {
	Error string `json:"error"`
}

// HealthResponse represents the health check response payload.
type HealthResponse struct {
	Status string `json:"status"`
}

// writeJSON serializes payload as JSON and writes the response with the given HTTP status.
func writeJSON(w http.ResponseWriter, status int, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"internal server error"}` + "\n"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n'))
}

// WithCORS wraps an HTTP handler with permissive CORS headers and OPTIONS preflight handling.
func WithCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// handleHealth responds with the service health status.
func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}
	writeJSON(w, http.StatusOK, HealthResponse{Status: "ok"})
}

// handleCalculate decodes a calculation request, executes it, and writes the JSON result.
func handleCalculate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req CalculateRequest
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid JSON request body"})
		return
	}

	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "unexpected trailing data in request body"})
		return
	}

	if req.A == nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: calculator.ErrMissingOperand.Error()})
		return
	}

	result, err := calculator.Calculate(req.Operation, *req.A, req.B)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, CalculateResponse{Result: result})
}

// NewMux creates and configures the API route multiplexer.
func NewMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("POST /api/calculate", handleCalculate)
	return mux
}

// NewHandler returns the top-level HTTP handler with CORS middleware applied.
func NewHandler() http.Handler {
	return WithCORS(NewMux())
}

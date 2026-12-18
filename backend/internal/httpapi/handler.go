package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"calculator/backend/internal/calculator"
)

const maxRequestBodyBytes = 1 << 20 // 1 MiB

// CalculateRequest represents the JSON payload for POST /api/calculate.
type CalculateRequest struct {
	Operation calculator.Operation `json:"operation"`
	A         *float64             `json:"a"`
	B         *float64             `json:"b"`
}

// CalculateResponse represents a successful REST calculation result in JSON format.
type CalculateResponse struct {
	Operation calculator.Operation `json:"operation"`
	A         float64              `json:"a"`
	B         *float64             `json:"b,omitempty"`
	Result    float64              `json:"result"`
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
		_, _ = w.Write([]byte(`{"code":"INTERNAL_ERROR","error":"ERROR: An unexpected internal error occurred while processing the calculation."}` + "\n"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n'))
}

// resolveAllowedOrigin returns CORS_ALLOWED_ORIGIN or defaults to "*".
func resolveAllowedOrigin() string {
	origin := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGIN"))
	if origin == "" {
		return "*"
	}
	return origin
}

// WithCORS wraps an HTTP handler with CORS headers and OPTIONS preflight handling.
func WithCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", resolveAllowedOrigin())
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
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{
			Code:  CodeMethodNotAllowed,
			Error: "ERROR: HTTP method is not allowed for this endpoint.",
		})
		return
	}
	writeJSON(w, http.StatusOK, HealthResponse{Status: "ok"})
}

// handleNotFound responds to unknown routes with a structured JSON 404 error.
func handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, ErrorResponse{
		Code:  CodeNotFound,
		Error: "ERROR: Endpoint not found.",
	})
}

// handleCalculate decodes a calculation request, validates inputs, executes the operation,
// and writes either the JSON result or a distinct, "ERROR: ..." JSON response.
func handleCalculate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{
			Code:  CodeMethodNotAllowed,
			Error: "ERROR: HTTP method is not allowed for this endpoint.",
		})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req CalculateRequest
	if err := dec.Decode(&req); err != nil {
		status, errResp := classifyDecodeError(err)
		writeJSON(w, status, errResp)
		return
	}

	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, ErrorResponse{
				Code:  CodeBodyTooLarge,
				Error: "ERROR: Request body exceeds the maximum allowed size.",
			})
			return
		}
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Code:  CodeTrailingData,
			Error: "ERROR: Request body contains unexpected trailing data after the JSON object.",
		})
		return
	}

	op := calculator.Operation(strings.TrimSpace(string(req.Operation)))
	if op == "" {
		status, errResp := mapCalculatorError(calculator.ErrMissingOperation)
		writeJSON(w, status, errResp)
		return
	}
	if !calculator.IsValidOperation(op) {
		status, errResp := mapCalculatorError(calculator.ErrInvalidOperation)
		writeJSON(w, status, errResp)
		return
	}
	if req.A == nil {
		status, errResp := mapCalculatorError(calculator.ErrMissingFirstOperand)
		writeJSON(w, status, errResp)
		return
	}

	result, err := calculator.Calculate(op, *req.A, req.B)
	if err != nil {
		status, errResp := mapCalculatorError(err)
		writeJSON(w, status, errResp)
		return
	}

	resp := CalculateResponse{
		Operation: op,
		A:         *req.A,
		Result:    result,
	}
	if calculator.IsBinaryOperation(op) || (op == calculator.OpPercent && req.B != nil) {
		resp.B = req.B
	}

	writeJSON(w, http.StatusOK, resp)
}

// resolveStaticDir returns STATIC_DIR when configured for serving built frontend assets.
func resolveStaticDir() string {
	return strings.TrimSpace(os.Getenv("STATIC_DIR"))
}

// handleStatic serves built frontend assets from staticDir with SPA fallback to index.html.
func handleStatic(staticDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{
				Code:  CodeMethodNotAllowed,
				Error: "ERROR: HTTP method is not allowed for this endpoint.",
			})
			return
		}

		cleanPath := path.Clean("/" + r.URL.Path)
		relPath := strings.TrimPrefix(cleanPath, "/")
		if relPath != "" {
			target := filepath.Join(staticDir, filepath.FromSlash(relPath))
			if info, err := os.Stat(target); err == nil && !info.IsDir() {
				http.ServeFile(w, r, target)
				return
			}
		}

		indexPath := filepath.Join(staticDir, "index.html")
		if info, err := os.Stat(indexPath); err != nil || info.IsDir() {
			handleNotFound(w, r)
			return
		}
		http.ServeFile(w, r, indexPath)
	}
}

// NewMuxWithStatic creates and configures the API route multiplexer with optional static asset serving.
func NewMuxWithStatic(staticDir string) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/calculate", handleCalculate)
	mux.HandleFunc("/api", handleNotFound)
	mux.HandleFunc("/api/", handleNotFound)
	if staticDir != "" {
		mux.HandleFunc("/", handleStatic(staticDir))
	} else {
		mux.HandleFunc("/", handleNotFound)
	}
	return mux
}

// NewMux creates and configures the API route multiplexer using STATIC_DIR if set.
func NewMux() *http.ServeMux {
	return NewMuxWithStatic(resolveStaticDir())
}

// NewHandlerWithStatic returns the top-level HTTP handler with CORS and optional static asset serving.
func NewHandlerWithStatic(staticDir string) http.Handler {
	return WithCORS(NewMuxWithStatic(staticDir))
}

// NewHandler returns the top-level HTTP handler with CORS middleware applied.
func NewHandler() http.Handler {
	return WithCORS(NewMux())
}

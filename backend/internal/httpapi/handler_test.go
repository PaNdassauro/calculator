package httpapi

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"calculator/backend/internal/calculator"
)

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusCreated, HealthResponse{Status: "ok"})

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want %q", ct, "application/json")
	}

	var got HealthResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	if got.Status != "ok" {
		t.Fatalf("status body = %q, want %q", got.Status, "ok")
	}

	// Verify unmarshalable float (NaN) falls back cleanly to 500 JSON error.
	recErr := httptest.NewRecorder()
	writeJSON(recErr, http.StatusOK, CalculateResponse{Result: math.NaN()})
	if recErr.Code != http.StatusInternalServerError {
		t.Fatalf("fallback status = %d, want %d", recErr.Code, http.StatusInternalServerError)
	}
}

func TestWithCORS(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})
	handler := WithCORS(next)

	t.Run("preflight options", func(t *testing.T) {
		called = false
		req := httptest.NewRequest(http.MethodOptions, "/api/calculate", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
		}
		if called {
			t.Fatal("next handler should not be called for OPTIONS")
		}
		assertCORSHeaders(t, rec.Header())
	})

	t.Run("passes through non-options", func(t *testing.T) {
		called = false
		req := httptest.NewRequest(http.MethodPost, "/api/calculate", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if !called {
			t.Fatal("expected next handler to be called")
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		assertCORSHeaders(t, rec.Header())
	})
}

func TestHandleHealth(t *testing.T) {
	t.Run("get ok", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		rec := httptest.NewRecorder()
		handleHealth(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		var resp HealthResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if resp.Status != "ok" {
			t.Fatalf("status = %q, want %q", resp.Status, "ok")
		}
	})

	t.Run("method not allowed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/health", nil)
		rec := httptest.NewRecorder()
		handleHealth(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}
	})
}

func TestHandleCalculate(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
		wantResult *float64
		wantErrSub string
	}{
		{
			name:       "valid add",
			method:     http.MethodPost,
			body:       `{"operation":"add","a":10,"b":5}`,
			wantStatus: http.StatusOK,
			wantResult: floatPtr(15),
		},
		{
			name:       "valid unary sqrt",
			method:     http.MethodPost,
			body:       `{"operation":"sqrt","a":49}`,
			wantStatus: http.StatusOK,
			wantResult: floatPtr(7),
		},
		{
			name:       "wrong method",
			method:     http.MethodGet,
			body:       ``,
			wantStatus: http.StatusMethodNotAllowed,
			wantErrSub: "method not allowed",
		},
		{
			name:       "malformed json",
			method:     http.MethodPost,
			body:       `{"operation":"add","a":`,
			wantStatus: http.StatusBadRequest,
			wantErrSub: "invalid JSON",
		},
		{
			name:       "trailing tokens",
			method:     http.MethodPost,
			body:       `{"operation":"add","a":1,"b":2}{"extra":1}`,
			wantStatus: http.StatusBadRequest,
			wantErrSub: "trailing",
		},
		{
			name:       "unknown field",
			method:     http.MethodPost,
			body:       `{"operation":"add","a":1,"b":2,"c":3}`,
			wantStatus: http.StatusBadRequest,
			wantErrSub: "invalid JSON",
		},
		{
			name:       "missing a",
			method:     http.MethodPost,
			body:       `{"operation":"add","b":2}`,
			wantStatus: http.StatusBadRequest,
			wantErrSub: calculator.ErrMissingOperand.Error(),
		},
		{
			name:       "missing b for binary op",
			method:     http.MethodPost,
			body:       `{"operation":"divide","a":10}`,
			wantStatus: http.StatusBadRequest,
			wantErrSub: calculator.ErrMissingOperand.Error(),
		},
		{
			name:       "division by zero",
			method:     http.MethodPost,
			body:       `{"operation":"divide","a":10,"b":0}`,
			wantStatus: http.StatusBadRequest,
			wantErrSub: calculator.ErrDivisionByZero.Error(),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/calculate", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			handleCalculate(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body=%s)", rec.Code, tc.wantStatus, rec.Body.String())
			}

			if tc.wantResult != nil {
				var resp CalculateResponse
				if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
					t.Fatalf("decode response error: %v", err)
				}
				if math.Abs(resp.Result-*tc.wantResult) > 1e-12 {
					t.Fatalf("result = %v, want %v", resp.Result, *tc.wantResult)
				}
			}
			if tc.wantErrSub != "" {
				var errResp ErrorResponse
				if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
					t.Fatalf("decode error response: %v", err)
				}
				if !strings.Contains(errResp.Error, tc.wantErrSub) {
					t.Fatalf("error = %q, want substring %q", errResp.Error, tc.wantErrSub)
				}
			}
		})
	}
}

func TestIntegrationHTTPStack(t *testing.T) {
	srv := httptest.NewServer(NewHandler())
	defer srv.Close()

	client := srv.Client()

	t.Run("GET /api/health", func(t *testing.T) {
		resp, err := client.Get(srv.URL + "/api/health")
		if err != nil {
			t.Fatalf("GET /api/health failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
		}
		assertCORSHeaders(t, resp.Header)

		var payload HealthResponse
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if payload.Status != "ok" {
			t.Fatalf("status = %q, want %q", payload.Status, "ok")
		}
	})

	t.Run("OPTIONS /api/calculate CORS preflight", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodOptions, srv.URL+"/api/calculate", nil)
		if err != nil {
			t.Fatalf("NewRequest failed: %v", err)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("OPTIONS failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNoContent)
		}
		assertCORSHeaders(t, resp.Header)
	})

	t.Run("POST /api/calculate all 7 operations", func(t *testing.T) {
		cases := []struct {
			name string
			body string
			want float64
		}{
			{name: "add", body: `{"operation":"add","a":12,"b":8}`, want: 20},
			{name: "subtract", body: `{"operation":"subtract","a":12,"b":8}`, want: 4},
			{name: "multiply", body: `{"operation":"multiply","a":6,"b":7}`, want: 42},
			{name: "divide", body: `{"operation":"divide","a":21,"b":3}`, want: 7},
			{name: "exponent", body: `{"operation":"exponent","a":3,"b":4}`, want: 81},
			{name: "sqrt", body: `{"operation":"sqrt","a":64}`, want: 8},
			{name: "percent", body: `{"operation":"percent","a":75}`, want: 0.75},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				resp, err := client.Post(srv.URL+"/api/calculate", "application/json", bytes.NewBufferString(tc.body))
				if err != nil {
					t.Fatalf("POST failed: %v", err)
				}
				defer resp.Body.Close()

				if resp.StatusCode != http.StatusOK {
					t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
				}
				assertCORSHeaders(t, resp.Header)

				var payload CalculateResponse
				if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
					t.Fatalf("decode failed: %v", err)
				}
				if math.Abs(payload.Result-tc.want) > 1e-12 {
					t.Fatalf("result = %v, want %v", payload.Result, tc.want)
				}
			})
		}
	})

	t.Run("POST /api/calculate error cases", func(t *testing.T) {
		cases := []struct {
			name       string
			body       string
			wantErrSub string
		}{
			{name: "malformed json", body: `{"operation":"add",`, wantErrSub: "invalid JSON"},
			{name: "trailing garbage json", body: `{"operation":"add","a":1,"b":2} garbage`, wantErrSub: "trailing"},
			{name: "unknown json field", body: `{"operation":"add","a":1,"b":2,"unknown":true}`, wantErrSub: "invalid JSON"},
			{name: "missing a", body: `{"operation":"sqrt"}`, wantErrSub: calculator.ErrMissingOperand.Error()},
			{name: "missing b on binary op", body: `{"operation":"multiply","a":5}`, wantErrSub: calculator.ErrMissingOperand.Error()},
			{name: "division by zero", body: `{"operation":"divide","a":5,"b":0}`, wantErrSub: calculator.ErrDivisionByZero.Error()},
			{name: "negative sqrt", body: `{"operation":"sqrt","a":-16}`, wantErrSub: calculator.ErrNegativeSqrt.Error()},
			{name: "invalid operation", body: `{"operation":"bogus","a":5,"b":2}`, wantErrSub: calculator.ErrInvalidOperation.Error()},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				resp, err := client.Post(srv.URL+"/api/calculate", "application/json", bytes.NewBufferString(tc.body))
				if err != nil {
					t.Fatalf("POST failed: %v", err)
				}
				defer resp.Body.Close()

				if resp.StatusCode != http.StatusBadRequest {
					t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
				}
				assertCORSHeaders(t, resp.Header)

				var payload ErrorResponse
				if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
					t.Fatalf("decode failed: %v", err)
				}
				if !strings.Contains(payload.Error, tc.wantErrSub) {
					t.Fatalf("error = %q, want substring %q", payload.Error, tc.wantErrSub)
				}
			})
		}
	})
}

func assertCORSHeaders(t *testing.T, headers http.Header) {
	t.Helper()
	if got := headers.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, "*")
	}
	if got := headers.Get("Access-Control-Allow-Methods"); got != "GET, POST, OPTIONS" {
		t.Fatalf("Access-Control-Allow-Methods = %q, want %q", got, "GET, POST, OPTIONS")
	}
	if got := headers.Get("Access-Control-Allow-Headers"); got != "Content-Type" {
		t.Fatalf("Access-Control-Allow-Headers = %q, want %q", got, "Content-Type")
	}
}

func floatPtr(v float64) *float64 {
	return &v
}

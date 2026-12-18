package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

	// Verify unmarshalable float (NaN) falls back cleanly to 500 structured JSON error.
	recErr := httptest.NewRecorder()
	writeJSON(recErr, http.StatusOK, CalculateResponse{Result: math.NaN()})
	if recErr.Code != http.StatusInternalServerError {
		t.Fatalf("fallback status = %d, want %d", recErr.Code, http.StatusInternalServerError)
	}
	var errResp ErrorResponse
	if err := json.NewDecoder(recErr.Body).Decode(&errResp); err != nil {
		t.Fatalf("decode fallback error: %v", err)
	}
	if errResp.Code != CodeInternalError || !strings.HasPrefix(errResp.Error, "ERROR: ") {
		t.Fatalf("unexpected fallback payload: %+v", errResp)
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

func TestResolveAllowedOrigin(t *testing.T) {
	t.Run("default wildcard", func(t *testing.T) {
		t.Setenv("CORS_ALLOWED_ORIGIN", "")
		if got := resolveAllowedOrigin(); got != "*" {
			t.Fatalf("resolveAllowedOrigin() = %q, want %q", got, "*")
		}
	})

	t.Run("custom origin", func(t *testing.T) {
		t.Setenv("CORS_ALLOWED_ORIGIN", "https://calc.example.com")
		if got := resolveAllowedOrigin(); got != "https://calc.example.com" {
			t.Fatalf("resolveAllowedOrigin() = %q, want %q", got, "https://calc.example.com")
		}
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
		if allow := rec.Header().Get("Allow"); allow != http.MethodGet {
			t.Fatalf("Allow = %q, want %q", allow, http.MethodGet)
		}
		var errResp ErrorResponse
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if errResp.Code != CodeMethodNotAllowed || !strings.HasPrefix(errResp.Error, "ERROR: ") {
			t.Fatalf("unexpected error payload: %+v", errResp)
		}
	})
}

func TestHandleNotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/unknown", nil)
	rec := httptest.NewRecorder()
	handleNotFound(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	var errResp ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if errResp.Code != CodeNotFound || errResp.Error != "ERROR: Endpoint not found." {
		t.Fatalf("unexpected 404 payload: %+v", errResp)
	}
}

func TestHandleCalculate(t *testing.T) {
	tests := []struct {
		name        string
		method      string
		body        string
		wantStatus  int
		wantOp      calculator.Operation
		wantA       float64
		wantB       *float64
		wantResult  *float64
		wantErrCode string
		wantErrMsg  string
	}{
		{
			name:       "valid add",
			method:     http.MethodPost,
			body:       `{"operation":"add","a":10,"b":5}`,
			wantStatus: http.StatusOK,
			wantOp:     calculator.OpAdd,
			wantA:      10,
			wantB:      floatPtr(5),
			wantResult: floatPtr(15),
		},
		{
			name:       "valid unary sqrt",
			method:     http.MethodPost,
			body:       `{"operation":"sqrt","a":49}`,
			wantStatus: http.StatusOK,
			wantOp:     calculator.OpSqrt,
			wantA:      49,
			wantB:      nil,
			wantResult: floatPtr(7),
		},
		{
			name:       "valid percent of base",
			method:     http.MethodPost,
			body:       `{"operation":"percent","a":200,"b":10}`,
			wantStatus: http.StatusOK,
			wantOp:     calculator.OpPercent,
			wantA:      200,
			wantB:      floatPtr(10),
			wantResult: floatPtr(20),
		},
		{
			name:        "wrong method",
			method:      http.MethodGet,
			body:        ``,
			wantStatus:  http.StatusMethodNotAllowed,
			wantErrCode: CodeMethodNotAllowed,
			wantErrMsg:  "ERROR: HTTP method is not allowed",
		},
		{
			name:        "empty body",
			method:      http.MethodPost,
			body:        ``,
			wantStatus:  http.StatusBadRequest,
			wantErrCode: CodeEmptyBody,
			wantErrMsg:  "ERROR: Request body is empty",
		},
		{
			name:        "malformed json",
			method:      http.MethodPost,
			body:        `{"operation":"add","a":`,
			wantStatus:  http.StatusBadRequest,
			wantErrCode: CodeMalformedJSON,
			wantErrMsg:  "ERROR: Invalid JSON syntax",
		},
		{
			name:        "invalid field type a",
			method:      http.MethodPost,
			body:        `{"operation":"add","a":"ten","b":5}`,
			wantStatus:  http.StatusBadRequest,
			wantErrCode: CodeInvalidFieldType,
			wantErrMsg:  "ERROR: Field 'a' must be a valid number.",
		},
		{
			name:        "invalid field type b",
			method:      http.MethodPost,
			body:        `{"operation":"add","a":10,"b":true}`,
			wantStatus:  http.StatusBadRequest,
			wantErrCode: CodeInvalidFieldType,
			wantErrMsg:  "ERROR: Field 'b' must be a valid number.",
		},
		{
			name:        "invalid field type operation",
			method:      http.MethodPost,
			body:        `{"operation":123,"a":10,"b":5}`,
			wantStatus:  http.StatusBadRequest,
			wantErrCode: CodeInvalidFieldType,
			wantErrMsg:  "ERROR: Field 'operation' must be a string.",
		},
		{
			name:        "trailing tokens",
			method:      http.MethodPost,
			body:        `{"operation":"add","a":1,"b":2}{"extra":1}`,
			wantStatus:  http.StatusBadRequest,
			wantErrCode: CodeTrailingData,
			wantErrMsg:  "ERROR: Request body contains unexpected trailing data",
		},
		{
			name:        "unknown field",
			method:      http.MethodPost,
			body:        `{"operation":"add","a":1,"b":2,"c":3}`,
			wantStatus:  http.StatusBadRequest,
			wantErrCode: CodeUnknownField,
			wantErrMsg:  "ERROR: Request contains an unknown field",
		},
		{
			name:        "missing operation",
			method:      http.MethodPost,
			body:        `{"a":1,"b":2}`,
			wantStatus:  http.StatusBadRequest,
			wantErrCode: string(calculator.CodeMissingOperation),
			wantErrMsg:  calculator.ErrMissingOperation.Error(),
		},
		{
			name:        "invalid operation",
			method:      http.MethodPost,
			body:        `{"operation":"modulo","a":1,"b":2}`,
			wantStatus:  http.StatusBadRequest,
			wantErrCode: string(calculator.CodeInvalidOperation),
			wantErrMsg:  calculator.ErrInvalidOperation.Error(),
		},
		{
			name:        "missing a",
			method:      http.MethodPost,
			body:        `{"operation":"add","b":2}`,
			wantStatus:  http.StatusBadRequest,
			wantErrCode: string(calculator.CodeMissingFirstOperand),
			wantErrMsg:  calculator.ErrMissingFirstOperand.Error(),
		},
		{
			name:        "missing b for binary op",
			method:      http.MethodPost,
			body:        `{"operation":"divide","a":10}`,
			wantStatus:  http.StatusBadRequest,
			wantErrCode: string(calculator.CodeMissingSecondOperand),
			wantErrMsg:  calculator.ErrMissingSecondOperand.Error(),
		},
		{
			name:        "sqrt with unexpected b",
			method:      http.MethodPost,
			body:        `{"operation":"sqrt","a":25,"b":5}`,
			wantStatus:  http.StatusBadRequest,
			wantErrCode: string(calculator.CodeUnexpectedOperand),
			wantErrMsg:  calculator.ErrUnexpectedOperand.Error(),
		},
		{
			name:        "division by zero",
			method:      http.MethodPost,
			body:        `{"operation":"divide","a":10,"b":0}`,
			wantStatus:  http.StatusUnprocessableEntity,
			wantErrCode: string(calculator.CodeDivisionByZero),
			wantErrMsg:  calculator.ErrDivisionByZero.Error(),
		},
		{
			name:        "zero divided by zero",
			method:      http.MethodPost,
			body:        `{"operation":"divide","a":0,"b":0}`,
			wantStatus:  http.StatusUnprocessableEntity,
			wantErrCode: string(calculator.CodeDivisionByZero),
			wantErrMsg:  calculator.ErrDivisionByZero.Error(),
		},
		{
			name:        "negative sqrt",
			method:      http.MethodPost,
			body:        `{"operation":"sqrt","a":-9}`,
			wantStatus:  http.StatusUnprocessableEntity,
			wantErrCode: string(calculator.CodeNegativeSqrt),
			wantErrMsg:  calculator.ErrNegativeSqrt.Error(),
		},
		{
			name:        "zero negative exponent",
			method:      http.MethodPost,
			body:        `{"operation":"exponent","a":0,"b":-2}`,
			wantStatus:  http.StatusUnprocessableEntity,
			wantErrCode: string(calculator.CodeZeroNegativeExponent),
			wantErrMsg:  calculator.ErrZeroNegativeExponent.Error(),
		},
		{
			name:        "non-real fractional exponent (-8)^0.5",
			method:      http.MethodPost,
			body:        `{"operation":"exponent","a":-8,"b":0.5}`,
			wantStatus:  http.StatusUnprocessableEntity,
			wantErrCode: string(calculator.CodeNonRealResult),
			wantErrMsg:  calculator.ErrNonRealResult.Error(),
		},
		{
			name:        "numeric overflow",
			method:      http.MethodPost,
			body:        `{"operation":"multiply","a":1e308,"b":2}`,
			wantStatus:  http.StatusUnprocessableEntity,
			wantErrCode: string(calculator.CodeNumericOverflow),
			wantErrMsg:  calculator.ErrOverflow.Error(),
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
			if tc.wantStatus == http.StatusMethodNotAllowed {
				if allow := rec.Header().Get("Allow"); allow != http.MethodPost {
					t.Fatalf("Allow = %q, want %q", allow, http.MethodPost)
				}
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("Content-Type = %q, want %q", ct, "application/json")
			}

			if tc.wantResult != nil {
				var resp CalculateResponse
				if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
					t.Fatalf("decode response error: %v", err)
				}
				if resp.Operation != tc.wantOp || resp.A != tc.wantA {
					t.Fatalf("got (op=%q, a=%v), want (op=%q, a=%v)", resp.Operation, resp.A, tc.wantOp, tc.wantA)
				}
				if tc.wantB == nil && resp.B != nil {
					t.Fatalf("expected nil B for unary operation, got %v", *resp.B)
				}
				if tc.wantB != nil && (resp.B == nil || *resp.B != *tc.wantB) {
					t.Fatalf("got B=%v, want %v", resp.B, *tc.wantB)
				}
				if math.Abs(resp.Result-*tc.wantResult) > 1e-12 {
					t.Fatalf("result = %v, want %v", resp.Result, *tc.wantResult)
				}
			}
			if tc.wantErrCode != "" {
				var errResp ErrorResponse
				if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
					t.Fatalf("decode error response: %v", err)
				}
				if errResp.Code != tc.wantErrCode {
					t.Fatalf("code = %q, want %q", errResp.Code, tc.wantErrCode)
				}
				if !strings.HasPrefix(errResp.Error, "ERROR: ") {
					t.Fatalf("error = %q, want \"ERROR: \" prefix", errResp.Error)
				}
				if !strings.Contains(errResp.Error, tc.wantErrMsg) {
					t.Fatalf("error = %q, want substring %q", errResp.Error, tc.wantErrMsg)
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

	t.Run("POST /api/health returns 405 with Allow: GET", func(t *testing.T) {
		resp, err := client.Post(srv.URL+"/api/health", "application/json", nil)
		if err != nil {
			t.Fatalf("POST /api/health failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusMethodNotAllowed)
		}
		if allow := resp.Header.Get("Allow"); allow != http.MethodGet {
			t.Fatalf("Allow = %q, want %q", allow, http.MethodGet)
		}
	})

	t.Run("GET unknown route returns JSON 404", func(t *testing.T) {
		resp, err := client.Get(srv.URL + "/api/unknown")
		if err != nil {
			t.Fatalf("GET /api/unknown failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
		}
		if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
			t.Fatalf("Content-Type = %q, want %q", ct, "application/json")
		}
		var payload ErrorResponse
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if payload.Code != CodeNotFound || payload.Error != "ERROR: Endpoint not found." {
			t.Fatalf("unexpected 404 payload: %+v", payload)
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
			name   string
			body   string
			wantOp calculator.Operation
			wantA  float64
			wantB  *float64
			want   float64
		}{
			{name: "add", body: `{"operation":"add","a":12,"b":8}`, wantOp: calculator.OpAdd, wantA: 12, wantB: floatPtr(8), want: 20},
			{name: "subtract", body: `{"operation":"subtract","a":12,"b":8}`, wantOp: calculator.OpSubtract, wantA: 12, wantB: floatPtr(8), want: 4},
			{name: "multiply", body: `{"operation":"multiply","a":6,"b":7}`, wantOp: calculator.OpMultiply, wantA: 6, wantB: floatPtr(7), want: 42},
			{name: "divide", body: `{"operation":"divide","a":21,"b":3}`, wantOp: calculator.OpDivide, wantA: 21, wantB: floatPtr(3), want: 7},
			{name: "exponent", body: `{"operation":"exponent","a":3,"b":4}`, wantOp: calculator.OpExponent, wantA: 3, wantB: floatPtr(4), want: 81},
			{name: "sqrt", body: `{"operation":"sqrt","a":64}`, wantOp: calculator.OpSqrt, wantA: 64, wantB: nil, want: 8},
			{name: "percent", body: `{"operation":"percent","a":75}`, wantOp: calculator.OpPercent, wantA: 75, wantB: nil, want: 0.75},
			{name: "percent of base", body: `{"operation":"percent","a":200,"b":10}`, wantOp: calculator.OpPercent, wantA: 200, wantB: floatPtr(10), want: 20},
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
				if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
					t.Fatalf("Content-Type = %q, want %q", ct, "application/json")
				}
				assertCORSHeaders(t, resp.Header)

				var payload CalculateResponse
				if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
					t.Fatalf("decode failed: %v", err)
				}
				if payload.Operation != tc.wantOp || payload.A != tc.wantA {
					t.Fatalf("got (op=%q, a=%v), want (op=%q, a=%v)", payload.Operation, payload.A, tc.wantOp, tc.wantA)
				}
				if tc.wantB == nil && payload.B != nil {
					t.Fatalf("expected nil B for unary op, got %v", *payload.B)
				}
				if tc.wantB != nil && (payload.B == nil || *payload.B != *tc.wantB) {
					t.Fatalf("got B=%v, want %v", payload.B, *tc.wantB)
				}
				if math.Abs(payload.Result-tc.want) > 1e-12 {
					t.Fatalf("result = %v, want %v", payload.Result, tc.want)
				}
			})
		}
	})

	t.Run("POST /api/calculate distinct error cases", func(t *testing.T) {
		oversized := `{"operation":"add","a":1,"b":2,"pad":"` + strings.Repeat("x", maxRequestBodyBytes+64) + `"}`
		cases := []struct {
			name       string
			method     string
			body       string
			wantStatus int
			wantCode   string
			wantSub    string
		}{
			{name: "wrong method GET", method: http.MethodGet, body: ``, wantStatus: http.StatusMethodNotAllowed, wantCode: CodeMethodNotAllowed, wantSub: "ERROR: HTTP method is not allowed"},
			{name: "wrong method PUT", method: http.MethodPut, body: `{"operation":"add","a":1,"b":2}`, wantStatus: http.StatusMethodNotAllowed, wantCode: CodeMethodNotAllowed, wantSub: "ERROR: HTTP method is not allowed"},
			{name: "wrong method DELETE", method: http.MethodDelete, body: ``, wantStatus: http.StatusMethodNotAllowed, wantCode: CodeMethodNotAllowed, wantSub: "ERROR: HTTP method is not allowed"},
			{name: "empty body", method: http.MethodPost, body: ``, wantStatus: http.StatusBadRequest, wantCode: CodeEmptyBody, wantSub: "ERROR: Request body is empty"},
			{name: "malformed json", method: http.MethodPost, body: `{"operation":"add",`, wantStatus: http.StatusBadRequest, wantCode: CodeMalformedJSON, wantSub: "ERROR: Invalid JSON syntax"},
			{name: "invalid field type a", method: http.MethodPost, body: `{"operation":"add","a":"abc","b":2}`, wantStatus: http.StatusBadRequest, wantCode: CodeInvalidFieldType, wantSub: "ERROR: Field 'a'"},
			{name: "invalid field type b", method: http.MethodPost, body: `{"operation":"add","a":1,"b":"xyz"}`, wantStatus: http.StatusBadRequest, wantCode: CodeInvalidFieldType, wantSub: "ERROR: Field 'b'"},
			{name: "invalid field type operation", method: http.MethodPost, body: `{"operation":false,"a":1,"b":2}`, wantStatus: http.StatusBadRequest, wantCode: CodeInvalidFieldType, wantSub: "ERROR: Field 'operation'"},
			{name: "trailing garbage json", method: http.MethodPost, body: `{"operation":"add","a":1,"b":2} garbage`, wantStatus: http.StatusBadRequest, wantCode: CodeTrailingData, wantSub: "ERROR: Request body contains unexpected trailing data"},
			{name: "unknown json field", method: http.MethodPost, body: `{"operation":"add","a":1,"b":2,"unknown":true}`, wantStatus: http.StatusBadRequest, wantCode: CodeUnknownField, wantSub: "ERROR: Request contains an unknown field"},
			{name: "body too large", method: http.MethodPost, body: oversized, wantStatus: http.StatusRequestEntityTooLarge, wantCode: CodeBodyTooLarge, wantSub: "ERROR: Request body exceeds"},
			{name: "missing operation", method: http.MethodPost, body: `{"a":5,"b":2}`, wantStatus: http.StatusBadRequest, wantCode: string(calculator.CodeMissingOperation), wantSub: calculator.ErrMissingOperation.Error()},
			{name: "invalid operation", method: http.MethodPost, body: `{"operation":"bogus","a":5,"b":2}`, wantStatus: http.StatusBadRequest, wantCode: string(calculator.CodeInvalidOperation), wantSub: calculator.ErrInvalidOperation.Error()},
			{name: "missing a", method: http.MethodPost, body: `{"operation":"sqrt"}`, wantStatus: http.StatusBadRequest, wantCode: string(calculator.CodeMissingFirstOperand), wantSub: calculator.ErrMissingFirstOperand.Error()},
			{name: "missing b on binary op", method: http.MethodPost, body: `{"operation":"multiply","a":5}`, wantStatus: http.StatusBadRequest, wantCode: string(calculator.CodeMissingSecondOperand), wantSub: calculator.ErrMissingSecondOperand.Error()},
			{name: "sqrt with unexpected b", method: http.MethodPost, body: `{"operation":"sqrt","a":25,"b":5}`, wantStatus: http.StatusBadRequest, wantCode: string(calculator.CodeUnexpectedOperand), wantSub: calculator.ErrUnexpectedOperand.Error()},
			{name: "division by zero", method: http.MethodPost, body: `{"operation":"divide","a":5,"b":0}`, wantStatus: http.StatusUnprocessableEntity, wantCode: string(calculator.CodeDivisionByZero), wantSub: calculator.ErrDivisionByZero.Error()},
			{name: "zero divided by zero", method: http.MethodPost, body: `{"operation":"divide","a":0,"b":0}`, wantStatus: http.StatusUnprocessableEntity, wantCode: string(calculator.CodeDivisionByZero), wantSub: calculator.ErrDivisionByZero.Error()},
			{name: "negative sqrt", method: http.MethodPost, body: `{"operation":"sqrt","a":-16}`, wantStatus: http.StatusUnprocessableEntity, wantCode: string(calculator.CodeNegativeSqrt), wantSub: calculator.ErrNegativeSqrt.Error()},
			{name: "zero negative exponent", method: http.MethodPost, body: `{"operation":"exponent","a":0,"b":-2}`, wantStatus: http.StatusUnprocessableEntity, wantCode: string(calculator.CodeZeroNegativeExponent), wantSub: calculator.ErrZeroNegativeExponent.Error()},
			{name: "negative base fractional exponent (-8)^0.5", method: http.MethodPost, body: `{"operation":"exponent","a":-8,"b":0.5}`, wantStatus: http.StatusUnprocessableEntity, wantCode: string(calculator.CodeNonRealResult), wantSub: "ERROR: Result is not a real number"},
			{name: "overflow multiply", method: http.MethodPost, body: `{"operation":"multiply","a":1e308,"b":2}`, wantStatus: http.StatusUnprocessableEntity, wantCode: string(calculator.CodeNumericOverflow), wantSub: calculator.ErrOverflow.Error()},
			{name: "overflow exponent", method: http.MethodPost, body: `{"operation":"exponent","a":1e308,"b":2}`, wantStatus: http.StatusUnprocessableEntity, wantCode: string(calculator.CodeNumericOverflow), wantSub: calculator.ErrOverflow.Error()},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				req, err := http.NewRequest(tc.method, srv.URL+"/api/calculate", bytes.NewBufferString(tc.body))
				if err != nil {
					t.Fatalf("NewRequest failed: %v", err)
				}
				req.Header.Set("Content-Type", "application/json")

				resp, err := client.Do(req)
				if err != nil {
					t.Fatalf("request failed: %v", err)
				}
				defer resp.Body.Close()

				if resp.StatusCode != tc.wantStatus {
					t.Fatalf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
				}
				if tc.wantStatus == http.StatusMethodNotAllowed {
					if allow := resp.Header.Get("Allow"); allow != http.MethodPost {
						t.Fatalf("Allow = %q, want %q", allow, http.MethodPost)
					}
				}
				if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
					t.Fatalf("Content-Type = %q, want %q", ct, "application/json")
				}
				assertCORSHeaders(t, resp.Header)

				var payload ErrorResponse
				if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
					t.Fatalf("decode failed: %v", err)
				}
				if payload.Code != tc.wantCode {
					t.Fatalf("code = %q, want %q", payload.Code, tc.wantCode)
				}
				if !strings.HasPrefix(payload.Error, "ERROR: ") {
					t.Fatalf("error = %q, want \"ERROR: \" prefix", payload.Error)
				}
				if !strings.Contains(payload.Error, tc.wantSub) {
					t.Fatalf("error = %q, want substring %q", payload.Error, tc.wantSub)
				}
			})
		}
	})
}

func TestResolveStaticDir(t *testing.T) {
	t.Run("empty when unset", func(t *testing.T) {
		t.Setenv("STATIC_DIR", "")
		if got := resolveStaticDir(); got != "" {
			t.Fatalf("resolveStaticDir() = %q, want empty", got)
		}
	})

	t.Run("trimmed when configured", func(t *testing.T) {
		t.Setenv("STATIC_DIR", "  /app/static  ")
		if got := resolveStaticDir(); got != "/app/static" {
			t.Fatalf("resolveStaticDir() = %q, want %q", got, "/app/static")
		}
	})
}

func TestIntegrationWithStaticFrontend(t *testing.T) {
	staticDir := t.TempDir()
	assetsDir := filepath.Join(staticDir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		t.Fatalf("mkdir assets failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(staticDir, "index.html"), []byte("<!doctype html><html><body><div id=\"root\"></div></body></html>"), 0o644); err != nil {
		t.Fatalf("write index.html failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(assetsDir, "app.js"), []byte("console.log('ok');"), 0o644); err != nil {
		t.Fatalf("write app.js failed: %v", err)
	}

	srv := httptest.NewServer(NewHandlerWithStatic(staticDir))
	defer srv.Close()
	client := srv.Client()

	t.Run("GET / serves index.html", func(t *testing.T) {
		resp, err := client.Get(srv.URL + "/")
		if err != nil {
			t.Fatalf("GET / failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
		}
		body, _ := io.ReadAll(resp.Body)
		if !strings.Contains(string(body), `<div id="root">`) {
			t.Fatalf("body = %q, expected root div", string(body))
		}
	})

	t.Run("GET /assets/app.js serves static asset", func(t *testing.T) {
		resp, err := client.Get(srv.URL + "/assets/app.js")
		if err != nil {
			t.Fatalf("GET asset failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
		}
		body, _ := io.ReadAll(resp.Body)
		if !strings.Contains(string(body), "console.log('ok')") {
			t.Fatalf("body = %q, expected js asset", string(body))
		}
	})

	t.Run("GET /unknown-page falls back to index.html", func(t *testing.T) {
		resp, err := client.Get(srv.URL + "/unknown-page")
		if err != nil {
			t.Fatalf("GET SPA route failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
		}
		body, _ := io.ReadAll(resp.Body)
		if !strings.Contains(string(body), `<div id="root">`) {
			t.Fatalf("body = %q, expected index.html fallback", string(body))
		}
	})

	t.Run("GET /api/unknown and /api still return 404 JSON", func(t *testing.T) {
		for _, p := range []string{"/api/unknown", "/api"} {
			resp, err := client.Get(srv.URL + p)
			if err != nil {
				t.Fatalf("GET %s failed: %v", p, err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusNotFound {
				t.Fatalf("%s status = %d, want %d", p, resp.StatusCode, http.StatusNotFound)
			}
			var errResp ErrorResponse
			if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
				t.Fatalf("decode failed for %s: %v", p, err)
			}
			if errResp.Code != CodeNotFound {
				t.Fatalf("%s code = %q, want %q", p, errResp.Code, CodeNotFound)
			}
		}
	})

	t.Run("API endpoints keep working alongside static serving", func(t *testing.T) {
		healthResp, err := client.Get(srv.URL + "/api/health")
		if err != nil {
			t.Fatalf("GET /api/health failed: %v", err)
		}
		healthResp.Body.Close()
		if healthResp.StatusCode != http.StatusOK {
			t.Fatalf("/api/health status = %d, want %d", healthResp.StatusCode, http.StatusOK)
		}

		calcResp, err := client.Post(srv.URL+"/api/calculate", "application/json", strings.NewReader(`{"operation":"add","a":2,"b":3}`))
		if err != nil {
			t.Fatalf("POST /api/calculate failed: %v", err)
		}
		defer calcResp.Body.Close()
		if calcResp.StatusCode != http.StatusOK {
			t.Fatalf("/api/calculate status = %d, want %d", calcResp.StatusCode, http.StatusOK)
		}

		wrongMethod, err := client.Get(srv.URL + "/api/calculate")
		if err != nil {
			t.Fatalf("GET /api/calculate failed: %v", err)
		}
		defer wrongMethod.Body.Close()
		if wrongMethod.StatusCode != http.StatusMethodNotAllowed || wrongMethod.Header.Get("Allow") != http.MethodPost {
			t.Fatalf("GET /api/calculate = (%d, Allow=%q), want (405, POST)", wrongMethod.StatusCode, wrongMethod.Header.Get("Allow"))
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

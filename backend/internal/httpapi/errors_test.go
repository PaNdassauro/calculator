package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"calculator/backend/internal/calculator"
)

func TestClassifyDecodeError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
		wantSub    string
	}{
		{
			name:       "empty body EOF",
			err:        io.EOF,
			wantStatus: http.StatusBadRequest,
			wantCode:   CodeEmptyBody,
			wantSub:    "empty",
		},
		{
			name:       "body too large",
			err:        &http.MaxBytesError{Limit: 1024},
			wantStatus: http.StatusRequestEntityTooLarge,
			wantCode:   CodeBodyTooLarge,
			wantSub:    "maximum allowed size",
		},
		{
			name:       "type error for a",
			err:        &json.UnmarshalTypeError{Field: "a", Value: "string"},
			wantStatus: http.StatusBadRequest,
			wantCode:   CodeInvalidFieldType,
			wantSub:    "Field 'a'",
		},
		{
			name:       "type error for b",
			err:        &json.UnmarshalTypeError{Field: "b", Value: "bool"},
			wantStatus: http.StatusBadRequest,
			wantCode:   CodeInvalidFieldType,
			wantSub:    "Field 'b'",
		},
		{
			name:       "type error for operation",
			err:        &json.UnmarshalTypeError{Field: "operation", Value: "number"},
			wantStatus: http.StatusBadRequest,
			wantCode:   CodeInvalidFieldType,
			wantSub:    "Field 'operation'",
		},
		{
			name:       "type error for unknown field fallback",
			err:        &json.UnmarshalTypeError{Field: "other", Value: "array"},
			wantStatus: http.StatusBadRequest,
			wantCode:   CodeInvalidFieldType,
			wantSub:    "invalid JSON type",
		},
		{
			name:       "unknown field",
			err:        errors.New(`json: unknown field "foo"`),
			wantStatus: http.StatusBadRequest,
			wantCode:   CodeUnknownField,
			wantSub:    "unknown field",
		},
		{
			name:       "unexpected EOF",
			err:        io.ErrUnexpectedEOF,
			wantStatus: http.StatusBadRequest,
			wantCode:   CodeMalformedJSON,
			wantSub:    "Invalid JSON syntax",
		},
		{
			name:       "syntax error",
			err:        &json.SyntaxError{Offset: 4},
			wantStatus: http.StatusBadRequest,
			wantCode:   CodeMalformedJSON,
			wantSub:    "Invalid JSON syntax",
		},
		{
			name:       "fallback error",
			err:        errors.New("other decode error"),
			wantStatus: http.StatusBadRequest,
			wantCode:   CodeMalformedJSON,
			wantSub:    "Invalid JSON syntax",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status, resp := classifyDecodeError(tc.err)
			if status != tc.wantStatus {
				t.Fatalf("status = %d, want %d", status, tc.wantStatus)
			}
			if resp.Code != tc.wantCode {
				t.Fatalf("code = %q, want %q", resp.Code, tc.wantCode)
			}
			if !strings.HasPrefix(resp.Error, "ERROR: ") {
				t.Fatalf("error = %q, want \"ERROR: \" prefix", resp.Error)
			}
			if !strings.Contains(resp.Error, tc.wantSub) {
				t.Fatalf("error = %q, want substring %q", resp.Error, tc.wantSub)
			}
		})
	}
}

func TestMapCalculatorError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"missing operation", calculator.ErrMissingOperation, http.StatusBadRequest, string(calculator.CodeMissingOperation)},
		{"invalid operation", calculator.ErrInvalidOperation, http.StatusBadRequest, string(calculator.CodeInvalidOperation)},
		{"missing first operand", calculator.ErrMissingFirstOperand, http.StatusBadRequest, string(calculator.CodeMissingFirstOperand)},
		{"missing second operand", calculator.ErrMissingSecondOperand, http.StatusBadRequest, string(calculator.CodeMissingSecondOperand)},
		{"unexpected operand", calculator.ErrUnexpectedOperand, http.StatusBadRequest, string(calculator.CodeUnexpectedOperand)},
		{"invalid number", calculator.ErrInvalidNumber, http.StatusBadRequest, string(calculator.CodeInvalidNumber)},
		{"division by zero", calculator.ErrDivisionByZero, http.StatusUnprocessableEntity, string(calculator.CodeDivisionByZero)},
		{"negative sqrt", calculator.ErrNegativeSqrt, http.StatusUnprocessableEntity, string(calculator.CodeNegativeSqrt)},
		{"zero negative exponent", calculator.ErrZeroNegativeExponent, http.StatusUnprocessableEntity, string(calculator.CodeZeroNegativeExponent)},
		{"non-real result", calculator.ErrNonRealResult, http.StatusUnprocessableEntity, string(calculator.CodeNonRealResult)},
		{"overflow", calculator.ErrOverflow, http.StatusUnprocessableEntity, string(calculator.CodeNumericOverflow)},
		{"unknown internal error", errors.New("unexpected"), http.StatusInternalServerError, CodeInternalError},
	}

	seenCodes := make(map[string]bool, len(tests))
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status, resp := mapCalculatorError(tc.err)
			if status != tc.wantStatus {
				t.Fatalf("status = %d, want %d", status, tc.wantStatus)
			}
			if resp.Code != tc.wantCode {
				t.Fatalf("code = %q, want %q", resp.Code, tc.wantCode)
			}
			if !strings.HasPrefix(resp.Error, "ERROR: ") {
				t.Fatalf("error = %q, want \"ERROR: \" prefix", resp.Error)
			}
			if seenCodes[resp.Code] {
				t.Fatalf("duplicate mapped code %q", resp.Code)
			}
			seenCodes[resp.Code] = true
		})
	}
}

package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"calculator/backend/internal/calculator"
)

const (
	CodeEmptyBody        = "EMPTY_BODY"
	CodeMalformedJSON    = "MALFORMED_JSON"
	CodeInvalidFieldType = "INVALID_FIELD_TYPE"
	CodeUnknownField     = "UNKNOWN_FIELD"
	CodeTrailingData     = "TRAILING_DATA"
	CodeBodyTooLarge     = "BODY_TOO_LARGE"
	CodeMethodNotAllowed = "METHOD_NOT_ALLOWED"
	CodeNotFound         = "NOT_FOUND"
	CodeInternalError    = "INTERNAL_ERROR"
)

// ErrorResponse represents a structured JSON error returned by the HTTP API.
type ErrorResponse struct {
	Code  string `json:"code"`
	Error string `json:"error"`
}

func fieldTypeErrorMessage(field string) string {
	switch field {
	case "a":
		return "ERROR: Field 'a' must be a valid number."
	case "b":
		return "ERROR: Field 'b' must be a valid number."
	case "operation":
		return "ERROR: Field 'operation' must be a string."
	default:
		return "ERROR: One of the request fields has an invalid JSON type."
	}
}

// classifyDecodeError inspects a JSON decoding failure and maps it to a specific HTTP status,
// machine-readable code, and "ERROR: ..." explanation.
func classifyDecodeError(err error) (int, ErrorResponse) {
	if errors.Is(err, io.EOF) {
		return http.StatusBadRequest, ErrorResponse{
			Code:  CodeEmptyBody,
			Error: "ERROR: Request body is empty. Send a JSON payload with operation and operands.",
		}
	}

	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return http.StatusRequestEntityTooLarge, ErrorResponse{
			Code:  CodeBodyTooLarge,
			Error: "ERROR: Request body exceeds the maximum allowed size.",
		}
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return http.StatusBadRequest, ErrorResponse{
			Code:  CodeInvalidFieldType,
			Error: fieldTypeErrorMessage(typeErr.Field),
		}
	}

	if strings.HasPrefix(err.Error(), "json: unknown field ") {
		return http.StatusBadRequest, ErrorResponse{
			Code:  CodeUnknownField,
			Error: "ERROR: Request contains an unknown field. Only operation, a, and b are allowed.",
		}
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) || errors.Is(err, io.ErrUnexpectedEOF) {
		return http.StatusBadRequest, ErrorResponse{
			Code:  CodeMalformedJSON,
			Error: "ERROR: Invalid JSON syntax in request body.",
		}
	}

	return http.StatusBadRequest, ErrorResponse{
		Code:  CodeMalformedJSON,
		Error: "ERROR: Invalid JSON syntax in request body.",
	}
}

// mapCalculatorError translates a calculator domain or validation error into an HTTP status
// (400 for input validation, 422 for mathematical edge cases, 500 for unexpected errors)
// and a structured ErrorResponse.
func mapCalculatorError(err error) (int, ErrorResponse) {
	var calcErr *calculator.CalcError
	if !errors.As(err, &calcErr) {
		return http.StatusInternalServerError, ErrorResponse{
			Code:  CodeInternalError,
			Error: "ERROR: An unexpected internal error occurred while processing the calculation.",
		}
	}

	status := http.StatusUnprocessableEntity
	switch calcErr.Code {
	case calculator.CodeMissingOperation,
		calculator.CodeInvalidOperation,
		calculator.CodeMissingFirstOperand,
		calculator.CodeMissingSecondOperand,
		calculator.CodeUnexpectedOperand,
		calculator.CodeInvalidNumber:
		status = http.StatusBadRequest
	}

	return status, ErrorResponse{
		Code:  string(calcErr.Code),
		Error: calcErr.Message,
	}
}

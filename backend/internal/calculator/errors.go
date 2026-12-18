package calculator

import "errors"

// ErrorCode is a machine-readable identifier for a distinct calculation or validation error.
type ErrorCode string

const (
	CodeMissingOperation     ErrorCode = "MISSING_OPERATION"
	CodeInvalidOperation     ErrorCode = "INVALID_OPERATION"
	CodeMissingFirstOperand  ErrorCode = "MISSING_FIRST_OPERAND"
	CodeMissingSecondOperand ErrorCode = "MISSING_SECOND_OPERAND"
	CodeUnexpectedOperand    ErrorCode = "UNEXPECTED_OPERAND"
	CodeInvalidNumber        ErrorCode = "INVALID_NUMBER"
	CodeDivisionByZero       ErrorCode = "DIVISION_BY_ZERO"
	CodeNegativeSqrt         ErrorCode = "NEGATIVE_SQRT"
	CodeZeroNegativeExponent ErrorCode = "ZERO_NEGATIVE_EXPONENT"
	CodeNonRealResult        ErrorCode = "NON_REAL_RESULT"
	CodeNumericOverflow      ErrorCode = "NUMERIC_OVERFLOW"
)

// CalcError represents a categorized calculator failure with a machine-readable code
// and a clear explanation formatted with an "ERROR: " prefix.
type CalcError struct {
	Code     ErrorCode
	Message  string
	sentinel error
}

// Error returns the formatted error explanation.
func (e *CalcError) Error() string {
	return e.Message
}

// Unwrap returns the underlying sentinel error for errors.Is matching.
func (e *CalcError) Unwrap() error {
	return e.sentinel
}

func newCalcError(code ErrorCode, message string) *CalcError {
	return &CalcError{
		Code:     code,
		Message:  message,
		sentinel: errors.New(message),
	}
}

var (
	ErrMissingOperation     = newCalcError(CodeMissingOperation, "ERROR: Operation is required. Choose add, subtract, multiply, divide, exponent, sqrt, or percent.")
	ErrInvalidOperation     = newCalcError(CodeInvalidOperation, "ERROR: Unsupported operation. Use add, subtract, multiply, divide, exponent, sqrt, or percent.")
	ErrMissingFirstOperand  = newCalcError(CodeMissingFirstOperand, "ERROR: First operand (a) is required.")
	ErrMissingSecondOperand = newCalcError(CodeMissingSecondOperand, "ERROR: Second operand (b) is required for this operation.")
	ErrUnexpectedOperand    = newCalcError(CodeUnexpectedOperand, "ERROR: Second operand (b) is not allowed for this operation.")
	ErrInvalidNumber        = newCalcError(CodeInvalidNumber, "ERROR: Input must be a valid finite number.")
	ErrDivisionByZero       = newCalcError(CodeDivisionByZero, "ERROR: Division by zero is undefined. Use a non-zero divisor.")
	ErrNegativeSqrt         = newCalcError(CodeNegativeSqrt, "ERROR: Result is not a real number (cannot take the square root of a negative number).")
	ErrZeroNegativeExponent = newCalcError(CodeZeroNegativeExponent, "ERROR: Raising zero to a negative power is undefined (equivalent to dividing by zero).")
	ErrNonRealResult        = newCalcError(CodeNonRealResult, "ERROR: Result is not a real number (cannot raise a negative number to a fractional exponent).")
	ErrOverflow             = newCalcError(CodeNumericOverflow, "ERROR: Result exceeds the maximum representable number (numeric overflow).")
)

// ErrorCodeOf extracts the ErrorCode from err when err wraps a *CalcError.
func ErrorCodeOf(err error) (ErrorCode, bool) {
	var calcErr *CalcError
	if errors.As(err, &calcErr) {
		return calcErr.Code, true
	}
	return "", false
}

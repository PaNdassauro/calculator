package calculator

import (
	"errors"
	"strings"
	"testing"
)

func TestCalcErrorsAreDistinctAndFriendly(t *testing.T) {
	all := []*CalcError{
		ErrMissingOperation,
		ErrInvalidOperation,
		ErrMissingFirstOperand,
		ErrMissingSecondOperand,
		ErrUnexpectedOperand,
		ErrInvalidNumber,
		ErrDivisionByZero,
		ErrNegativeSqrt,
		ErrZeroNegativeExponent,
		ErrNonRealResult,
		ErrOverflow,
	}

	seenCodes := make(map[ErrorCode]bool, len(all))
	seenMessages := make(map[string]bool, len(all))

	for _, calcErr := range all {
		if calcErr.Code == "" {
			t.Fatalf("expected non-empty code for error %v", calcErr)
		}
		if !strings.HasPrefix(calcErr.Error(), "ERROR: ") {
			t.Fatalf("expected \"ERROR: \" prefix for code %q, got %q", calcErr.Code, calcErr.Error())
		}
		if calcErr.Unwrap() == nil {
			t.Fatalf("expected non-nil Unwrap() for code %q", calcErr.Code)
		}
		if seenCodes[calcErr.Code] {
			t.Fatalf("duplicate error code %q", calcErr.Code)
		}
		if seenMessages[calcErr.Error()] {
			t.Fatalf("duplicate error message %q", calcErr.Error())
		}
		seenCodes[calcErr.Code] = true
		seenMessages[calcErr.Error()] = true

		if !errors.Is(calcErr, calcErr) {
			t.Fatalf("errors.Is failed for %q", calcErr.Code)
		}
		code, ok := ErrorCodeOf(calcErr)
		if !ok || code != calcErr.Code {
			t.Fatalf("ErrorCodeOf(%v) = (%q, %v), want (%q, true)", calcErr, code, ok, calcErr.Code)
		}
	}

	if code, ok := ErrorCodeOf(errors.New("plain error")); ok || code != "" {
		t.Fatalf("ErrorCodeOf(plain) = (%q, %v), want (\"\", false)", code, ok)
	}
}

func TestIsValidOperation(t *testing.T) {
	valid := []Operation{OpAdd, OpSubtract, OpMultiply, OpDivide, OpExponent, OpSqrt, OpPercent}
	for _, op := range valid {
		if !IsValidOperation(op) {
			t.Fatalf("IsValidOperation(%q) = false, want true", op)
		}
	}

	invalid := []Operation{"", "modulo", "pow", "ADD"}
	for _, op := range invalid {
		if IsValidOperation(op) {
			t.Fatalf("IsValidOperation(%q) = true, want false", op)
		}
	}
}

func TestIsBinaryOperation(t *testing.T) {
	binary := []Operation{OpAdd, OpSubtract, OpMultiply, OpDivide, OpExponent}
	for _, op := range binary {
		if !IsBinaryOperation(op) {
			t.Fatalf("IsBinaryOperation(%q) = false, want true", op)
		}
	}

	nonBinary := []Operation{OpSqrt, OpPercent, "", "unknown"}
	for _, op := range nonBinary {
		if IsBinaryOperation(op) {
			t.Fatalf("IsBinaryOperation(%q) = true, want false", op)
		}
	}
}

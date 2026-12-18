package calculator

import (
	"errors"
	"math"
	"testing"
)

func floatPtr(v float64) *float64 {
	return &v
}

func assertFloatEqual(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-12 {
		t.Fatalf("got %v, want %v", got, want)
	}
	if want == 0 && math.Signbit(got) {
		t.Fatalf("got negative zero (-0), want positive zero (+0)")
	}
}

func TestValidateFinite(t *testing.T) {
	tests := []struct {
		name    string
		input   float64
		wantErr error
	}{
		{name: "zero", input: 0, wantErr: nil},
		{name: "positive", input: 42.5, wantErr: nil},
		{name: "negative", input: -1e10, wantErr: nil},
		{name: "nan", input: math.NaN(), wantErr: ErrInvalidNumber},
		{name: "positive inf", input: math.Inf(1), wantErr: ErrOverflow},
		{name: "negative inf", input: math.Inf(-1), wantErr: ErrOverflow},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateFinite(tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("validateFinite(%v) err = %v, want %v", tc.input, err, tc.wantErr)
			}
		})
	}
}

func TestNormalizeZero(t *testing.T) {
	negZero := math.Copysign(0, -1)
	if !math.Signbit(negZero) {
		t.Fatal("expected negative zero input")
	}

	got := normalizeZero(negZero)
	if got != 0 || math.Signbit(got) {
		t.Fatalf("normalizeZero(-0) = %v (signbit=%v), want +0", got, math.Signbit(got))
	}

	if got := normalizeZero(3.5); got != 3.5 {
		t.Fatalf("normalizeZero(3.5) = %v, want 3.5", got)
	}
	if got := normalizeZero(-3.5); got != -3.5 {
		t.Fatalf("normalizeZero(-3.5) = %v, want -3.5", got)
	}
}

func TestAdd(t *testing.T) {
	negZero := math.Copysign(0, -1)
	tests := []struct {
		name    string
		a, b    float64
		want    float64
		wantErr error
	}{
		{name: "positives", a: 2, b: 3, want: 5},
		{name: "negatives", a: -4, b: -6, want: -10},
		{name: "decimals", a: 0.1, b: 0.2, want: 0.3},
		{name: "zeroes", a: negZero, b: negZero, want: 0},
		{name: "overflow", a: 1e308, b: 1e308, wantErr: ErrOverflow},
		{name: "nan a", a: math.NaN(), b: 1, wantErr: ErrInvalidNumber},
		{name: "inf b", a: 1, b: math.Inf(1), wantErr: ErrOverflow},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Add(tc.a, tc.b)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Add(%v, %v) err = %v, want %v", tc.a, tc.b, err, tc.wantErr)
			}
			if tc.wantErr == nil {
				assertFloatEqual(t, got, tc.want)
			}
		})
	}
}

func TestSubtract(t *testing.T) {
	negZero := math.Copysign(0, -1)
	tests := []struct {
		name    string
		a, b    float64
		want    float64
		wantErr error
	}{
		{name: "positives", a: 10, b: 4, want: 6},
		{name: "negative result", a: 4, b: 10, want: -6},
		{name: "decimals", a: 5.5, b: 2.25, want: 3.25},
		{name: "negative zero normalization", a: negZero, b: 0, want: 0},
		{name: "overflow", a: -1e308, b: 1e308, wantErr: ErrOverflow},
		{name: "nan b", a: 5, b: math.NaN(), wantErr: ErrInvalidNumber},
		{name: "inf a", a: math.Inf(-1), b: 1, wantErr: ErrOverflow},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Subtract(tc.a, tc.b)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Subtract(%v, %v) err = %v, want %v", tc.a, tc.b, err, tc.wantErr)
			}
			if tc.wantErr == nil {
				assertFloatEqual(t, got, tc.want)
			}
		})
	}
}

func TestMultiply(t *testing.T) {
	tests := []struct {
		name    string
		a, b    float64
		want    float64
		wantErr error
	}{
		{name: "positives", a: 6, b: 7, want: 42},
		{name: "negatives", a: -3, b: -5, want: 15},
		{name: "decimals", a: 2.5, b: 0.4, want: 1},
		{name: "zero with negative normalizes", a: 0, b: -5, want: 0},
		{name: "overflow", a: 1e308, b: 2, wantErr: ErrOverflow},
		{name: "nan a", a: math.NaN(), b: 2, wantErr: ErrInvalidNumber},
		{name: "inf b", a: 2, b: math.Inf(1), wantErr: ErrOverflow},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Multiply(tc.a, tc.b)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Multiply(%v, %v) err = %v, want %v", tc.a, tc.b, err, tc.wantErr)
			}
			if tc.wantErr == nil {
				assertFloatEqual(t, got, tc.want)
			}
		})
	}
}

func TestDivide(t *testing.T) {
	negZero := math.Copysign(0, -1)
	tests := []struct {
		name    string
		a, b    float64
		want    float64
		wantErr error
	}{
		{name: "exact", a: 20, b: 4, want: 5},
		{name: "negatives", a: -9, b: 3, want: -3},
		{name: "decimals", a: 1.5, b: 0.5, want: 3},
		{name: "negative zero numerator", a: negZero, b: 5, want: 0},
		{name: "zero divided by negative", a: 0, b: -5, want: 0},
		{name: "divide by zero", a: 10, b: 0, wantErr: ErrDivisionByZero},
		{name: "zero divided by zero", a: 0, b: 0, wantErr: ErrDivisionByZero},
		{name: "divide by negative zero", a: 10, b: negZero, wantErr: ErrDivisionByZero},
		{name: "overflow", a: 1e308, b: 0.1, wantErr: ErrOverflow},
		{name: "nan a", a: math.NaN(), b: 2, wantErr: ErrInvalidNumber},
		{name: "inf b", a: 2, b: math.Inf(1), wantErr: ErrOverflow},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Divide(tc.a, tc.b)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Divide(%v, %v) err = %v, want %v", tc.a, tc.b, err, tc.wantErr)
			}
			if tc.wantErr == nil {
				assertFloatEqual(t, got, tc.want)
			}
		})
	}
}

func TestExponent(t *testing.T) {
	tests := []struct {
		name    string
		a, b    float64
		want    float64
		wantErr error
	}{
		{name: "positive integer power", a: 2, b: 10, want: 1024},
		{name: "zero exponent", a: 5, b: 0, want: 1},
		{name: "negative exponent", a: 2, b: -2, want: 0.25},
		{name: "fractional exponent", a: 9, b: 0.5, want: 3},
		{name: "negative base integer exponent", a: -2, b: 3, want: -8},
		{name: "negative base fractional exponent", a: -8, b: 0.5, wantErr: ErrNonRealResult},
		{name: "overflow", a: 1e308, b: 2, wantErr: ErrOverflow},
		{name: "zero negative exponent", a: 0, b: -1, wantErr: ErrZeroNegativeExponent},
		{name: "nan a", a: math.NaN(), b: 2, wantErr: ErrInvalidNumber},
		{name: "inf b", a: 2, b: math.Inf(1), wantErr: ErrOverflow},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Exponent(tc.a, tc.b)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Exponent(%v, %v) err = %v, want %v", tc.a, tc.b, err, tc.wantErr)
			}
			if tc.wantErr == nil {
				assertFloatEqual(t, got, tc.want)
			}
		})
	}
}

func TestSqrt(t *testing.T) {
	negZero := math.Copysign(0, -1)
	tests := []struct {
		name    string
		a       float64
		want    float64
		wantErr error
	}{
		{name: "perfect square", a: 16, want: 4},
		{name: "decimal", a: 2.25, want: 1.5},
		{name: "zero", a: 0, want: 0},
		{name: "negative zero", a: negZero, want: 0},
		{name: "negative number", a: -9, wantErr: ErrNegativeSqrt},
		{name: "nan", a: math.NaN(), wantErr: ErrInvalidNumber},
		{name: "inf", a: math.Inf(1), wantErr: ErrOverflow},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Sqrt(tc.a)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Sqrt(%v) err = %v, want %v", tc.a, err, tc.wantErr)
			}
			if tc.wantErr == nil {
				assertFloatEqual(t, got, tc.want)
			}
		})
	}
}

func TestPercent(t *testing.T) {
	negZero := math.Copysign(0, -1)
	tests := []struct {
		name    string
		a       float64
		want    float64
		wantErr error
	}{
		{name: "whole number", a: 50, want: 0.5},
		{name: "negative", a: -25, want: -0.25},
		{name: "decimal", a: 12.5, want: 0.125},
		{name: "zero", a: 0, want: 0},
		{name: "negative zero", a: negZero, want: 0},
		{name: "nan", a: math.NaN(), wantErr: ErrInvalidNumber},
		{name: "inf", a: math.Inf(-1), wantErr: ErrOverflow},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Percent(tc.a)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Percent(%v) err = %v, want %v", tc.a, err, tc.wantErr)
			}
			if tc.wantErr == nil {
				assertFloatEqual(t, got, tc.want)
			}
		})
	}
}

func TestPercentOf(t *testing.T) {
	negZero := math.Copysign(0, -1)
	tests := []struct {
		name      string
		base, pct float64
		want      float64
		wantErr   error
	}{
		{name: "whole numbers", base: 200, pct: 10, want: 20},
		{name: "decimals", base: 150, pct: 12.5, want: 18.75},
		{name: "negative base", base: -200, pct: 10, want: -20},
		{name: "zero pct", base: 200, pct: 0, want: 0},
		{name: "negative zero normalization", base: -200, pct: negZero, want: 0},
		{name: "overflow", base: 1e308, pct: 200, wantErr: ErrOverflow},
		{name: "nan base", base: math.NaN(), pct: 10, wantErr: ErrInvalidNumber},
		{name: "inf pct", base: 200, pct: math.Inf(1), wantErr: ErrOverflow},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := PercentOf(tc.base, tc.pct)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("PercentOf(%v, %v) err = %v, want %v", tc.base, tc.pct, err, tc.wantErr)
			}
			if tc.wantErr == nil {
				assertFloatEqual(t, got, tc.want)
			}
		})
	}
}

func TestCalculate(t *testing.T) {
	tests := []struct {
		name    string
		op      Operation
		a       float64
		b       *float64
		want    float64
		wantErr error
	}{
		{name: "add", op: OpAdd, a: 3, b: floatPtr(4), want: 7},
		{name: "subtract", op: OpSubtract, a: 10, b: floatPtr(3), want: 7},
		{name: "multiply", op: OpMultiply, a: 3, b: floatPtr(5), want: 15},
		{name: "divide", op: OpDivide, a: 15, b: floatPtr(3), want: 5},
		{name: "exponent", op: OpExponent, a: 2, b: floatPtr(4), want: 16},
		{name: "sqrt without b", op: OpSqrt, a: 25, b: nil, want: 5},
		{name: "sqrt rejects unexpected b", op: OpSqrt, a: 25, b: floatPtr(99), wantErr: ErrUnexpectedOperand},
		{name: "percent without b", op: OpPercent, a: 80, b: nil, want: 0.8},
		{name: "percent of base with b", op: OpPercent, a: 200, b: floatPtr(10), want: 20},
		{name: "add missing b", op: OpAdd, a: 1, b: nil, wantErr: ErrMissingSecondOperand},
		{name: "subtract missing b", op: OpSubtract, a: 1, b: nil, wantErr: ErrMissingSecondOperand},
		{name: "multiply missing b", op: OpMultiply, a: 1, b: nil, wantErr: ErrMissingSecondOperand},
		{name: "divide missing b", op: OpDivide, a: 1, b: nil, wantErr: ErrMissingSecondOperand},
		{name: "exponent missing b", op: OpExponent, a: 1, b: nil, wantErr: ErrMissingSecondOperand},
		{name: "missing operation", op: Operation(""), a: 10, b: floatPtr(2), wantErr: ErrMissingOperation},
		{name: "unknown operation", op: Operation("modulo"), a: 10, b: floatPtr(2), wantErr: ErrInvalidOperation},
		{name: "nan a", op: OpAdd, a: math.NaN(), b: floatPtr(1), wantErr: ErrInvalidNumber},
		{name: "inf a", op: OpSqrt, a: math.Inf(1), b: nil, wantErr: ErrOverflow},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Calculate(tc.op, tc.a, tc.b)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Calculate(%q, %v, %v) err = %v, want %v", tc.op, tc.a, tc.b, err, tc.wantErr)
			}
			if tc.wantErr != nil {
				wantCode, _ := ErrorCodeOf(tc.wantErr)
				gotCode, ok := ErrorCodeOf(err)
				if !ok || gotCode != wantCode {
					t.Fatalf("ErrorCodeOf(err) = (%q, %v), want (%q, true)", gotCode, ok, wantCode)
				}
			}
			if tc.wantErr == nil {
				assertFloatEqual(t, got, tc.want)
			}
		})
	}
}

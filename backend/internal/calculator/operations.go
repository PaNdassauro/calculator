package calculator

import "math"

// Operation identifies a supported calculator operation.
type Operation string

const (
	OpAdd      Operation = "add"
	OpSubtract Operation = "subtract"
	OpMultiply Operation = "multiply"
	OpDivide   Operation = "divide"
	OpExponent Operation = "exponent"
	OpSqrt     Operation = "sqrt"
	OpPercent  Operation = "percent"
)

var binaryOps = map[Operation]func(float64, float64) (float64, error){
	OpAdd:      Add,
	OpSubtract: Subtract,
	OpMultiply: Multiply,
	OpDivide:   Divide,
	OpExponent: Exponent,
}

var unaryOps = map[Operation]func(float64) (float64, error){
	OpSqrt:    Sqrt,
	OpPercent: Percent,
}

// IsValidOperation reports whether op is a recognized unary or binary operation.
func IsValidOperation(op Operation) bool {
	if _, ok := unaryOps[op]; ok {
		return true
	}
	_, ok := binaryOps[op]
	return ok
}

// IsBinaryOperation reports whether op requires two operands (a and b).
func IsBinaryOperation(op Operation) bool {
	_, ok := binaryOps[op]
	return ok
}

// validateFinite ensures v is a finite floating-point number.
func validateFinite(v float64) error {
	if math.IsNaN(v) {
		return ErrInvalidNumber
	}
	if math.IsInf(v, 0) {
		return ErrOverflow
	}
	return nil
}

// normalizeZero converts negative zero (-0) to positive zero (0).
func normalizeZero(v float64) float64 {
	if v == 0 {
		return 0
	}
	return v
}

func finalizeResult(v float64) (float64, error) {
	if err := validateFinite(v); err != nil {
		return 0, err
	}
	return normalizeZero(v), nil
}

func runBinary(a, b float64, fn func(float64, float64) (float64, error)) (float64, error) {
	if err := validateFinite(a); err != nil {
		return 0, err
	}
	if err := validateFinite(b); err != nil {
		return 0, err
	}
	res, err := fn(a, b)
	if err != nil {
		return 0, err
	}
	return finalizeResult(res)
}

func runUnary(a float64, fn func(float64) (float64, error)) (float64, error) {
	if err := validateFinite(a); err != nil {
		return 0, err
	}
	res, err := fn(a)
	if err != nil {
		return 0, err
	}
	return finalizeResult(res)
}

// Add returns the sum of a and b.
func Add(a, b float64) (float64, error) {
	return runBinary(a, b, func(x, y float64) (float64, error) {
		return x + y, nil
	})
}

// Subtract returns the difference a - b.
func Subtract(a, b float64) (float64, error) {
	return runBinary(a, b, func(x, y float64) (float64, error) {
		return x - y, nil
	})
}

// Multiply returns the product of a and b.
func Multiply(a, b float64) (float64, error) {
	return runBinary(a, b, func(x, y float64) (float64, error) {
		return x * y, nil
	})
}

// Divide returns the quotient a / b, or ErrDivisionByZero when b is zero.
func Divide(a, b float64) (float64, error) {
	return runBinary(a, b, func(x, y float64) (float64, error) {
		if y == 0 {
			return 0, ErrDivisionByZero
		}
		return x / y, nil
	})
}

// Exponent returns a raised to the power b, rejecting zero to a negative power
// and negative bases with fractional exponents as distinct domain errors.
func Exponent(a, b float64) (float64, error) {
	return runBinary(a, b, func(x, y float64) (float64, error) {
		if x == 0 && y < 0 {
			return 0, ErrZeroNegativeExponent
		}
		if x < 0 && math.Trunc(y) != y {
			return 0, ErrNonRealResult
		}
		return math.Pow(x, y), nil
	})
}

// Sqrt returns the square root of a, or ErrNegativeSqrt when a is negative.
func Sqrt(a float64) (float64, error) {
	return runUnary(a, func(x float64) (float64, error) {
		if x < 0 {
			return 0, ErrNegativeSqrt
		}
		return math.Sqrt(x), nil
	})
}

// Percent returns a divided by 100.
func Percent(a float64) (float64, error) {
	return runUnary(a, func(x float64) (float64, error) {
		return x / 100, nil
	})
}

// PercentOf returns pct percent of base (base * pct / 100).
func PercentOf(base, pct float64) (float64, error) {
	return runBinary(base, pct, func(x, y float64) (float64, error) {
		return x * (y / 100), nil
	})
}

// Calculate dispatches the requested operation using operand a and optional operand b.
func Calculate(op Operation, a float64, b *float64) (float64, error) {
	if op == "" {
		return 0, ErrMissingOperation
	}
	if !IsValidOperation(op) {
		return 0, ErrInvalidOperation
	}
	if err := validateFinite(a); err != nil {
		return 0, err
	}
	if op == OpPercent {
		if b != nil {
			return PercentOf(a, *b)
		}
		return Percent(a)
	}
	if fn, ok := unaryOps[op]; ok {
		if b != nil {
			return 0, ErrUnexpectedOperand
		}
		return fn(a)
	}
	fn := binaryOps[op]
	if b == nil {
		return 0, ErrMissingSecondOperand
	}
	return fn(a, *b)
}

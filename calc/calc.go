package calc

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

var ErrDivideByZero = errors.New("divide by zero")

type InputError struct {
	Input  string
	Reason string
}

func (e *InputError) Error() string {
	return fmt.Sprintf("invalid input %q: %s", e.Input, e.Reason)
}

func Add(a, b float64) float64 { return a + b }
func Sub(a, b float64) float64 { return a - b }
func Mul(a, b float64) float64 { return a * b }

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("divide %v by %v: %w", a, b, ErrDivideByZero)
	}
	return round2(a / b), nil
}

func Parse(s string) (float64, error) {
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, &InputError{Input: s, Reason: "not a number"}
	}
	return n, nil
}

func Calculate(a float64, op string, b float64) (float64, error) {
	switch op {
	case "+":
		return Add(a, b), nil
	case "-":
		return Sub(a, b), nil
	case "*":
		return Mul(a, b), nil
	case "/":
		return Divide(a, b)
	}
	return 0, &InputError{Input: op, Reason: "operator must be one of + - * /"}
}

func round2(n float64) float64 {
	return math.Round(n*100) / 100
}

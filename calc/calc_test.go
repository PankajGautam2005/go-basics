package calc

import (
	"errors"
	"testing"
)

func TestBasicOperations(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Errorf("Add(2, 3) = %v, want 5", got)
	}
	if got := Sub(2, 3); got != -1 {
		t.Errorf("Sub(2, 3) = %v, want -1", got)
	}
	if got := Mul(2, 3); got != 6 {
		t.Errorf("Mul(2, 3) = %v, want 6", got)
	}
}

func TestDivide(t *testing.T) {
	got, err := Divide(10, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 2.5 {
		t.Errorf("Divide(10, 4) = %v, want 2.5", got)
	}

	got, err = Divide(10, 3)
	if err != nil || got != 3.33 {
		t.Errorf("Divide(10, 3) = %v, %v, want 3.33, nil", got, err)
	}
}

func TestDivideByZero(t *testing.T) {
	_, err := Divide(1, 0)
	if !errors.Is(err, ErrDivideByZero) {
		t.Fatalf("error = %v, want ErrDivideByZero", err)
	}
	if err == ErrDivideByZero {
		t.Error("error should be wrapped, not the sentinel itself")
	}
}

func TestParse(t *testing.T) {
	if got, err := Parse("2.5"); err != nil || got != 2.5 {
		t.Errorf("Parse(2.5) = %v, %v", got, err)
	}

	_, err := Parse("abc")
	var inputErr *InputError
	if !errors.As(err, &inputErr) {
		t.Fatalf("error = %v, want *InputError", err)
	}
	if inputErr.Input != "abc" {
		t.Errorf("Input = %q, want abc", inputErr.Input)
	}
}

func TestCalculate(t *testing.T) {
	tests := []struct {
		a, b float64
		op   string
		want float64
	}{
		{10, 2, "+", 12},
		{10, 2, "-", 8},
		{10, 2, "*", 20},
		{10, 2, "/", 5},
	}
	for _, tt := range tests {
		got, err := Calculate(tt.a, tt.op, tt.b)
		if err != nil || got != tt.want {
			t.Errorf("Calculate(%v %s %v) = %v, %v, want %v", tt.a, tt.op, tt.b, got, err, tt.want)
		}
	}

	_, err := Calculate(1, "%", 2)
	var inputErr *InputError
	if !errors.As(err, &inputErr) {
		t.Errorf("unknown operator error = %v, want *InputError", err)
	}
}

func TestRound2(t *testing.T) {
	tests := []struct{ in, want float64 }{
		{3.14159, 3.14},
		{2.675, 2.68},
		{-1.239, -1.24},
		{5, 5},
	}
	for _, tt := range tests {
		if got := round2(tt.in); got != tt.want {
			t.Errorf("round2(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

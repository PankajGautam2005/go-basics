package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/PankajGautam2005/go-basics/calc"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Println(`usage: go run ./cmd/calc <number> <+|-|*|/> <number>`)
		fmt.Println(`example: go run ./cmd/calc 10 / 2   (quote * as "*")`)
		os.Exit(1)
	}

	a, err := calc.Parse(os.Args[1])
	if err != nil {
		fail(err)
	}
	b, err := calc.Parse(os.Args[3])
	if err != nil {
		fail(err)
	}

	result, err := calc.Calculate(a, os.Args[2], b)
	if err != nil {
		fail(err)
	}
	fmt.Println(result)
}

func fail(err error) {
	var inputErr *calc.InputError

	switch {
	case errors.Is(err, calc.ErrDivideByZero):
		fmt.Println("cannot divide by zero:", err)
	case errors.As(err, &inputErr):
		fmt.Printf("bad input %q: %s\n", inputErr.Input, inputErr.Reason)
	default:
		fmt.Println("error:", err)
	}
	os.Exit(1)
}

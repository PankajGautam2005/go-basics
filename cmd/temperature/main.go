package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run ./cmd/temperature <celsius>")
		os.Exit(1)
	}

	c, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil {
		fmt.Printf("%q is not a valid number, please enter Celsius like 37 or -5.5\n", os.Args[1])
		os.Exit(1)
	}

	f := c*9/5 + 32
	fmt.Printf("%.2f\n", f)
}

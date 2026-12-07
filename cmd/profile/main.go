package main

import "fmt"

const city = "Pune"

func main() {
	var name string = "Aakash"
	age := 22
	height := 1.75

	fmt.Printf("%s is %d years old, %.2f m tall and lives in %s.\n", name, age, height, city)
	fmt.Printf("name: %T, age: %T, height: %T, city: %T\n", name, age, height, city)
}

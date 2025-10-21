package main

import (
	"fmt"
	// TestFunction is a simple function for testing
)

// AnotherFunction with multiple statements

func TestFunction(name string) string {

	result := fmt.Sprintf("Hello, %s!", name)
	return result
}

func AnotherFunction(x, y int) int {

	sum := x + y
	product := x * y
	return sum + product
}

func main() {

	fmt.Println(TestFunction("World"))
	fmt.Println(AnotherFunction(5, 3))
}

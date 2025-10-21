// Test input file for your mini-instrumenter
// This is what you'll parse and modify

package main

import "fmt"

func Add(x, y int) int {
	return x + y
}

func Multiply(a int, b int) int {
	return a * b
}

func Greet(name string) {
	fmt.Println("Hello,", name)
}

func main() {
	result := Add(5, 3)
	fmt.Println("Result:", result)
}

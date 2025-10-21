package main
// Test file with multiple return values
package main

import "fmt"

func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

func GetNameAndAge() (name string, age int) {
	return "Alice", 30
}

func NoParams() string {
	return "Hello"
}

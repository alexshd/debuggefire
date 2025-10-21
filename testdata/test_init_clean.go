package main

import (
	"fmt"
)

func Calculate(x, y int) int {

	return x + y
}

func main() {

	result := Calculate(10, 20)
	fmt.Println("Result:", result)
}

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func mainm() {
	src := `package main

func Add(x, y int) int {
	return x + y
}

func Multiply(a, b, c int) int {
	return a * b * c
}

func Greet(name string, age int) {
	fmt.Println(name, age)
}

func main() {
	result := Add(5, 3)
	fmt.Println(result)
}`

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		panic(err)
	}

	fmt.Println("=== Functions found ===\n")

	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if ok {
			// Count the total number of parameter names
			paramCount := 0
			for _, field := range fn.Type.Params.List {
				paramCount += len(field.Names)
			}

			fmt.Printf("Function: %s\n", fn.Name.Name)
			fmt.Printf("  Fields: %d\n", len(fn.Type.Params.List))
			fmt.Printf("  Parameters: %d\n", paramCount)

			// Show each parameter
			for _, field := range fn.Type.Params.List {
				for _, name := range field.Names {
					fmt.Printf("    - %s\n", name.Name)
				}
			}
			fmt.Println()
		}
		return true
	})
}

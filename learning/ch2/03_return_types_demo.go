package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func main() {
	src := `package main

func Add(x, y int) int {
	return x + y
}

func Swap(a, b string) (string, string) {
	return b, a
}

func GetNameAndAge() (name string, age int) {
	return "Alice", 30
}

func PrintHello() {
	fmt.Println("Hello")
}
`

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		panic(err)
	}

	fmt.Println("=== Exploring Return Types ===\n")

	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}

		fmt.Printf("Function: %s\n", fn.Name.Name)

		// Check if function has return values
		if fn.Type.Results == nil {
			fmt.Println("  Returns: void (nothing)")
		} else {
			fmt.Printf("  Return fields: %d\n", len(fn.Type.Results.List))

			// Count total return values (like we did with params)
			returnCount := 0
			for _, field := range fn.Type.Results.List {
				if len(field.Names) > 0 {
					// Named returns
					returnCount += len(field.Names)
				} else {
					// Unnamed returns
					returnCount += 1
				}
			}
			fmt.Printf("  Return values: %d\n", returnCount)

			// Show each return type
			for i, field := range fn.Type.Results.List {
				// Get the type name
				var typeName string
				if ident, ok := field.Type.(*ast.Ident); ok {
					typeName = ident.Name
				} else {
					typeName = "complex type"
				}

				if len(field.Names) > 0 {
					// Named returns
					for _, name := range field.Names {
						fmt.Printf("    %d: %s (%s)\n", i, name.Name, typeName)
					}
				} else {
					// Unnamed return
					fmt.Printf("    %d: %s\n", i, typeName)
				}
			}
		}
		fmt.Println()
		return true
	})
}

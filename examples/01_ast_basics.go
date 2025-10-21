package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func main() {
	// This is the Go code we want to parse
	src := `package main

func Add(x, y int) int {
	return x + y
}`

	// Step 1: Create a FileSet (tracks file positions)
	fset := token.NewFileSet()

	// Step 2: Parse the source code into an AST
	file, err := parser.ParseFile(fset, "demo.go", src, 0)
	if err != nil {
		panic(err)
	}

	// Step 3: Print the AST structure
	fmt.Println("=== AST Structure ===\n")
	ast.Print(fset, file)

	fmt.Println("\n\n=== Walking Through Functions ===\n")

	// Step 4: Walk through the AST and find functions
	ast.Inspect(file, func(n ast.Node) bool {
		// Check if this node is a function declaration
		if fn, ok := n.(*ast.FuncDecl); ok {
			fmt.Printf("Found function: %s\n", fn.Name.Name)
			fmt.Printf("  Number of statements in body: %d\n", len(fn.Body.List))

			// Look at the first statement
			if len(fn.Body.List) > 0 {
				if ret, ok := fn.Body.List[0].(*ast.ReturnStmt); ok {
					fmt.Printf("  First statement is a return\n")
					fmt.Printf("  Number of return values: %d\n", len(ret.Results))
				}
			}
		}
		return true // Continue walking
	})
}

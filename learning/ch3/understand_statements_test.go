// Quick demo: What are "statements" in AST?
// Run this to see what counts as a statement
// Run with: go test -v -run TestUnderstandStatements

package ch3

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestUnderstandStatements(t *testing.T) {
	code := `
package main

import "fmt"

func Add(x, y int) int {
	return x + y  // 1 statement (return statement)
}

func Multiply(a int, b int) int {
	return a * b  // 1 statement
}

func Greet(name string) {
	fmt.Println("Hello,", name)  // 1 statement (expression statement)
}

func main() {
	result := Add(5, 3)           // 1 statement (assignment)
	fmt.Println("Result:", result) // 2 statements (another expression)
}

func Complex() {
	x := 5        // statement 1
	y := 10       // statement 2
	if x > 0 {    // statement 3 (the whole if is 1 statement)
		fmt.Println("positive")
	}
	for i := 0; i < 5; i++ {  // statement 4 (the whole loop is 1 statement)
		fmt.Println(i)
	}
	// Total: 4 statements, not counting lines inside if/for bodies
}
`

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "demo.go", code, 0)
	if err != nil {
		panic(err)
	}

	ast.Inspect(file, func(n ast.Node) bool {
		if fn, ok := n.(*ast.FuncDecl); ok {
			if fn.Body == nil {
				return true
			}

			t.Logf("\nFunction: %s", fn.Name.Name)
			t.Logf("  Total statements: %d", len(fn.Body.List))
			t.Logf("  Statements are:")

			for i, stmt := range fn.Body.List {
				t.Logf("    %d. %T", i+1, stmt)

				// Show what each statement type looks like
				switch s := stmt.(type) {
				case *ast.ReturnStmt:
					t.Logf("       └─ return statement")
				case *ast.ExprStmt:
					t.Logf("       └─ expression statement (like function call)")
				case *ast.AssignStmt:
					t.Logf("       └─ assignment statement (x := value)")
				case *ast.IfStmt:
					t.Logf("       └─ if statement (counts as 1, even with multiple lines inside)")
				case *ast.ForStmt:
					t.Logf("       └─ for loop (counts as 1, even with multiple lines inside)")
				default:
					t.Logf("       └─ %T", s)
				}
			}
		}
		return true
	})

	t.Log("\n============================================================")
	t.Log("KEY POINT:")
	t.Log("  Statements != Lines of code")
	t.Log("  len(fn.Body.List) = number of top-level statements in function")
	t.Log("  An if/for block counts as 1 statement, regardless of what's inside")
	t.Log("============================================================")
}

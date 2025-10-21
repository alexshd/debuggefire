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

func Multyply(a, b int) int {
	return a * b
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

	fmt.Println("=== Function found ===")

	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if ok {
			params := 0
			for _, f := range fn.Type.Params.List {
				params += len(f.Names)
			}
			fmt.Printf("Function: %s (%d parameters)\n", fn.Name.Name, params)

			if fn.Type.Results == nil {
				fmt.Printf("  Returns: void\n")
			} else {
				returnCount := 0

				for _, field := range fn.Type.Results.List {
					if len(field.Names) > 0 {
						returnCount += len(field.Names)
					} else {
						returnCount += 1
					}
				}
				fmt.Printf("  Returns: %d value(s)\n", returnCount)
			}
		}
		return true
	})
}

// ast.Inspect wacks the tree
// to allow the recursion to continue or to give a condition to end
// will stop the walk

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
)

func main() {
	src := `package demo

func Greet(name string) {
	fmt.Println("Hello", name)
}`

	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		panic(err)
	}

	ast.Print(fset, file)
}

// Thinking about ...
//  1. token.NewFileSet() creates the set of tockens for new file
//  2. it means to parse the current file
//  3. pointer to a parsed file structure in the memory

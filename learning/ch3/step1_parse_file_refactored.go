// Package ch3
// Phase 1: Parse a Go file and analyze functions
// Goal: Learn to read a real file and find functions
// No modifications yet - just reading!
package ch3

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

// FunctionInfo holds analysis results for a single function
type FunctionInfo struct {
	Name       string
	Parameters int
	Statements int
}

// AnalyzeFile parses a Go file and returns info about all functions
// This is the core logic - testable without main()
func AnalyzeFile(filePath string) ([]FunctionInfo, error) {
	fileSet := token.NewFileSet()

	astFile, err := parser.ParseFile(fileSet, filePath, nil, 0)
	if err != nil {
		return nil, fmt.Errorf("file parsing: %w", err)
	}

	var functions []FunctionInfo

	ast.Inspect(astFile, func(n ast.Node) bool {
		if fn, ok := n.(*ast.FuncDecl); ok {
			info := FunctionInfo{
				Name:       fn.Name.Name,
				Parameters: countParams(fn.Type.Params),
				Statements: countStatements(fn.Body),
			}
			functions = append(functions, info)
		}
		return true
	})

	return functions, nil
}

// Helper: Count parameters
func countParams(params *ast.FieldList) int {
	if params != nil {
		return params.NumFields()
	}
	return 0
}

// Helper: Count statements (first-level actions in function body)
func countStatements(body *ast.BlockStmt) int {
	if body == nil {
		return 0
	}
	return len(body.List)
}

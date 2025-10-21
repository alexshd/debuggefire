// Package instrumenter provides functionality to inject and remove
// timing instrumentation and debug logging in Go source files.
package instrumenter

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"strings"
)

const start = "__debuggefire_t0__"

type Instrumenter struct {
	createBackup bool
}

func NewInstrumenter(backup bool) *Instrumenter {
	return &Instrumenter{createBackup: backup}
}

// InjectFile adds timing instrumentation to all functions in a Go file
func (inst *Instrumenter) InjectFile(filePath string) error {
	// Parse the file
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("failed to parse file: %w", err)
	}

	// Track if we made any changes
	modified := false

	// Ensure imports are present
	modified = inst.ensureImports(node) || modified

	// Ensure init function exists with tint configuration
	if inst.ensureInitFunction(node) {
		modified = true
	}

	// Instrument all functions
	ast.Inspect(node, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			return true
		}

		// Skip init function - don't instrument it
		if fn.Name.Name == "init" {
			return true
		}

		// Check if already instrumented
		if inst.isAlreadyInstrumented(fn) {
			return true
		}

		// Inject timing code
		inst.injectTiming(fn, fset)
		modified = true

		return true
	})

	if !modified {
		return fmt.Errorf("no changes needed - file may already be instrumented")
	}

	// Create backup if requested
	if inst.createBackup {
		if err := inst.backup(filePath); err != nil {
			return fmt.Errorf("failed to create backup: %w", err)
		}
	}

	// Write the modified AST back to file
	err = inst.writeFile(filePath, fset, node)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	return nil
}

// RemoveFile removes timing instrumentation from all functions in a Go file
func (inst *Instrumenter) RemoveFile(filePath string) error {
	// Parse the file
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("failed to parse file: %w", err)
	}

	modified := false

	// Remove init function if it exists and contains tint configuration
	inst.removeInitFunction(node, &modified)

	// Remove instrumentation from all functions
	ast.Inspect(node, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			return true
		}

		if inst.removeTiming(fn) {
			modified = true
		}

		return true
	})

	if !modified {
		return fmt.Errorf("no instrumentation found to remove")
	}

	// Create backup if requested
	if inst.createBackup {
		if err := inst.backup(filePath); err != nil {
			return fmt.Errorf("failed to create backup: %w", err)
		}
	}

	// Clean up unused imports
	inst.removeUnusedImports(node)

	// Write the modified AST back to file
	return inst.writeFile(filePath, fset, node)
}

// ensureImports adds necessary imports if not present
func (inst *Instrumenter) ensureImports(node *ast.File) bool {
	hasTime := false
	hasSlog := false
	hasOs := false
	hasTint := false

	// Check existing imports
	for _, imp := range node.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		if path == "time" {
			hasTime = true
		}
		if path == "log/slog" {
			hasSlog = true
		}
		if path == "os" {
			hasOs = true
		}
		if path == "github.com/lmittmann/tint" {
			hasTint = true
		}
	}

	modified := false

	// Add missing imports
	if !hasTime {
		inst.addImport(node, "time")
		modified = true
	}
	if !hasSlog {
		inst.addImport(node, "log/slog")
		modified = true
	}
	if !hasOs {
		inst.addImport(node, "os")
		modified = true
	}
	if !hasTint {
		inst.addImport(node, "github.com/lmittmann/tint")
		modified = true
	}

	return modified
}

// addImport adds an import to the file
func (inst *Instrumenter) addImport(node *ast.File, path string) {
	importSpec := &ast.ImportSpec{
		Path: &ast.BasicLit{
			Kind:  token.STRING,
			Value: fmt.Sprintf(`"%s"`, path),
		},
	}

	// Find or create import declaration
	var importDecl *ast.GenDecl
	for _, decl := range node.Decls {
		if genDecl, ok := decl.(*ast.GenDecl); ok && genDecl.Tok == token.IMPORT {
			importDecl = genDecl
			break
		}
	}

	if importDecl == nil {
		// Create new import declaration
		importDecl = &ast.GenDecl{
			Tok:   token.IMPORT,
			Specs: []ast.Spec{},
		}
		// Insert at the beginning
		node.Decls = append([]ast.Decl{importDecl}, node.Decls...)
	}

	importDecl.Specs = append(importDecl.Specs, importSpec)
}

// ensureInitFunction ensures an init() function exists with tint logger configuration
func (inst *Instrumenter) ensureInitFunction(node *ast.File) bool {
	// Check if init function already exists
	for _, decl := range node.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			if fn.Name.Name == "init" {
				// Init function already exists, don't modify
				return false
			}
		}
	}

	// Parse the init function code
	initCode := `package temp

import (
	"log/slog"
	"os"
	"github.com/lmittmann/tint"
)

func init() {
	// Initialize structured logging with colored output
	slog.SetDefault(slog.New(
		tint.NewHandler(os.Stderr, &tint.Options{
			Level:      slog.LevelDebug, // Change to LevelInfo to reduce verbosity
			TimeFormat: "15:04:05.0000",  // HH:MM:SS format
			NoColor:    false,           // Enable colored output
			AddSource:  true,
		}),
	))
}`

	// Parse the init function
	fset := token.NewFileSet()
	tempFile, err := parser.ParseFile(fset, "", initCode, 0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to parse init function template: %v\n", err)
		return false
	}

	// Extract the init function declaration
	var initFunc *ast.FuncDecl
	for _, decl := range tempFile.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "init" {
			initFunc = fn
			break
		}
	}

	if initFunc == nil {
		return false
	}

	// Insert the init function after imports, before other functions
	insertPos := 0
	for i, decl := range node.Decls {
		if _, ok := decl.(*ast.GenDecl); ok {
			insertPos = i + 1
		} else {
			break
		}
	}

	// Insert init function at the calculated position
	node.Decls = append(node.Decls[:insertPos], append([]ast.Decl{initFunc}, node.Decls[insertPos:]...)...)

	return true
}

// removeInitFunction removes the init function if it contains tint configuration
func (inst *Instrumenter) removeInitFunction(node *ast.File, modified *bool) {
	// Find and remove init function that contains tint.NewHandler
	for i, decl := range node.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			if fn.Name.Name == "init" && inst.isInitWithTint(fn) {
				// Remove the init function
				node.Decls = append(node.Decls[:i], node.Decls[i+1:]...)
				*modified = true
				return
			}
		}
	}
}

// isInitWithTint checks if init function contains tint.NewHandler configuration
func (inst *Instrumenter) isInitWithTint(fn *ast.FuncDecl) bool {
	if fn.Body == nil {
		return false
	}

	// Look for tint.NewHandler in the function body
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if x, ok := sel.X.(*ast.Ident); ok {
				if x.Name == "tint" && sel.Sel.Name == "NewHandler" {
					found = true
					return false
				}
			}
		}
		return true
	})

	return found
}

// isAlreadyInstrumented checks if function already has timing code
func (inst *Instrumenter) isAlreadyInstrumented(fn *ast.FuncDecl) bool {
	if len(fn.Body.List) == 0 {
		return false
	}

	// Check first statement for "start := time.Now()"
	if assign, ok := fn.Body.List[0].(*ast.AssignStmt); ok {
		if len(assign.Lhs) == 1 && len(assign.Rhs) == 1 {
			if ident, ok := assign.Lhs[0].(*ast.Ident); ok && ident.Name == start {
				if call, ok := assign.Rhs[0].(*ast.CallExpr); ok {
					if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
						if x, ok := sel.X.(*ast.Ident); ok {
							return x.Name == "time" && sel.Sel.Name == "Now"
						}
					}
				}
			}
		}
	}

	return false
}

// injectTiming adds timing instrumentation to a function
func (inst *Instrumenter) injectTiming(fn *ast.FuncDecl, fset *token.FileSet) {
	funcName := fn.Name.Name

	// Create: start := time.Now()
	startStmt := &ast.AssignStmt{
		Lhs: []ast.Expr{ast.NewIdent(start)},
		Tok: token.DEFINE,
		Rhs: []ast.Expr{
			&ast.CallExpr{
				Fun: &ast.SelectorExpr{
					X:   ast.NewIdent("time"),
					Sel: ast.NewIdent("Now"),
				},
			},
		},
	}

	// Create the defer function with slog.Debug call
	// We'll construct it as text and parse it
	deferCode := fmt.Sprintf(`defer func() {
		slog.Debug("%s completed",
			"duration", time.Since(%s))
	}()`, funcName, start)

	// Parse the defer statement
	deferExpr, err := parser.ParseExpr(deferCode)
	if err != nil {
		// Fallback: create manually (simplified version)
		deferStmt := &ast.DeferStmt{
			Call: &ast.CallExpr{
				Fun: &ast.FuncLit{
					Type: &ast.FuncType{Params: &ast.FieldList{}},
					Body: &ast.BlockStmt{
						List: []ast.Stmt{
							&ast.ExprStmt{
								X: &ast.CallExpr{
									Fun: &ast.SelectorExpr{
										X:   ast.NewIdent("slog"),
										Sel: ast.NewIdent("Debug"),
									},
									Args: []ast.Expr{
										&ast.BasicLit{
											Kind:  token.STRING,
											Value: fmt.Sprintf(`"%s completed"`, funcName),
										},
										&ast.BasicLit{
											Kind:  token.STRING,
											Value: `"duration"`,
										},
										&ast.CallExpr{
											Fun: &ast.SelectorExpr{
												X:   ast.NewIdent("time"),
												Sel: ast.NewIdent("Since"),
											},
											Args: []ast.Expr{ast.NewIdent(start)},
										},
									},
								},
							},
						},
					},
				},
			},
		}
		fn.Body.List = append([]ast.Stmt{startStmt, deferStmt}, fn.Body.List...)
		return
	}

	deferStmt := &ast.DeferStmt{
		Call: deferExpr.(*ast.CallExpr),
	}

	// Insert at the beginning of function body
	fn.Body.List = append([]ast.Stmt{startStmt, deferStmt}, fn.Body.List...)
}

// removeTiming removes timing instrumentation from a function
func (inst *Instrumenter) removeTiming(fn *ast.FuncDecl) bool {
	if len(fn.Body.List) < 2 {
		return false
	}

	modified := false

	// Remove "start := time.Now()" if it's the first statement
	if assign, ok := fn.Body.List[0].(*ast.AssignStmt); ok {
		if len(assign.Lhs) == 1 && len(assign.Rhs) == 1 {
			if ident, ok := assign.Lhs[0].(*ast.Ident); ok && ident.Name == start {
				fn.Body.List = fn.Body.List[1:]
				modified = true
			}
		}
	}

	// Remove defer statement if it's now the first statement
	if len(fn.Body.List) > 0 {
		if deferStmt, ok := fn.Body.List[0].(*ast.DeferStmt); ok {
			// Check if it's our defer statement (contains slog.Debug)
			if inst.isDeferTiming(deferStmt) {
				fn.Body.List = fn.Body.List[1:]
				modified = true
			}
		}
	}

	return modified
}

// isDeferTiming checks if a defer statement is our timing defer
func (inst *Instrumenter) isDeferTiming(deferStmt *ast.DeferStmt) bool {
	// Check if it's a function call
	funcLit, ok := deferStmt.Call.Fun.(*ast.FuncLit)
	if !ok {
		return false
	}

	// Check if the function body contains slog.Debug
	for _, stmt := range funcLit.Body.List {
		if exprStmt, ok := stmt.(*ast.ExprStmt); ok {
			if call, ok := exprStmt.X.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					if x, ok := sel.X.(*ast.Ident); ok {
						if x.Name == "slog" && sel.Sel.Name == "Debug" {
							return true
						}
					}
				}
			}
		}
	}

	return false
}

// removeUnusedImports removes imports that are no longer used
func (inst *Instrumenter) removeUnusedImports(node *ast.File) {
	// Simple heuristic: check if time, slog, os, or tint are used in the code
	usesTime := false
	usesSlog := false
	usesOs := false
	usesTint := false

	ast.Inspect(node, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok {
			if ident.Name == "time" {
				usesTime = true
			}
			if ident.Name == "slog" {
				usesSlog = true
			}
			if ident.Name == "os" {
				usesOs = true
			}
			if ident.Name == "tint" {
				usesTint = true
			}
		}
		return true
	})

	// Remove unused imports
	for i, decl := range node.Decls {
		if genDecl, ok := decl.(*ast.GenDecl); ok && genDecl.Tok == token.IMPORT {
			var newSpecs []ast.Spec
			for _, spec := range genDecl.Specs {
				if impSpec, ok := spec.(*ast.ImportSpec); ok {
					path := strings.Trim(impSpec.Path.Value, `"`)
					keep := true

					if path == "time" && !usesTime {
						keep = false
					}
					if path == "log/slog" && !usesSlog {
						keep = false
					}
					if path == "os" && !usesOs {
						keep = false
					}
					if path == "github.com/lmittmann/tint" && !usesTint {
						keep = false
					}

					if keep {
						newSpecs = append(newSpecs, spec)
					}
				}
			}
			genDecl.Specs = newSpecs

			// Remove empty import declaration
			if len(genDecl.Specs) == 0 {
				node.Decls = append(node.Decls[:i], node.Decls[i+1:]...)
			}
		}
	}
}

// backup creates a backup of the file
func (inst *Instrumenter) backup(filePath string) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	backupPath := filePath + ".bak"
	return os.WriteFile(backupPath, content, 0o644)
}

// writeFile writes the AST back to a file
func (inst *Instrumenter) writeFile(filePath string, fset *token.FileSet, node *ast.File) error {
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, node); err != nil {
		return fmt.Errorf("failed to format code: %w", err)
	}

	return os.WriteFile(filePath, buf.Bytes(), 0o644)
}

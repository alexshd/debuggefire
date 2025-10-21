# Lesson 3: Exploring Debuggefire Internals

## Learning Objectives

- Understand how debuggefire's instrumenter works
- See real-world AST manipulation in production code
- Learn import management techniques
- Understand code injection and removal
- Explore the init() function generation

## Overview: The Debuggefire Architecture

```
debuggefire/
├── cmd/debuggefire/main.go          # Entry point
├── internal/
│   ├── cmd/
│   │   ├── root.go                  # Cobra root command
│   │   ├── inject.go                # Inject command
│   │   └── remove.go                # Remove command
│   └── instrumenter/
│       └── instrumenter.go          # Core AST magic ⭐
```

The heart of debuggefire is `instrumenter.go` - where all the AST manipulation happens!

## Part 1: The Instrumenter Structure

### The Main Type

```go
type Instrumenter struct {
    createBackup bool
}

func NewInstrumenter(backup bool) *Instrumenter {
    return &Instrumenter{createBackup: backup}
}
```

**Simple design!** The instrumenter just needs to know whether to create backups.

## Part 2: The Injection Flow

### High-Level Flow:

```
InjectFile()
    ↓
1. Parse file into AST
    ↓
2. Ensure imports (time, slog, os, tint)
    ↓
3. Ensure init() function exists
    ↓
4. Walk tree and inject timing into functions
    ↓
5. Format and write back
```

### Let's Trace Through the Code:

#### Step 1: Parse the File

```go
func (inst *Instrumenter) InjectFile(filePath string) error {
    // Parse the file
    fset := token.NewFileSet()
    node, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
    if err != nil {
        return fmt.Errorf("failed to parse file: %w", err)
    }

    // ... more code
}
```

**Key Points:**

- `filePath` is a real file path (not a string)
- `nil` means read from the file (not a string buffer)
- `parser.ParseComments` preserves comments in the AST
- Returns `*ast.File` - the root of the tree

#### Step 2: Ensure Imports

```go
modified := inst.ensureImports(node) || modified
```

This checks if the file has the necessary imports and adds them if missing.

**The Implementation:**

```go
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
```

**What's happening:**

1. Loop through existing imports
2. Check which ones we need are already there
3. Add the missing ones
4. Return true if we modified anything

#### Step 3: Add an Import

```go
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
```

**Breaking it down:**

1. **Create an ImportSpec:**

   ```go
   &ast.ImportSpec{
       Path: &ast.BasicLit{
           Kind:  token.STRING,
           Value: `"time"`,  // With quotes!
       },
   }
   ```

2. **Find existing import block:**
   - Loop through declarations
   - Look for `GenDecl` with `Tok == token.IMPORT`
3. **Create new import block if needed:**
   - If no import block exists, create one
   - Prepend it to declarations
4. **Add our import to the block**

#### Step 4: Ensure init() Function

```go
if inst.ensureInitFunction(node) {
    modified = true
}
```

This is where the tint logger configuration gets added!

**The Implementation:**

```go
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
            Level:      slog.LevelDebug,
            TimeFormat: "15:04:05.000",
            NoColor:    false,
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
```

**Clever technique!** Instead of building the init function node by node, we:

1. Write the code as a string template
2. Parse it with `parser.ParseFile()`
3. Extract the function declaration
4. Insert it into our target file's AST

This is **much easier** than building it manually!

#### Step 5: Inject Timing into Functions

```go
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
```

**The Walking Pattern:**

1. Visit every node
2. Check if it's a function
3. Skip init functions
4. Skip already-instrumented functions
5. Inject timing code
6. Continue walking

#### Step 6: The Injection Magic

```go
func (inst *Instrumenter) injectTiming(fn *ast.FuncDecl, fset *token.FileSet) {
    funcName := fn.Name.Name

    // Create: start := time.Now()
    startStmt := &ast.AssignStmt{
        Lhs: []ast.Expr{ast.NewIdent("start")},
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

    // ... build defer statement ...

    // Insert at the beginning of function body
    fn.Body.List = append([]ast.Stmt{startStmt, deferStmt}, fn.Body.List...)
}
```

**Breaking down the construction:**

**Building `start := time.Now()`:**

```go
&ast.AssignStmt{                          // start := time.Now()
    Lhs: []ast.Expr{                       // Left side: start
        ast.NewIdent("start")
    },
    Tok: token.DEFINE,                     // :=
    Rhs: []ast.Expr{                       // Right side: time.Now()
        &ast.CallExpr{                     // time.Now()
            Fun: &ast.SelectorExpr{        // time.Now
                X:   ast.NewIdent("time"), // time
                Sel: ast.NewIdent("Now"),  // .Now
            },
        },
    },
}
```

**This creates:**

```go
start := time.Now()
```

**Then we prepend it to the function body:**

```go
fn.Body.List = append([]ast.Stmt{startStmt, deferStmt}, fn.Body.List...)
//             prepend these ↑                             to existing ↑
```

## Part 3: The Removal Flow

### High-Level Flow:

```
RemoveFile()
    ↓
1. Parse file into AST
    ↓
2. Remove init() function (if it has tint)
    ↓
3. Walk tree and remove timing from functions
    ↓
4. Remove unused imports
    ↓
5. Format and write back
```

### Key Functions:

#### Detecting Instrumented Functions

```go
func (inst *Instrumenter) isAlreadyInstrumented(fn *ast.FuncDecl) bool {
    if len(fn.Body.List) == 0 {
        return false
    }

    // Check first statement for "start := time.Now()"
    if assign, ok := fn.Body.List[0].(*ast.AssignStmt); ok {
        if len(assign.Lhs) == 1 && len(assign.Rhs) == 1 {
            if ident, ok := assign.Lhs[0].(*ast.Ident); ok && ident.Name == "start" {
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
```

**Pattern matching!** This checks if the first statement is exactly:

```go
start := time.Now()
```

#### Removing Timing Code

```go
func (inst *Instrumenter) removeTiming(fn *ast.FuncDecl) bool {
    if len(fn.Body.List) < 2 {
        return false
    }

    modified := false

    // Remove "start := time.Now()" if it's the first statement
    if assign, ok := fn.Body.List[0].(*ast.AssignStmt); ok {
        if len(assign.Lhs) == 1 && len(assign.Rhs) == 1 {
            if ident, ok := assign.Lhs[0].(*ast.Ident); ok && ident.Name == "start" {
                fn.Body.List = fn.Body.List[1:]  // Remove first statement
                modified = true
            }
        }
    }

    // Remove defer statement if it's now the first statement
    if len(fn.Body.List) > 0 {
        if deferStmt, ok := fn.Body.List[0].(*ast.DeferStmt); ok {
            if inst.isDeferTiming(deferStmt) {
                fn.Body.List = fn.Body.List[1:]  // Remove first statement
                modified = true
            }
        }
    }

    return modified
}
```

**Simple slicing!** Just remove the first two statements.

## Part 4: Import Cleanup

```go
func (inst *Instrumenter) removeUnusedImports(node *ast.File) {
    // Check if time, slog, os, or tint are used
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
```

**Two-phase approach:**

1. **Scan:** Walk the tree and see if identifiers are used
2. **Remove:** Delete imports that aren't used

## Part 5: Writing Back to File

```go
func (inst *Instrumenter) writeFile(filePath string, fset *token.FileSet, node *ast.File) error {
    var buf bytes.Buffer

    // Format the AST back to Go code
    if err := format.Node(&buf, fset, node); err != nil {
        return fmt.Errorf("failed to format code: %w", err)
    }

    // Write to file
    if err := os.WriteFile(filePath, buf.Bytes(), 0644); err != nil {
        return fmt.Errorf("failed to write file: %w", err)
    }

    return nil
}
```

**Key function:** `format.Node()` converts AST back to properly formatted Go code!

## Tomorrow's Exercise

When you wake up, we'll do a hands-on exercise:

**Exercise 3: Mini-Instrumenter**

You'll build a simplified version that:

1. Finds all functions
2. Adds `fmt.Println("Entering:", funcName)` to each
3. Writes the modified code back

This will solidify everything you've learned!

## Key Takeaways

✅ **Parse template → Extract → Insert** is easier than building manually  
✅ **Pattern matching** detects specific code structures  
✅ **Slicing** `fn.Body.List` modifies function bodies  
✅ **Two-phase** approach for import cleanup (scan then remove)  
✅ **format.Node()** converts AST back to readable code

## Questions to Think About Overnight

1. Why do we parse a string template for init() instead of building it node by node?
2. How does the tool ensure it doesn't double-inject code?
3. What would happen if we forgot to skip the init() function during injection?
4. Why do we need both `ensureImports()` and `removeUnusedImports()`?

---

**Tomorrow:** Hands-on Exercise - Build Your Own Mini-Instrumenter!

Sweet dreams! 🌙✨

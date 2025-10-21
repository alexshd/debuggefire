# Lesson 3: Build Your Own Mini-Instrumenter

## Overview

In this lesson, you'll build a simplified version of debuggefire step by step.
Each step builds on the previous one.

## The Steps

### Phase 1: Parse and Analyze (`step1_parse_file.go`)

**Goal:** Read a Go file and print information about its functions

**What you'll learn:**

- Parsing real files (not strings!)
- Walking the AST
- Extracting function information

**Run it:**

```bash
go run step1_parse_file.go testdata/simple.go
```

**Expected output:**

```
=== Functions Found ===
Function: Add (2 parameters, 1 statements)
Function: Multiply (2 parameters, 1 statements)
Function: main (0 parameters, 2 statements)
=== Analysis Complete ===
```

---

### Phase 2: Add Logging (`step2_add_logging.go`)

**Goal:** Inject `fmt.Println()` at the start of each function

**What you'll learn:**

- Building AST nodes programmatically
- Modifying function bodies
- Prepending statements

**Run it:**

```bash
go run step2_add_logging.go test_input.go
```

**Output:** Modified Go code to stdout

---

### Phase 3: Handle Imports (`step3_handle_imports.go`)

**Goal:** Ensure `fmt` import exists

**What you'll learn:**

- Checking existing imports
- Adding imports to AST
- Import management

---

### Phase 4: Write Back to File (`step4_write_back.go`)

**Goal:** Complete tool that modifies files

**What you'll learn:**

- Using `go/format`
- Writing modified AST back
- Creating backups

---

## Tips for Success

✅ **Complete each phase before moving to the next**  
✅ **Test with the provided `test_input.go`**  
✅ **Ask questions when stuck**  
⚠️ **Don't overthink error handling - keep it simple!**  
⚠️ **Don't worry about edge cases yet**

## Quick Reference

### Parsing a File

```go
fset := token.NewFileSet()
file, err := parser.ParseFile(fset, "myfile.go", nil, 0)
```

### Walking the Tree

```go
ast.Inspect(file, func(n ast.Node) bool {
    if fn, ok := n.(*ast.FuncDecl); ok {
        // Found a function!
    }
    return true
})
```

### Building a Statement

```go
// fmt.Println("Hello")
stmt := &ast.ExprStmt{
    X: &ast.CallExpr{
        Fun: &ast.SelectorExpr{
            X:   ast.NewIdent("fmt"),
            Sel: ast.NewIdent("Println"),
        },
        Args: []ast.Expr{
            &ast.BasicLit{
                Kind:  token.STRING,
                Value: `"Hello"`,
            },
        },
    },
}
```

### Prepending to Function Body

```go
fn.Body.List = append([]ast.Stmt{newStmt}, fn.Body.List...)
```

---

**Start with Phase 1!** Fill in the TODOs and get it working.

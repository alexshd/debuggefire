# ✅ Phase 1 Review & Feedback

## Your Solution Analysis

### What You Did Right ✅

1. **Created FileSet correctly**

```go
fileSet := token.NewFileSet()
```

✅ Perfect! This tracks positions.

2. **Parsed the file**

```go
astFile, err := parser.ParseFile(fileSet, filePath, nil, 0)
```

✅ Correct! Using `nil` reads from the file.

3. **Error handling with slog**

```go
if err != nil {
    slog.Error("file parsing", "error", err)
    os.Exit(1)
}
```

✅ Good use of slog! Clear error message.

4. **Type assertion pattern**

```go
astNode, ok := n.(*ast.FuncDecl)
if ok {
    // ...
}
```

✅ Perfect pattern from Lesson 2!

5. **Function name extraction**

```go
fmt.Printf("Name: %s\n", astNode.Name.Name)
```

✅ Correct!

---

## Issues to Fix 🔧

### Issue 1: Parameter Counting

**Your code:**

```go
func countParams(params *ast.FieldList) int {
    if params != nil {
        return params.NumFields()  // ← This counts FIELDS not PARAMETERS
    }
    return 0
}
```

**The Problem:**
Remember from Lesson 2:

- `func Add(x, y int)` → 1 field, 2 parameters
- `NumFields()` returns 1, but we want 2!

**Fix:**

```go
func countParams(params *ast.FieldList) int {
    if params == nil {
        return 0
    }
    count := 0
    for _, field := range params.List {
        count += len(field.Names)  // Count the names!
    }
    return count
}
```

### Issue 2: Statement Count Missing

**Your code doesn't show:**

- Number of statements in function body

**Add this:**

```go
if astNode.Body != nil {
    stmtCount := len(astNode.Body.List)
    fmt.Printf("Statements: %d\n", stmtCount)
} else {
    fmt.Printf("Statements: 0 (no body)\n")
}
```

### Issue 3: Passing Wrong Argument

**Your code:**

```go
countParams(astNode.Type.Params)
```

Should be:

```go
countParams(astNode)  // Pass the whole function
```

Then inside `countParams`:

```go
func countParams(fn *ast.FuncDecl) int {
    if fn.Type.Params == nil {
        return 0
    }
    count := 0
    for _, field := range fn.Type.Params.List {
        count += len(field.Names)
    }
    return count
}
```

---

## The Corrected Version

```go
// Phase 1: Parse a Go file and print all function names
// Goal: Learn to read a real file and find functions
// No modifications yet - just reading!

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log/slog"
	"os"
)

func main() {
	// Check command line arguments
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run step1_parse_file.go <file.go>")
		os.Exit(1)
	}

	filePath := os.Args[1]

	// Create a FileSet
	fileSet := token.NewFileSet()

	// Parse the file
	astFile, err := parser.ParseFile(fileSet, filePath, nil, 0)
	if err != nil {
		slog.Error("file parsing", "error", err)
		os.Exit(1)
	}

	fmt.Println("=== Functions Found ===")

	// Walk the tree and find all functions
	ast.Inspect(astFile, func(n ast.Node) bool {
		// Type assertion
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}

		// Print function details
		paramCount := countParams(fn)
		stmtCount := 0
		if fn.Body != nil {
			stmtCount = len(fn.Body.List)
		}

		fmt.Printf("Function: %s (%d parameters, %d statements)\n",
			fn.Name.Name, paramCount, stmtCount)

		return true
	})

	fmt.Println("=== Analysis Complete ===")
}

// Helper: Count parameters (from Lesson 2!)
func countParams(fn *ast.FuncDecl) int {
	if fn.Type.Params == nil {
		return 0
	}

	count := 0
	for _, field := range fn.Type.Params.List {
		count += len(field.Names)
	}
	return count
}
```

---

## Test It

```bash
cd ch3
go run step1_parse_file.go testdata/simple.go
```

**Expected Output:**

```
=== Functions Found ===
Function: Add (2 parameters, 1 statements)
Function: Multiply (2 parameters, 1 statements)
Function: Greet (1 parameters, 1 statements)
Function: main (0 parameters, 2 statements)
=== Analysis Complete ===
```

---

## What You Learned 🎓

1. ✅ **Parsing real files** (not strings)
2. ✅ **Walking the AST** with `ast.Inspect()`
3. ✅ **Type assertions** to find functions
4. ✅ **Extracting information** from nodes
5. ✅ **Error handling** with slog
6. ⚠️ **Fields vs Parameters** (still tricky!)

---

## Next Steps

### Fix Your Code:

1. Update `countParams()` to count names, not fields
2. Add statement counting
3. Test with both testdata files

### When Fixed, Say:

```
Fixed step1_parse_file.go!

My output: [paste output]

Questions:
1. Why does NumFields() not work?
2. When would a function have no body?
3. Ready for Phase 2?
```

---

## 🎯 Rabbit Hole Alert!

**If you're thinking:**

- "Should I add more error handling?" → Phase 4!
- "What about interface methods?" → Advanced topic!
- "Let me research all FuncDecl fields..." → Not needed yet!

**Stay focused on:**

- Fix the parameter counting
- Add statement counting
- Test it
- Move to Phase 2

---

Good work getting this far! Fix these issues and you're ready for Phase 2! 🚀

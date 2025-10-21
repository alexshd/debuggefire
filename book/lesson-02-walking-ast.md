# Lesson 2: Walking and Inspecting AST Trees

## Learning Objectives

- Use `ast.Inspect()` to walk through an AST
- Find specific node types using type assertions
- Count function parameters correctly
- Handle function return values
- Understand named vs unnamed returns

## Theory: Tree Walking

Once you have an AST, you need to **traverse** it to find what you're looking for. Think of it like exploring a file system:

```
Root
├── Package
├── Imports
├── Function 1
│   ├── Parameters
│   ├── Body
│   │   ├── Statement 1
│   │   └── Statement 2
│   └── Returns
└── Function 2
```

Go provides `ast.Inspect()` to walk this tree automatically.

## The `ast.Inspect()` Function

```go
ast.Inspect(node, func(n ast.Node) bool {
    // Called for EVERY node in the tree
    // n is the current node

    return true  // true = keep walking, false = stop here
})
```

### How it Works:

1. **Visits every node** in the tree (depth-first)
2. **Calls your function** with each node
3. **Returns true** → continues to children
4. **Returns false** → skips children

### Example:

```go
ast.Inspect(file, func(n ast.Node) bool {
    if fn, ok := n.(*ast.FuncDecl); ok {
        fmt.Println("Found function:", fn.Name.Name)
        return false  // Don't look inside this function
    }
    return true  // Keep looking
})
```

## Exercise 2: Finding Functions

### Goal:

Find all functions in a file and count their parameters and returns.

### Complete Solution:

```go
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

func Multiply(a, b int) int {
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
		// Type assertion: check if this node is a function
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true  // Not a function, keep looking
		}

		// Count parameters
		params := 0
		for _, field := range fn.Type.Params.List {
			params += len(field.Names)
		}

		fmt.Printf("Function: %s (%d parameters)\n", fn.Name.Name, params)

		// Check return values
		if fn.Type.Results == nil {
			fmt.Printf("  Returns: void\n")
		} else {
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
			fmt.Printf("  Returns: %d value(s)\n", returnCount)
		}

		return true  // Continue walking
	})
}
```

### Output:

```
=== Function found ===
Function: Add (2 parameters)
  Returns: 1 value(s)
Function: Multiply (2 parameters)
  Returns: 1 value(s)
Function: main (0 parameters)
  Returns: void
```

## Key Concepts

### 1. Type Assertion Pattern

```go
// Check if node is a specific type
fn, ok := n.(*ast.FuncDecl)
if ok {
    // Now we can use fn as a *ast.FuncDecl
}

// Or combined:
if fn, ok := n.(*ast.FuncDecl); ok {
    // Use fn here
}
```

### 2. Parameters: Fields vs Names

**Important distinction:**

```go
func Add(x, y int)              // 1 field, 2 names
func Greet(name string, age int) // 2 fields, 2 names
func Max(a, b, c int)           // 1 field, 3 names
```

**Why?** Go groups parameters of the same type into one field!

**Counting Parameters:**

```go
paramCount := 0
for _, field := range fn.Type.Params.List {
    paramCount += len(field.Names)  // Add ALL names in this field
}
```

**Common Bug:**

```go
// WRONG: Counts fields, not parameters
len(fn.Type.Params.List)  ❌

// RIGHT: Counts actual parameter names
paramCount := 0
for _, field := range fn.Type.Params.List {
    paramCount += len(field.Names)  ✅
}
```

### 3. Return Values

**Three cases to handle:**

```go
// Case 1: No returns (void)
func PrintHello()
// fn.Type.Results == nil

// Case 2: Unnamed returns
func Add() int
// field.Names is empty, count the field

// Case 3: Named returns
func GetInfo() (name string, age int)
// field.Names has values, count them
```

**Complete Return Counting:**

```go
if fn.Type.Results == nil {
    // Void function
} else {
    returnCount := 0
    for _, field := range fn.Type.Results.List {
        if len(field.Names) > 0 {
            returnCount += len(field.Names)  // Named
        } else {
            returnCount += 1  // Unnamed - count the field
        }
    }
}
```

### 4. Return Value - True or False?

```go
ast.Inspect(file, func(n ast.Node) bool {
    if fn, ok := n.(*ast.FuncDecl); ok {
        fmt.Println(fn.Name.Name)
        return false  // Don't visit children of this function
    }
    return true  // Keep walking
})
```

**When to return false:**

- When you want to skip the children of this node
- Example: Found a function, don't need to look inside it
- Example: Found what you're looking for, stop searching

**When to return true:**

- When you want to continue exploring
- Most common case!

## Practice Exercises

### Exercise 2.1: Count Statements

Modify the code to also count how many statements are in each function body.

**Hint:**

```go
if fn.Body != nil {
    statementCount := len(fn.Body.List)
}
```

### Exercise 2.2: Find Variables

Add code to find all variable declarations (`*ast.GenDecl` with `Tok == token.VAR`)

### Exercise 2.3: Function with Most Parameters

Find which function has the most parameters.

## Common Mistakes

❌ **Counting fields instead of parameters**

```go
len(fn.Type.Params.List)  // WRONG
```

✅ **Counting actual parameter names**

```go
paramCount := 0
for _, field := range fn.Type.Params.List {
    paramCount += len(field.Names)
}
```

❌ **Forgetting to check for nil**

```go
len(fn.Type.Results.List)  // PANIC if Results is nil!
```

✅ **Always check nil first**

```go
if fn.Type.Results != nil {
    // Now safe to use
}
```

## Summary

✅ `ast.Inspect()` walks the entire tree  
✅ Type assertions identify specific node types  
✅ Parameters can be grouped by type (fields vs names)  
✅ Return values can be named or unnamed  
✅ Always check for nil before accessing Results  
✅ Return true to continue, false to stop

---

**Next Lesson:** Building AST Nodes from Scratch (Lesson 3)

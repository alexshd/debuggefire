# Lesson 1: Understanding Abstract Syntax Trees (AST)

## 🤖 AI ASSISTANCE PROMPT

**Copy this to start the lesson with AI help:**

```
I'm starting Lesson 1: Understanding Abstract Syntax Trees.

My needs:
- Keep me focused on the exercise
- Stop me if I start researching tangents
- Ask me to think before giving solutions
- Give short, clear explanations

I'll type all code myself and think before asking questions.

Ready to guide me through Lesson 1?
```

---

## Learning Objectives

- Understand what an AST is and why it's powerful
- Parse Go code into an AST structure
- Read and interpret AST output
- Understand token positions and file tracking

## Theory: What is an AST?

An **Abstract Syntax Tree** is how programming languages represent code internally as a structured tree. Instead of treating code as text, the AST represents the _meaning_ and _structure_ of the code.

### Example:

**This Go code:**

```go
func Greet(name string) {
    fmt.Println("Hello", name)
}
```

**Becomes this tree:**

```
FuncDecl (Function Declaration)
├── Name: "Greet"
├── Type: FuncType
│   └── Params: FieldList
│       └── Field: name (type: string)
└── Body: BlockStmt
    └── List: []Stmt
        └── ExprStmt
            └── CallExpr (fmt.Println)
                ├── Fun: SelectorExpr (fmt.Println)
                └── Args: ["Hello", name]
```

### Why AST vs String Manipulation?

**Bad approach (strings):**

```go
// Fragile! Breaks with different formatting
code = strings.Replace(code, "func Greet", "func Greet\n    log()", 1)
```

**Good approach (AST):**

```go
// Precise! Works regardless of formatting
ast.Inspect(node, func(n ast.Node) bool {
    if fn, ok := n.(*ast.FuncDecl); ok {
        if fn.Name.Name == "Greet" {
            // Modify this specific function
        }
    }
    return true
})
```

## Exercise 1: Your First AST Parser

### Code to Type:

```go
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func main() {
	// The code we want to analyze
	src := `package demo

func Greet(name string) {
	fmt.Println("Hello", name)
}`

	// Step 1: Create a FileSet (tracks positions in files)
	fset := token.NewFileSet()

	// Step 2: Parse the source code
	file, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		panic(err)
	}

	// Step 3: Print the entire AST
	ast.Print(fset, file)
}
```

### Key Concepts:

#### 1. `token.NewFileSet()`

Creates a **position tracker** - like a GPS for your code. It tracks WHERE in the source everything is located.

Example from output:

```
NamePos: 3:6  ← "Greet" is at line 3, column 6
```

#### 2. `parser.ParseFile(fset, filename, src, mode)`

Parses Go source code into an AST.

Parameters:

- `fset`: The FileSet for position tracking
- `filename`: Name for error messages (can be empty "" for strings)
- `src`: The actual Go source code (can be string, []byte, or io.Reader)
- `mode`: Parsing options (0 = default, can include parser.ParseComments)

Returns:

- `*ast.File`: Pointer to the root of the AST tree
- `error`: Any parsing errors

#### 3. `ast.Print(fset, node)`

Prints the entire AST structure in a readable format.

### Understanding the Output

The output shows a hierarchical structure with dots indicating nesting level:

```
     0  *ast.File {              ← Root node (entire file)
     2  .  Name: "demo"          ← Package name
     6  .  Decls: []ast.Decl     ← Declarations (functions, types, vars)
     7  .  .  0: *ast.FuncDecl   ← Our function
     8  .  .  .  Name: "Greet"   ← Function name
    43  .  .  .  Body: *ast.BlockStmt ← Function body
    45  .  .  .  .  List: []ast.Stmt  ← Statements inside function
```

### Key AST Node Types

From this exercise, you encountered:

1. **`ast.File`** - Root node representing the entire file
2. **`ast.Ident`** - Identifier (variable names, function names)
3. **`ast.FuncDecl`** - Function declaration
4. **`ast.FuncType`** - Function signature (parameters, returns)
5. **`ast.FieldList`** - List of fields (parameters, struct fields)
6. **`ast.BlockStmt`** - Block of statements `{ }`
7. **`ast.ExprStmt`** - Expression used as a statement
8. **`ast.CallExpr`** - Function call
9. **`ast.SelectorExpr`** - Selection like `fmt.Println`
10. **`ast.BasicLit`** - Literal value ("Hello", 42, etc.)

### Common Student Questions

**Q: Why do positions show line 3, 4, 5 when our string starts at line 1?**  
A: Because inside the `src` string, the package line is line 1, empty line is 2, func is line 3, etc.

**Q: What are "Unresolved" identifiers?**  
A: Identifiers the parser couldn't resolve - like `fmt` and `string` in our example. They'd be resolved during type checking, which comes after parsing.

**Q: Can I parse a file instead of a string?**  
A: Yes! Instead of passing the string, pass `nil` as the third argument and provide the file path:

```go
file, err := parser.ParseFile(fset, "myfile.go", nil, 0)
```

## Practice Exercises

1. **Modify the code**: Change the function to have 2 parameters. See how the AST changes.

2. **Add a return**: Make the function return a string. Find the `Results` field in the AST.

3. **Multiple statements**: Add another line inside the function. See how the `List` grows.

## What's Next?

In Lesson 2, we'll learn how to:

- Walk through the AST using `ast.Inspect()`
- Find specific nodes (functions, variables, etc.)
- Extract information from the tree

## Summary

✅ ASTs represent code structure, not just text  
✅ `token.FileSet` tracks positions in source code  
✅ `parser.ParseFile()` converts Go code into an AST  
✅ AST nodes form a tree with specific types  
✅ `ast.Print()` shows the entire structure

---

**Next Lesson:** Walking and Inspecting AST Trees

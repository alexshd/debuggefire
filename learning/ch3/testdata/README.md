# Test Data Files

This directory contains Go files used as test input for the mini-instrumenter exercises.

## Why `testdata/`?

The `testdata/` directory is a **Go convention** for test files that should NOT be compiled:

✅ Go tools automatically skip `testdata/` during compilation  
✅ Can have multiple files with `package main` and `func main()`  
✅ No conflicts with your tool files  
✅ Clear separation between tool and test data

## Available Test Files

### `simple.go` - Basic Functions

- Simple functions with parameters
- Good for Phase 1 and 2
- Has: Add, Multiply, Greet, main

### `with_returns.go` - Return Values

- Functions with return values
- Named and unnamed returns
- Good for testing return type handling
- Has: Divide (multiple returns), GetNameAndAge (named), NoParams

## Usage

Run your tool on these files:

```bash
# Phase 1
go run step1_parse_file.go testdata/simple.go

# Try different files
go run step1_parse_file.go testdata/with_returns.go
```

## Adding More Test Files

Feel free to create additional test files here:

- `testdata/complex.go` - Complex nested functions
- `testdata/methods.go` - Methods on structs
- `testdata/generic.go` - Generic functions (Go 1.18+)

They won't interfere with your tool files!

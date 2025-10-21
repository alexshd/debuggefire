# 🎯 Lesson 3 Roadmap - Stay Focused!

## Your Mission Today

Build a mini-instrumenter that adds logging to Go functions.

---

## ✅ Phase 1: Parse & Print (START HERE!)

**File:** `step1_parse_file.go`

**Task:** Fill in the TODOs to:

1. Parse the file from command line argument
2. Find all functions
3. Print function name, param count, statement count

**Test:**

```bash
cd ch3
go run step1_parse_file.go testdata/simple.go
```

**Expected:**

```
=== Functions Found ===
Function: Add (2 parameters, 1 statements)
Function: Multiply (2 parameters, 1 statements)
Function: Greet (1 parameters, 1 statements)
Function: main (0 parameters, 2 statements)
=== Analysis Complete ===
```

**Validation Checklist:**

- [ ] Code compiles
- [ ] Prints 4 functions
- [ ] Param counts are correct
- [ ] Statement counts are correct

**When done:** Tell me "Phase 1 done" and I'll review!

---

## 🚫 RABBIT HOLE WARNINGS

### DON'T:

❌ Research "best error handling patterns" yet  
❌ Add fancy CLI flags  
❌ Worry about edge cases  
❌ Read about testing frameworks  
❌ Optimize anything

### DO:

✅ Fill in the TODOs  
✅ Make it work  
✅ Test with test_input.go  
✅ Move to next phase

---

## 💡 Quick Hints (if stuck)

**Hint 1 - FileSet:**

```go
fset := token.NewFileSet()
```

**Hint 2 - Parse file:**

```go
file, err := parser.ParseFile(fset, filePath, nil, 0)
if err != nil {
    panic(err)  // Simple is fine for learning!
}
```

**Hint 3 - Count params (from Lesson 2):**

```go
count := 0
for _, field := range fn.Type.Params.List {
    count += len(field.Names)
}
return count
```

**Hint 4 - Count statements:**

```go
if fn.Body != nil {
    return len(fn.Body.List)
}
return 0
```

---

## 🎓 What You're Learning

- [x] Lesson 1: AST basics
- [x] Lesson 2: Walking trees
- [ ] **Phase 1: Parse real files** ← YOU ARE HERE
- [ ] Phase 2: Modify AST
- [ ] Phase 3: Import management
- [ ] Phase 4: Write back

---

**Ready? Open `step1_parse_file.go` and start filling TODOs!** 🚀

Type and think. Ask when stuck. No rabbit holes! 😊

# AI Assistance Prompts for Each Lesson

This document contains ready-to-use prompts for getting AI help while learning.

---

## 📚 Lesson 1: AST Basics

### Starting Prompt:

```
I'm starting Lesson 1: Understanding Abstract Syntax Trees (AST).

Context:
- I learn by typing code, not copying
- I need help staying focused (ADHD tendencies)
- I want to understand WHY, not just HOW
- Ask me to think before giving solutions

Task: Parse Go code and understand the AST structure

Ready to guide me through Exercise 1?
```

### When Stuck on Parsing:

```
I'm trying to parse Go code in Exercise 1.

My understanding:
- token.NewFileSet() tracks file positions
- parser.ParseFile() converts code to AST
- ast.Print() shows the structure

I'm stuck on: [describe your issue]
What am I missing?
```

### Completed Exercise:

```
Completed Exercise 1!

My code: [paste]
Output: [paste]

Questions:
1. Why do we need FileSet?
2. What's the difference between ParseFile parameters?
3. Ready for Lesson 2?
```

---

## 📚 Lesson 2: Walking the AST

### Starting Prompt:

```
Starting Lesson 2: Walking and Inspecting AST Trees

I completed Lesson 1 (parsing basics).

Now learning:
- ast.Inspect() for tree walking
- Type assertions to find nodes
- Counting parameters vs fields

Keep me focused! Remind me if I start diving into advanced topics.

Ready for Exercise 2?
```

### When Confused About Fields vs Parameters:

```
I'm confused about parameters vs fields.

My understanding:
- func Add(x, y int) has 1 field but 2 parameters?
- Go groups same-type params into one field?

Am I getting this right? Why does Go do this?
```

### Debugging Return Values:

```
Working on counting return values in Exercise 2.

My code: [paste]
Issue: Getting wrong counts for [specific function]

I think the problem is: [your theory]

Am I on the right track?
```

---

## 📚 Lesson 3: Building Your Mini-Instrumenter

### Starting Prompt:

```
Starting Lesson 3: Build Mini-Instrumenter

Background:
- Completed Lessons 1 & 2
- Understand parsing and walking AST
- Ready to MODIFY code now

Learning goals:
- Parse real files
- Add logging to functions
- Handle imports
- Write modified code back

This is multi-phase. Keep me on current phase!

Starting Phase 1: Parse and Print
```

### Phase 1 - Parse File:

```
Phase 1: Parsing testdata/simple.go

Task: Read file and print function info

My code so far: [paste]
Error/Issue: [describe]

I think: [your understanding]

Check my approach?
```

### Phase 2 - Building Nodes:

```
Phase 2: Adding fmt.Println() to functions

I need to build: fmt.Println("Entering:", funcName)

My attempt: [paste AST node construction]

Questions:
- Is this the right structure?
- Am I missing something?
```

### Phase 3 - Import Management:

```
Phase 3: Ensuring fmt import exists

My approach:
1. Check existing imports
2. Add fmt if missing

Code: [paste]

Am I handling this correctly?
```

### Rabbit Hole Alert:

```
I'm tempted to:
- Research best import organization
- Add import aliasing support
- Handle all edge cases

Current phase: [phase number]

Should I continue or focus on the exercise?
```

---

## 📚 General Debugging Prompts

### Understanding Errors:

```
Got this error: [paste error]

My code: [paste relevant section]

My theory on what's wrong: [explain]

Am I understanding the error correctly?
```

### Code Review:

```
Completed [task/phase].

My solution: [paste]

It works: [yes/no]
Expected: [what should happen]
Actual: [what happens]

What should I improve or understand better?
```

### Concept Clarification:

```
I don't fully understand [concept].

What I think it means: [your understanding]
Where I'm confused: [specific question]

Can you clarify without giving me the answer?
```

---

## 🚫 Rabbit Hole Prevention Prompts

### Researching Too Deep:

```
I'm reading about [advanced topic].

Current exercise: [what you should be doing]
Current phase: [phase number]

Is this relevant now or should I bookmark for later?
```

### Tool/Library Tangent:

```
I found [tool/library] that might be better.

Current approach: [what lesson teaches]

Should I:
a) Continue with lesson approach
b) Learn this tool now
c) Note it for after completing lessons
```

### Perfectionism Check:

```
I'm trying to make my code perfect by:
- [list what you're doing]

Have I completed the exercise requirements?
Am I overthinking this?
```

---

## ✅ Progress Tracking Prompts

### Daily Start:

```
Resuming learning:

Last completed: [lesson/phase]
Today's goal: [what you want to achieve]
Time available: [X minutes]

What should I focus on in this session?
```

### Session End:

```
End of session report:

Completed: [what you finished]
Learned: [key takeaways]
Questions for next time: [any questions]
Next step: [what comes next]

Any advice for next session?
```

### Stuck Too Long:

```
I've been stuck on [problem] for [time].

What I've tried:
1. [attempt 1]
2. [attempt 2]
3. [attempt 3]

My current understanding: [explain]

Help me find what I'm missing without giving the answer?
```

---

## 🎯 Meta-Learning Prompts

### Learning Strategy Check:

```
I've completed [X lessons].

Reflection:
- What's working: [what helps you learn]
- What's hard: [what you struggle with]
- How I'm using AI: [describe]

Is my learning approach effective?
Any adjustments recommended?
```

### Focus Assessment:

```
Today I got distracted by:
- [distraction 1]
- [distraction 2]

Time spent on actual exercise: [X minutes]
Time spent on tangents: [Y minutes]

How can I improve focus tomorrow?
```

---

## 📝 Quick Reference Templates

### Quick Question:

```
Quick: [one-line question about syntax/concept]
Context: [minimal context]
Don't solve it for me, just confirm if I'm thinking right.
```

### Syntax Lookup:

```
Forgot syntax: How do I [specific Go syntax]?
Just need the syntax, not explanation.
```

### "Am I Done?" Check:

```
Exercise requirements: [list from lesson]
What I implemented: [list what you did]
Am I done with this phase?
```

---

## 💡 Tips for Effective AI Prompts

### DO:

✅ Explain your current understanding  
✅ Show what you've tried  
✅ Ask specific questions  
✅ Request explanations, not solutions  
✅ Ask AI to keep you focused

### DON'T:

❌ Ask "how do I do this" without trying first  
❌ Request complete solutions  
❌ Skip error messages  
❌ Paste code without context  
❌ Let AI write your code

---

## 🎓 Remember:

**The goal is learning, not completing.**

- Struggle is part of learning
- Errors teach you
- Typing builds muscle memory
- Understanding > Working code
- AI guides, you think

**Use these prompts to:**

- Stay on track
- Get unstuck quickly
- Validate your thinking
- Learn efficiently

**NOT to:**

- Skip the thinking
- Avoid the struggle
- Get answers without understanding
- Complete without learning

---

## Examples of Good vs Bad Prompts

### ❌ Bad Prompt:

```
Write code to parse a Go file and find all functions
```

**Why:** Delegates all thinking to AI

### ✅ Good Prompt:

```
I wrote code to find functions (attached).
It finds Add and Multiply but not main.
I think it's because: [theory]
Am I right?
```

**Why:** Shows thinking, asks for validation

---

### ❌ Bad Prompt:

```
My code doesn't work, fix it: [paste]
```

**Why:** No attempt to understand the error

### ✅ Good Prompt:

```
Error: "cannot use X as Y"
I think this means: [understanding]
I tried: [what you attempted]
Still stuck on: [specific issue]
Help me understand what's wrong?
```

**Why:** Shows debugging effort and thinking

---

Use these prompts throughout your learning journey! 🚀

Copy, modify, and make them your own!

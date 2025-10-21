// Test: All parameter declaration styles
package test

// Case 1: Grouped same-type parameters
// NumFields() = 1, Actual params = 2
func GroupedParams(x, y int) {}

// Case 2: Separate parameter declarations
// NumFields() = 2, Actual params = 2
func SeparateParams(a int, b int) {}

// Case 3: Mixed types
// NumFields() = 2, Actual params = 2
func MixedTypes(name string, age int) {}

// Case 4: Multiple grouped
// NumFields() = 1, Actual params = 3
func MultipleGrouped(a, b, c float64) {}

// Case 5: Mix of grouped and separate
// NumFields() = 2, Actual params = 3
func MixedGrouping(x, y int, z string) {}

// Case 6: No parameters
// NumFields() = 0, Actual params = 0
func NoParams() {}

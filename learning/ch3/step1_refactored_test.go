package ch3

import (
	"testing"
)

func TestAnalyzeFile(t *testing.T) {
	// Test with simple.go
	functions, err := AnalyzeFile("testdata/simple.go")
	if err != nil {
		t.Fatalf("AnalyzeFile failed: %v", err)
	}

	// Expected results - testing LOGIC, not formatting
	expected := map[string]FunctionInfo{
		"Add":      {Name: "Add", Parameters: 2, Statements: 1},
		"Multiply": {Name: "Multiply", Parameters: 2, Statements: 1},
		"Greet":    {Name: "Greet", Parameters: 1, Statements: 1},
		"main":     {Name: "main", Parameters: 0, Statements: 2},
	}

	// Convert slice to map for easier testing
	actual := make(map[string]FunctionInfo)
	for _, fn := range functions {
		actual[fn.Name] = fn
	}

	// Validate each expected function
	for name, exp := range expected {
		act, found := actual[name]
		if !found {
			t.Errorf("❌ Function '%s' not found in analysis", name)
			continue
		}

		if act.Parameters != exp.Parameters {
			t.Errorf("❌ Function '%s': expected %d parameters, got %d",
				name, exp.Parameters, act.Parameters)
		} else {
			t.Logf("✅ Function '%s': correct parameter count (%d)",
				name, exp.Parameters)
		}

		if act.Statements != exp.Statements {
			t.Errorf("❌ Function '%s': expected %d statements, got %d",
				name, exp.Statements, act.Statements)
		} else {
			t.Logf("✅ Function '%s': correct statement count (%d)",
				name, exp.Statements)
		}
	}
}

// Test edge cases
func TestAnalyzeFileEdgeCases(t *testing.T) {
	testCases := []struct {
		file     string
		expected map[string]FunctionInfo
	}{
		{
			file: "testdata/param_test_cases.go",
			expected: map[string]FunctionInfo{
				"GroupedParams":   {Name: "GroupedParams", Parameters: 2, Statements: 1},
				"SeparateParams":  {Name: "SeparateParams", Parameters: 2, Statements: 1},
				"MixedTypes":      {Name: "MixedTypes", Parameters: 2, Statements: 1},
				"MultipleGrouped": {Name: "MultipleGrouped", Parameters: 3, Statements: 1},
				"MixedGrouping":   {Name: "MixedGrouping", Parameters: 3, Statements: 1},
				"NoParams":        {Name: "NoParams", Parameters: 0, Statements: 0},
			},
		},
		{
			file: "testdata/with_returns.go",
			expected: map[string]FunctionInfo{
				"GetValue":     {Name: "GetValue", Parameters: 0, Statements: 1},
				"MultiReturn":  {Name: "MultiReturn", Parameters: 1, Statements: 1},
				"NamedReturns": {Name: "NamedReturns", Parameters: 2, Statements: 2},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.file, func(t *testing.T) {
			functions, err := AnalyzeFile(tc.file)
			if err != nil {
				t.Fatalf("AnalyzeFile failed for %s: %v", tc.file, err)
			}

			actual := make(map[string]FunctionInfo)
			for _, fn := range functions {
				actual[fn.Name] = fn
			}

			for name, exp := range tc.expected {
				act, found := actual[name]
				if !found {
					t.Errorf("❌ Function '%s' not found", name)
					continue
				}

				if act.Parameters != exp.Parameters || act.Statements != exp.Statements {
					t.Errorf("❌ Function '%s': expected (%d params, %d stmts), got (%d params, %d stmts)",
						name, exp.Parameters, exp.Statements, act.Parameters, act.Statements)
				} else {
					t.Logf("✅ Function '%s': (%d params, %d stmts)",
						name, act.Parameters, act.Statements)
				}
			}
		})
	}
}

// Test helper functions directly
func TestCountStatements(t *testing.T) {
	t.Run("nil body", func(t *testing.T) {
		count := countStatements(nil)
		if count != 0 {
			t.Errorf("Expected 0 statements for nil body, got %d", count)
		}
	})
}

func TestCountParams(t *testing.T) {
	t.Run("nil params", func(t *testing.T) {
		count := countParams(nil)
		if count != 0 {
			t.Errorf("Expected 0 parameters for nil params, got %d", count)
		}
	})
}

// Phase 1 completion test - validates all requirements
func TestPhase1Complete(t *testing.T) {
	functions, err := AnalyzeFile("testdata/simple.go")
	if err != nil {
		t.Fatalf("AnalyzeFile failed: %v", err)
	}

	if len(functions) != 4 {
		t.Errorf("Expected 4 functions, found %d", len(functions))
	}

	// Check that all expected functions are present with correct values
	expected := []FunctionInfo{
		{Name: "Add", Parameters: 2, Statements: 1},
		{Name: "Multiply", Parameters: 2, Statements: 1},
		{Name: "Greet", Parameters: 1, Statements: 1},
		{Name: "main", Parameters: 0, Statements: 2},
	}

	allCorrect := true
	for _, exp := range expected {
		found := false
		for _, act := range functions {
			if act.Name == exp.Name {
				found = true
				if act.Parameters != exp.Parameters || act.Statements != exp.Statements {
					t.Errorf("❌ %s: expected (%dp,%ds), got (%dp,%ds)",
						exp.Name, exp.Parameters, exp.Statements,
						act.Parameters, act.Statements)
					allCorrect = false
				}
				break
			}
		}
		if !found {
			t.Errorf("❌ Function %s not found", exp.Name)
			allCorrect = false
		}
	}

	if allCorrect {
		t.Log("🎉 Phase 1 COMPLETE! All functions analyzed correctly!")
	}
}

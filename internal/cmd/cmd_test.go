package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAddSingleFile tests adding instrumentation to a single file
func TestAddSingleFile(t *testing.T) {
	testCode := `package main

func hello() string {
	return "world"
}
`

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")

	if err := os.WriteFile(testFile, []byte(testCode), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Run add command
	rootCmd.SetArgs([]string{"add", testFile, "--backup=false"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("add command failed: %v", err)
	}

	// Read result
	result, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read result: %v", err)
	}

	resultStr := string(result)

	// Verify instrumentation was added
	if !strings.Contains(resultStr, "__debuggefire_t0__") {
		t.Error("Timing variable not added")
	}
	if !strings.Contains(resultStr, "slog.Debug") {
		t.Error("Debug logging not added")
	}
}

// TestAddDirectory tests adding instrumentation to all files in a directory
func TestAddDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	// Create multiple test files
	files := map[string]string{
		"file1.go": `package main

func one() int {
	return 1
}
`,
		"file2.go": `package main

func two() int {
	return 2
}
`,
	}

	for name, content := range files {
		path := filepath.Join(tmpDir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("Failed to create %s: %v", name, err)
		}
	}

	// Run add command on directory
	rootCmd.SetArgs([]string{"add", tmpDir, "--backup=false"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("add command failed: %v", err)
	}

	// Verify both files were instrumented
	for name := range files {
		path := filepath.Join(tmpDir, name)
		result, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("Failed to read %s: %v", name, err)
		}

		resultStr := string(result)
		if !strings.Contains(resultStr, "__debuggefire_t0__") {
			t.Errorf("File %s was not instrumented", name)
		}
	}
}

// TestAddRecursive tests recursive directory processing
func TestAddRecursive(t *testing.T) {
	tmpDir := t.TempDir()

	// Create nested directory structure
	subDir := filepath.Join(tmpDir, "sub")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatalf("Failed to create subdirectory: %v", err)
	}

	testCode := `package main

func test() {}
`

	// Create files in both directories
	mainFile := filepath.Join(tmpDir, "main.go")
	subFile := filepath.Join(subDir, "sub.go")

	if err := os.WriteFile(mainFile, []byte(testCode), 0o644); err != nil {
		t.Fatalf("Failed to create main file: %v", err)
	}
	if err := os.WriteFile(subFile, []byte(testCode), 0o644); err != nil {
		t.Fatalf("Failed to create sub file: %v", err)
	}

	// Run add command recursively
	rootCmd.SetArgs([]string{"add", tmpDir, "--recursive", "--backup=false"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("add command failed: %v", err)
	}

	// Verify both files were instrumented
	for _, file := range []string{mainFile, subFile} {
		result, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("Failed to read %s: %v", file, err)
		}

		if !strings.Contains(string(result), "__debuggefire_t0__") {
			t.Errorf("File %s was not instrumented", file)
		}
	}
}

// TestAddNonRecursive tests that non-recursive doesn't process subdirectories
func TestAddNonRecursive(t *testing.T) {
	tmpDir := t.TempDir()

	// Create nested directory structure
	subDir := filepath.Join(tmpDir, "sub")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatalf("Failed to create subdirectory: %v", err)
	}

	testCode := `package main

func test() {}
`

	mainFile := filepath.Join(tmpDir, "main.go")
	subFile := filepath.Join(subDir, "sub.go")

	if err := os.WriteFile(mainFile, []byte(testCode), 0o644); err != nil {
		t.Fatalf("Failed to create main file: %v", err)
	}
	if err := os.WriteFile(subFile, []byte(testCode), 0o644); err != nil {
		t.Fatalf("Failed to create sub file: %v", err)
	}

	// Reset flag state before running (in case previous test set it)
	addRecursive = false

	// Run add command WITHOUT recursive flag
	rootCmd.SetArgs([]string{"add", tmpDir, "--backup=false"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("add command failed: %v", err)
	}

	// Main file should be instrumented
	mainResult, err := os.ReadFile(mainFile)
	if err != nil {
		t.Fatalf("Failed to read main file: %v", err)
	}
	if !strings.Contains(string(mainResult), "__debuggefire_t0__") {
		t.Error("Main file was not instrumented")
	}

	// Sub file should NOT be instrumented
	subResult, err := os.ReadFile(subFile)
	if err != nil {
		t.Fatalf("Failed to read sub file: %v", err)
	}
	if strings.Contains(string(subResult), "__debuggefire_t0__") {
		t.Error("Sub file should not be instrumented (non-recursive)")
	}
}

// TestRemoveSingleFile tests removing instrumentation from a single file
func TestRemoveSingleFile(t *testing.T) {
	instrumentedCode := `package main

import (
	"log/slog"
	"time"
)

func hello() string {
	__debuggefire_t0__ := time.Now()
	defer func() {
		slog.Debug("hello completed",
			"duration", time.Since(__debuggefire_t0__))
	}()
	return "world"
}
`

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")

	if err := os.WriteFile(testFile, []byte(instrumentedCode), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Run remove command
	rootCmd.SetArgs([]string{"remove", testFile, "--backup=false"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("remove command failed: %v", err)
	}

	// Read result
	result, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read result: %v", err)
	}

	resultStr := string(result)

	// Verify instrumentation was removed
	if strings.Contains(resultStr, "__debuggefire_t0__") {
		t.Error("Timing variable not removed")
	}
	if strings.Contains(resultStr, "defer func()") {
		t.Error("Defer statement not removed")
	}
}

// TestRemoveDirectory tests removing instrumentation from all files in a directory
func TestRemoveDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	instrumentedCode := `package main

import (
	"log/slog"
	"time"
)

func test() {
	__debuggefire_t0__ := time.Now()
	defer func() {
		slog.Debug("test completed",
			"duration", time.Since(__debuggefire_t0__))
	}()
}
`

	// Create multiple instrumented files
	files := []string{"file1.go", "file2.go"}
	for _, name := range files {
		path := filepath.Join(tmpDir, name)
		if err := os.WriteFile(path, []byte(instrumentedCode), 0o644); err != nil {
			t.Fatalf("Failed to create %s: %v", name, err)
		}
	}

	// Run remove command on directory
	rootCmd.SetArgs([]string{"remove", tmpDir, "--backup=false"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("remove command failed: %v", err)
	}

	// Verify both files had instrumentation removed
	for _, name := range files {
		path := filepath.Join(tmpDir, name)
		result, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("Failed to read %s: %v", name, err)
		}

		resultStr := string(result)
		if strings.Contains(resultStr, "__debuggefire_t0__") {
			t.Errorf("File %s still has instrumentation", name)
		}
	}
}

// TestBackupFlag tests that backup files are created when flag is set
func TestBackupFlag(t *testing.T) {
	testCode := `package main

func test() {}
`

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	backupFile := testFile + ".bak"

	if err := os.WriteFile(testFile, []byte(testCode), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Run add command WITH backup
	rootCmd.SetArgs([]string{"add", testFile, "--backup=true"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("add command failed: %v", err)
	}

	// Verify backup was created
	if _, err := os.Stat(backupFile); os.IsNotExist(err) {
		t.Error("Backup file was not created")
	}

	// Verify backup contains original code
	backup, err := os.ReadFile(backupFile)
	if err != nil {
		t.Fatalf("Failed to read backup: %v", err)
	}

	if string(backup) != testCode {
		t.Error("Backup content doesn't match original")
	}
}

// TestNonGoFile tests that non-.go files are rejected
func TestNonGoFile(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	if err := os.WriteFile(testFile, []byte("not go code"), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Run add command on non-.go file
	rootCmd.SetArgs([]string{"add", testFile})
	err := rootCmd.Execute()

	if err == nil {
		t.Error("Expected error for non-.go file, got nil")
	}

	if !strings.Contains(err.Error(), ".go extension") {
		t.Errorf("Expected '.go extension' error, got: %v", err)
	}
}

// TestNonExistentPath tests error handling for non-existent paths
func TestNonExistentPath(t *testing.T) {
	rootCmd.SetArgs([]string{"add", "/nonexistent/path/file.go"})
	err := rootCmd.Execute()

	if err == nil {
		t.Error("Expected error for non-existent path, got nil")
	}

	if !strings.Contains(err.Error(), "cannot access") {
		t.Errorf("Expected 'cannot access' error, got: %v", err)
	}
}

// TestEmptyDirectory tests handling of directories with no .go files
func TestEmptyDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	// Create directory with no .go files
	if err := os.WriteFile(filepath.Join(tmpDir, "readme.txt"), []byte("test"), 0o644); err != nil {
		t.Fatalf("Failed to create file: %v", err)
	}

	// Run add command on empty directory (should not error, just log no files)
	rootCmd.SetArgs([]string{"add", tmpDir, "--backup=false"})
	err := rootCmd.Execute()
	// Should complete successfully (just logs "no files")
	if err != nil {
		t.Errorf("Should handle empty directory gracefully, got error: %v", err)
	}
}

// TestAddRemoveRoundtrip tests that add followed by remove restores original
func TestAddRemoveRoundtrip(t *testing.T) {
	originalCode := `package main

func compute(x int) int {
	result := x * 2
	return result
}
`

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")

	if err := os.WriteFile(testFile, []byte(originalCode), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Add instrumentation
	rootCmd.SetArgs([]string{"add", testFile, "--backup=false"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("add command failed: %v", err)
	}

	// Remove instrumentation
	rootCmd.SetArgs([]string{"remove", testFile, "--backup=false"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("remove command failed: %v", err)
	}

	// Read result
	result, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read result: %v", err)
	}

	resultStr := string(result)

	// Verify clean code
	if strings.Contains(resultStr, "__debuggefire_t0__") {
		t.Error("Still contains timing variable after roundtrip")
	}
	if strings.Contains(resultStr, "defer func()") {
		t.Error("Still contains defer after roundtrip")
	}

	// Verify function structure intact
	if !strings.Contains(resultStr, "func compute(x int) int") {
		t.Error("Function signature changed")
	}
	if !strings.Contains(resultStr, "result := x * 2") {
		t.Error("Function body changed")
	}
}

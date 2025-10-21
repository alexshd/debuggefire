package instrumenter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInjectFile tests that injection adds timing instrumentation
func TestInjectFile(t *testing.T) {
	// Create a temporary test file
	testCode := `package main

func add(a, b int) int {
	return a + b
}

func multiply(x, y int) int {
	return x * y
}
`

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")

	if err := os.WriteFile(testFile, []byte(testCode), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Inject timing
	inst := NewInstrumenter(false)
	err := inst.InjectFile(testFile)
	if err != nil {
		t.Fatalf("InjectFile failed: %v", err)
	}

	// Read the result
	result, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read result: %v", err)
	}

	resultStr := string(result)

	// Verify imports were added
	if !strings.Contains(resultStr, `"time"`) {
		t.Error("Missing time import")
	}
	if !strings.Contains(resultStr, `"log/slog"`) {
		t.Error("Missing log/slog import")
	}
	if !strings.Contains(resultStr, `"github.com/lmittmann/tint"`) {
		t.Error("Missing tint import")
	}

	// Verify init function was added
	if !strings.Contains(resultStr, "func init()") {
		t.Error("Missing init function")
	}
	if !strings.Contains(resultStr, "tint.NewHandler") {
		t.Error("Missing tint.NewHandler in init")
	}

	// Verify timing code was added
	if !strings.Contains(resultStr, start) {
		t.Errorf("Missing start variable: %s", start)
	}
	if !strings.Contains(resultStr, "time.Now()") {
		t.Error("Missing time.Now() call")
	}
	if !strings.Contains(resultStr, "defer func()") {
		t.Error("Missing defer statement")
	}
	if !strings.Contains(resultStr, "slog.Debug") {
		t.Error("Missing slog.Debug call")
	}
	if !strings.Contains(resultStr, "time.Since") {
		t.Error("Missing time.Since call")
	}

	// Verify function names appear in logging
	if !strings.Contains(resultStr, "add completed") {
		t.Error("Missing 'add completed' log message")
	}
	if !strings.Contains(resultStr, "multiply completed") {
		t.Error("Missing 'multiply completed' log message")
	}
}

// TestRemoveFile tests that removal cleans up instrumentation
func TestRemoveFile(t *testing.T) {
	// Start with already instrumented code
	instrumentedCode := `package main

import (
	"log/slog"
	"os"
	"time"

	"github.com/lmittmann/tint"
)

func init() {
	// Initialize structured logging with colored output
	slog.SetDefault(slog.New(
		tint.NewHandler(os.Stderr, &tint.Options{
			Level:      slog.LevelDebug,
			TimeFormat: "15:04:05.0000",
			NoColor:    false,
			AddSource:  true,
		}),
	))
}

func add(a, b int) int {
	__debuggefire_t0__ := time.Now()
	defer func() {
		slog.Debug("add completed",
			"duration", time.Since(__debuggefire_t0__))
	}()
	return a + b
}
`

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")

	if err := os.WriteFile(testFile, []byte(instrumentedCode), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Remove timing
	inst := NewInstrumenter(false)
	err := inst.RemoveFile(testFile)
	if err != nil {
		t.Fatalf("RemoveFile failed: %v", err)
	}

	// Read the result
	result, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read result: %v", err)
	}

	resultStr := string(result)

	// Verify timing code was removed
	if strings.Contains(resultStr, start) {
		t.Error("Start variable not removed")
	}
	if strings.Contains(resultStr, "defer func()") {
		t.Error("Defer statement not removed")
	}
	if strings.Contains(resultStr, "slog.Debug") {
		t.Error("slog.Debug call not removed")
	}

	// Verify init function was removed
	if strings.Contains(resultStr, "func init()") {
		t.Error("Init function not removed")
	}

	// Verify unused imports were removed
	if strings.Contains(resultStr, `"log/slog"`) {
		t.Error("log/slog import not removed")
	}
	if strings.Contains(resultStr, `"github.com/lmittmann/tint"`) {
		t.Error("tint import not removed")
	}
}

// TestInjectRemoveRoundtrip tests that inject followed by remove restores original
func TestInjectRemoveRoundtrip(t *testing.T) {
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

	inst := NewInstrumenter(false)

	// Inject
	if err := inst.InjectFile(testFile); err != nil {
		t.Fatalf("InjectFile failed: %v", err)
	}

	// Remove
	if err := inst.RemoveFile(testFile); err != nil {
		t.Fatalf("RemoveFile failed: %v", err)
	}

	// Read result
	result, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read result: %v", err)
	}

	resultStr := string(result)

	// Verify clean code (no instrumentation)
	if strings.Contains(resultStr, start) {
		t.Error("Start variable still present after roundtrip")
	}
	if strings.Contains(resultStr, "defer func()") {
		t.Error("Defer still present after roundtrip")
	}
	if strings.Contains(resultStr, "func init()") {
		t.Error("Init function still present after roundtrip")
	}

	// Verify original function structure is intact
	if !strings.Contains(resultStr, "func compute(x int) int") {
		t.Error("Original function signature changed")
	}
	if !strings.Contains(resultStr, "result := x * 2") {
		t.Error("Original function body changed")
	}
}

// TestSkipInitFunction verifies that init() is not instrumented
func TestSkipInitFunction(t *testing.T) {
	testCode := `package main

func init() {
	// Setup code
}

func main() {
	println("hello")
}
`

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")

	if err := os.WriteFile(testFile, []byte(testCode), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	inst := NewInstrumenter(false)
	if err := inst.InjectFile(testFile); err != nil {
		t.Fatalf("InjectFile failed: %v", err)
	}

	result, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read result: %v", err)
	}

	resultStr := string(result)

	// Count how many times start variable appears (should be 1, only in main)
	count := strings.Count(resultStr, start+" :=")
	if count != 1 {
		t.Errorf("Expected 1 instrumentation (main only), got %d", count)
	}

	// Verify init doesn't have timing
	lines := strings.Split(resultStr, "\n")
	inInitFunc := false
	for _, line := range lines {
		if strings.Contains(line, "func init()") {
			inInitFunc = true
		}
		if inInitFunc && strings.Contains(line, start) {
			t.Error("init() function was instrumented (should be skipped)")
		}
		if inInitFunc && strings.Contains(line, "}") && !strings.Contains(line, "{") {
			inInitFunc = false
		}
	}
}

// TestBackupCreation tests that backup files are created when requested
func TestBackupCreation(t *testing.T) {
	testCode := `package main

func test() {
	println("test")
}
`

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	backupFile := testFile + ".bak"

	if err := os.WriteFile(testFile, []byte(testCode), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	inst := NewInstrumenter(true) // Enable backup
	if err := inst.InjectFile(testFile); err != nil {
		t.Fatalf("InjectFile failed: %v", err)
	}

	// Check backup exists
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

// TestDoubleInjectPrevention tests that already instrumented files are detected
func TestDoubleInjectPrevention(t *testing.T) {
	testCode := `package main

func calculate(x int) int {
	return x * 2
}
`

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")

	if err := os.WriteFile(testFile, []byte(testCode), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	inst := NewInstrumenter(false)

	// First injection should succeed
	if err := inst.InjectFile(testFile); err != nil {
		t.Fatalf("First InjectFile failed: %v", err)
	}

	// Second injection should fail (already instrumented)
	err := inst.InjectFile(testFile)
	if err == nil {
		t.Error("Second InjectFile should have failed (already instrumented)")
	}
	if !strings.Contains(err.Error(), "no changes needed") {
		t.Errorf("Expected 'no changes needed' error, got: %v", err)
	}
}

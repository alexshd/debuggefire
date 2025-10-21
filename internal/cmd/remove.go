package cmd

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/alexshd/debuggefire/internal/instrumenter"
	"github.com/spf13/cobra"
)

var (
	removeRecursive bool
	removeBackup    bool
)

var removeCmd = &cobra.Command{
	Use:   "remove [file or directory]",
	Short: "Remove timing and debug logging from Go functions",
	Long: `Parse Go source files and automatically remove:
  - Timing code (start := time.Now())
  - Defer statements with debug logging
  - Unused imports (time, log/slog)`,
	Example: `  # Remove from a single file
  debuggefire remove myfile.go
  
  # Remove from all files in a directory
  debuggefire remove ./pkg
  
  # Remove recursively with backup
  debuggefire remove ./pkg --recursive --backup`,
	Args: cobra.ExactArgs(1),
	RunE: runRemove,
}

func init() {
	rootCmd.AddCommand(removeCmd)

	removeCmd.Flags().BoolVarP(&removeRecursive, "recursive", "r", false, "Process directories recursively")
	removeCmd.Flags().BoolVarP(&removeBackup, "backup", "b", true, "Create backup files (.bak)")
}

func runRemove(cmd *cobra.Command, args []string) error {
	targetPath := args[0]

	// Check if path exists
	info, err := os.Stat(targetPath)
	if err != nil {
		return fmt.Errorf("cannot access %s: %v", targetPath, err)
	}

	inst := instrumenter.NewInstrumenter(removeBackup)

	// Process based on file or directory
	if info.IsDir() {
		return processDirectory(inst, targetPath, removeRecursive, false)
	}

	// Single file
	if filepath.Ext(targetPath) != ".go" {
		return fmt.Errorf("file must have .go extension: %s", targetPath)
	}

	slog.Info("processing", slog.String("file", targetPath))
	if err := inst.RemoveFile(targetPath); err != nil {
		return fmt.Errorf("failed to remove: %v", err)
	}

	slog.Info("✅ removed instrumentation", slog.String("file", targetPath))
	return nil
}

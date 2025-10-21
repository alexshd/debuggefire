package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/shdlabs/SSTorytime/debuggefire/internal/instrumenter"
	"github.com/spf13/cobra"
)

var (
	injectRecursive bool
	injectBackup    bool
)

var injectCmd = &cobra.Command{
	Use:   "inject [file or directory]",
	Short: "Inject timing and debug logging into Go functions",
	Long: `Parse Go source files and automatically inject:
  - slog import
  - time import  
  - Timing code with defer at the start of each function
  - Debug logging with function name and duration`,
	Example: `  # Inject into a single file
  debuggefire inject myfile.go
  
  # Inject into all files in a directory
  debuggefire inject ./pkg
  
  # Inject recursively with backup
  debuggefire inject ./pkg --recursive --backup`,
	Args: cobra.ExactArgs(1),
	RunE: runInject,
}

func init() {
	rootCmd.AddCommand(injectCmd)

	injectCmd.Flags().BoolVarP(&injectRecursive, "recursive", "r", false, "Process directories recursively")
	injectCmd.Flags().BoolVarP(&injectBackup, "backup", "b", true, "Create backup files (.bak)")
}

func runInject(cmd *cobra.Command, args []string) error {
	targetPath := args[0]

	// Check if path exists
	info, err := os.Stat(targetPath)
	if err != nil {
		return fmt.Errorf("cannot access %s: %v", targetPath, err)
	}

	inst := instrumenter.NewInstrumenter(injectBackup)

	// Process based on file or directory
	if info.IsDir() {
		return processDirectory(inst, targetPath, injectRecursive, true)
	}

	// Single file
	if filepath.Ext(targetPath) != ".go" {
		return fmt.Errorf("file must have .go extension: %s", targetPath)
	}

	fmt.Printf("Processing file: %s\n", targetPath)
	if err := inst.InjectFile(targetPath); err != nil {
		return fmt.Errorf("failed to inject: %v", err)
	}

	fmt.Printf("  ✓ Instrumented successfully\n")
	return nil
}

func processDirectory(inst *instrumenter.Instrumenter, dir string, recursive bool, inject bool) error {
	var files []string

	if recursive {
		err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() && filepath.Ext(path) == ".go" {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("failed to walk directory: %v", err)
		}
	} else {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return fmt.Errorf("failed to read directory: %v", err)
		}

		for _, entry := range entries {
			if !entry.IsDir() && filepath.Ext(entry.Name()) == ".go" {
				files = append(files, filepath.Join(dir, entry.Name()))
			}
		}
	}

	if len(files) == 0 {
		fmt.Printf("No Go files found in %s\n", dir)
		return nil
	}

	fmt.Printf("Found %d Go files\n", len(files))

	successCount := 0
	errorCount := 0

	for _, file := range files {
		fmt.Printf("Processing: %s\n", file)
		var err error
		if inject {
			err = inst.InjectFile(file)
		} else {
			err = inst.RemoveFile(file)
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "  ✗ Error: %v\n", err)
			errorCount++
		} else {
			fmt.Printf("  ✓ Completed successfully\n")
			successCount++
		}
	}

	fmt.Printf("\nCompleted: %d successful, %d errors\n", successCount, errorCount)

	if errorCount > 0 {
		return fmt.Errorf("encountered %d errors during processing", errorCount)
	}

	return nil
}

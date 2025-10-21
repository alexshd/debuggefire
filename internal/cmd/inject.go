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
	addRecursive bool
	addBackup    bool
)

var add = &cobra.Command{
	Use:   "add [file or directory]",
	Short: "Add timing and debug logging into Go functions",
	Long: `Parse Go source files and automatically inject:
  - slog import
  - time import  
  - Timing code with defer at the start of each function
  - Debug logging with function name and duration`,
	Example: `  # Add to a single file
  debuggefire add myfile.go

  # Add to all files in a directory
  debuggefire add ./pkg

  # Add recursively with backup
  debuggefire add ./pkg --recursive --backup`,
	Args: cobra.ExactArgs(1),
	RunE: runAdd,
}

func init() {
	rootCmd.AddCommand(add)

	add.Flags().BoolVarP(&addRecursive, "recursive", "r", false, "Process directories recursively")
	add.Flags().BoolVarP(&addBackup, "backup", "b", true, "Create backup files (.bak)")
}

func runAdd(cmd *cobra.Command, args []string) error {
	targetPath := args[0]

	// Check if path exists
	info, err := os.Stat(targetPath)
	if err != nil {
		return fmt.Errorf("cannot access %s: %v", targetPath, err)
	}

	inst := instrumenter.NewInstrumenter(addBackup)

	// Process based on file or directory
	if info.IsDir() {
		return processDirectory(inst, targetPath, addRecursive, true)
	}

	// Single file
	if filepath.Ext(targetPath) != ".go" {
		return fmt.Errorf("file must have .go extension: %s", targetPath)
	}

	fmt.Printf("Processing file: %s\n", targetPath)
	if err := inst.InjectFile(targetPath); err != nil {
		return fmt.Errorf("failed to inject: %v", err)
	}

	slog.Info("✅", slog.String("file", targetPath), slog.String("status", "injected successfully"))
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
		slog.Error("no files in", slog.String("directory", dir))
		return nil
	}

	slog.Info("Found", slog.Int("count", len(files)))

	successCount := 0
	errorCount := 0

	for _, file := range files {
		slog.Info("processing", slog.String("file", file))
		var err error
		if inject {
			err = inst.InjectFile(file)
		} else {
			err = inst.RemoveFile(file)
		}

		if err != nil {
			slog.Error("failed to process file", slog.String("file", file), "error", err)
			errorCount++
		} else {
			slog.Info("completed successfully", slog.String("file", file))
			successCount++
		}
	}

	slog.Info("Completed", slog.Int("successful", successCount), slog.Int("errors", errorCount))

	if errorCount > 0 {
		return fmt.Errorf("encountered %d errors during processing", errorCount)
	}

	return nil
}

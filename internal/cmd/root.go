package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "debuggefire",
	Short: "Automatically instrument Go code with debug logging and timing",
	Long: `Debuggefire is a CLI tool that automatically adds slog debug logging
and timing instrumentation to Go functions. It can parse Go source files,
inject timing code, and remove it when needed.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}

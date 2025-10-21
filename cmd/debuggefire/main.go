package main

import (
	"log/slog"
	"os"
	"time"

	"github.com/alexshd/debuggefire/internal/cmd"
	"github.com/lmittmann/tint"
)

func init() {
	// Configure slog with tint for colored output
	slog.SetDefault(slog.New(tint.NewHandler(os.Stderr, &tint.Options{Level: slog.LevelDebug, TimeFormat: "15:04:0000", AddSource: true})))
}

func main() {
	start := time.Now()
	defer slog.Info("main", slog.Duration("duration", time.Since(start)))
	if err := cmd.Execute(); err != nil {
		slog.Error("failed to execute command", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

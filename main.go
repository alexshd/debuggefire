package main

import (
	"log"
	"log/slog"
	"os"
	"time"
)

func main() {
	start := time.Now()
	defer func() {
		slog.Info("Execution time", "duration", time.Since(start))
	}()
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})))
	slog.Info("Hello, Debuggefire!")
	log.Println("This is a standard log message.")
}

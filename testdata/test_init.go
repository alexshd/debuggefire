package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/lmittmann/tint"
)

func init() {
	start := time.Now()
	defer func() {
		slog.Debug("init completed", "duration_ms", time.Since(start).Milliseconds())
	}()

	slog.SetDefault(slog.New(tint.NewHandler(os.Stderr, &tint.Options{Level: slog.LevelDebug, TimeFormat: "15:04:05.000", NoColor: false, AddSource: true})))
}

func Calculate(x, y int) int {
	start := time.Now()
	defer func() {
		slog.Debug("Calculate completed", "duration_ms", time.Since(start).Milliseconds())
	}()
	return x + y
}

func main() {
	start := time.Now()
	defer func() {
		slog.Debug("main completed", "duration_ms", time.Since(start).Milliseconds())
	}()
	result := Calculate(10, 20)
	fmt.Println("Result:", result)
}

package main

import (
    "fmt"
    "log/slog"
    "os"
    "time"
)

func Add(a, b int) int {
    start := time.Now()
    defer func() {
        slog.Debug("Add completed", "duration_ms", time.Since(start).Milliseconds())
    }()
    return a + b
}

func Multiply(a, b int) int {
    start := time.Now()
    defer func() {
        slog.Debug("Multiply completed", "duration_ms", time.Since(start).Milliseconds())
    }()
    result := a * b
    return result
}

func main() {
    // Enable debug logging
    logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
        Level: slog.LevelDebug,
    }))
    slog.SetDefault(logger)
    
    start := time.Now()
    defer func() {
        slog.Debug("main completed", "duration_ms", time.Since(start).Milliseconds())
    }()
    fmt.Println(Add(2, 3))
    fmt.Println(Multiply(4, 5))
}

# Debuggefire

🔥 **Automatic Go Function Instrumentation Tool**

A powerful CLI tool that automatically instruments Go code with timing measurements and debug logging using `slog` and `time` packages.

## Features

- ✅ **Automatic Instrumentation**: Parse Go files and inject timing code into all functions
- ✅ **Init Function with Tint**: Automatically adds an `init()` function with colored logging using `github.com/lmittmann/tint`
- ✅ **Clean Removal**: Remove instrumentation cleanly when debugging is complete (including init function)
- ✅ **Backup Safety**: Optional automatic backups before modifications
- ✅ **Recursive Processing**: Handle entire directory trees
- ✅ **Smart Import Management**: Automatically adds/removes necessary imports (`time`, `log/slog`, `os`, `tint`)
- ✅ **AST-Based**: Uses Go's parser for accurate code manipulation

## Installation

```bash
cd debuggefire
go build -o bin/debuggefire ./cmd/debuggefire
```

Or install globally:

```bash
go install ./cmd/debuggefire
```

## Usage

### Inject Timing Code

```bash
# Single file
debuggefire inject myfile.go

# Directory (non-recursive)
debuggefire inject ./pkg

# Recursive with backup
debuggefire inject ./src --recursive --backup
```

**What it injects:**

1. **Init function** (if not present):

```go
func init() {
    // Initialize structured logging with colored output
    slog.SetDefault(slog.New(
        tint.NewHandler(os.Stderr, &tint.Options{
            Level:      slog.LevelDebug,
            TimeFormat: "15:04:05.000",  // HH:MM:SS format
            NoColor:    false,           // Enable colored output
            AddSource:  true,
        }),
    ))
}
```

2. **Timing code in all functions** (except init):

```go
func YourFunction(param string) result {
    start := time.Now()
    defer func() {
        slog.Debug("YourFunction completed",
            "duration_ms", time.Since(start).Milliseconds())
    }()

    // Your original code here
}
```

3. **Required imports**:

```go
import (
    "time"
    "log/slog"
    "os"
    "github.com/lmittmann/tint"
)
```

### Remove Timing Code

```bash
# Single file
debuggefire remove myfile.go

# Directory (recursive)
debuggefire remove ./pkg --recursive
```

### Command Options

**inject/remove flags:**

- `-r, --recursive`: Process directories recursively
- `-b, --backup`: Create .bak backup files (default: true)
- `-h, --help`: Show help

## Example Workflow

```bash
# 1. Instrument your code for debugging
./bin/debuggefire inject ./pkg/mypackage --recursive

# 2. Ensure tint dependency is installed
go get github.com/lmittmann/tint

# 3. Run your application - you'll see colored debug output with timestamps!
go run main.go

# Example output:
# 19:20:43.921 DBG myfile.go:19 Calculate completed duration_ms=0
# Result: 30
# 19:20:43.921 DBG myfile.go:27 main completed duration_ms=2

# 4. Remove instrumentation when done
./bin/debuggefire remove ./pkg/mypackage --recursive
```

## What Gets Injected

### Before:

```go
package main

import "fmt"

func Calculate(x, y int) int {
    return x + y
}
```

### After Injection:

```go
package main

import (
    "fmt"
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
            TimeFormat: "15:04:05.000",
            NoColor:    false,
            AddSource:  true,
        }),
    ))
}

func Calculate(x, y int) int {
    start := time.Now()
    defer func() {
        slog.Debug("Calculate completed",
            "duration_ms", time.Since(start).Milliseconds())
    }()
    return x + y
}
```

## Architecture

```
debuggefire/
├── cmd/
│   └── debuggefire/     # Main entry point
├── internal/
│   ├── cmd/             # Cobra commands (inject, remove)
│   └── instrumenter/    # Core AST manipulation logic
├── testdata/            # Test files
└── bin/                 # Compiled binaries
```

## Technical Details

- **Parser**: Uses `go/parser` and `go/ast` for accurate code analysis
- **Safety**: AST-based manipulation preserves code structure
- **Imports**: Automatically manages `time`, `log/slog`, `os`, and `github.com/lmittmann/tint` imports
- **Detection**: Smart detection of already-instrumented functions
- **Init Function**: Skips instrumentation of `init()` function to preserve logging setup
- **Colored Output**: Uses tint for beautiful colored debug output with timestamps and source locations

## Development

### Build

```bash
go build -o bin/debuggefire ./cmd/debuggefire
```

### Test

```bash
# Create a test file
cat > test.go <<'EOF'
package main

func Test() {
    println("test")
}
EOF

# Inject
./bin/debuggefire inject test.go

# Verify injection
cat test.go

# Remove
./bin/debuggefire remove test.go

# Verify removal
cat test.go
```

### Dependencies

**Tool dependencies:**

- `github.com/spf13/cobra` - CLI framework
- Go standard library (`go/parser`, `go/ast`, `go/format`)

**Instrumented code dependencies:**

- `github.com/lmittmann/tint` - Colored structured logging
- `log/slog` - Go structured logging (Go 1.21+)
- `time` - Timing measurements
- `os` - Standard output/error streams

**Note**: After instrumentation, your project will need to add tint as a dependency:

```bash
go get github.com/lmittmann/tint
```

## Integration with SSTorytime

This tool was created to instrument the SSTorytime project for performance debugging. Use it to:

1. Add timing logs to all database query functions
2. Monitor function execution times
3. Identify performance bottlenecks
4. Remove instrumentation for production builds

## Known Limitations

- Comments may be repositioned during AST manipulation
- Does not instrument anonymous functions within functions
- Requires valid Go syntax (won't process files with syntax errors)

## License

MIT

## Author

Created as part of the SSTorytime debugging toolkit.

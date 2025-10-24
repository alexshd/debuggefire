# Changelog

## [0.1.0] - 2025-10-24

### Added

- **Automatic init() function injection**: Tool now adds a properly configured `init()` function with tint logger setup
- **Colored debug output**: Integration with `github.com/lmittmann/tint` for beautiful colored logs with timestamps
- **Source location tracking**: Debug output includes file and line numbers via `AddSource: true`
- **Smart init() handling**:
  - Skips instrumentation of init() function itself
  - Detects existing init() and doesn't duplicate
  - Removes init() during cleanup if it contains tint configuration
- **Enhanced import management**: Now manages `os` and `github.com/lmittmann/tint` imports in addition to `time` and `log/slog`

### Changed

- Init function is automatically created with the following tint configuration:
  ```go
  slog.SetDefault(slog.New(
      tint.NewHandler(os.Stderr, &tint.Options{
          Level:      slog.LevelDebug,
          TimeFormat: "15:04:05.000",  // HH:MM:SS.mmm format
          NoColor:    false,           // Colored output enabled
          AddSource:  true,            // Include source file:line
      }),
  ))
  ```
- Functions are no longer instrumented if named "init" to preserve the logging configuration
- Removal now cleans up the init function and all related imports (`os`, `tint`)

### Technical Details

- New method: `ensureInitFunction()` - Creates init with tint logger if not present
- New method: `removeInitFunction()` - Removes init function during cleanup
- New method: `isInitWithTint()` - Detects init functions containing tint.NewHandler
- Updated: `ensureImports()` - Now handles `os` and `tint` imports
- Updated: `removeUnusedImports()` - Cleans up `os` and `tint` when removed
- Updated: Function instrumentation loop - Skips `init` function

### Output Example

Before this update:

```
2025/10/20 19:03:08 DEBUG Calculate completed duration_ms=0
```

After this update (with tint):

```
19:26:24.269 DBG testdata/test_init_clean.go:20 Calculate completed duration_ms=0
```

- Colored output (DBG in cyan, error in red, etc.)
- Compact timestamp (HH:MM:SS.mmm)
- Source file and line number
- Clean, readable format

### Testing

- **Comprehensive test suite**: 17 tests covering instrumenter and cmd packages
- **Test coverage**:
  - AST manipulation correctness
  - CLI argument parsing
  - File/directory handling
  - Error cases and edge cases
  - Add/remove roundtrip verification
  - Backup functionality
  - Recursive vs non-recursive processing

### Fixed

- Test isolation issue with package-level flag variables
- AST construction bug in fallback defer code generation
- Variable naming collision prevention using `__debuggefire_t0__`

## Previous Development

### Initial Implementation

- AST-based Go code instrumentation
- Cobra CLI with add/remove commands
- Automatic timing code injection with slog.Debug
- Recursive directory processing
- Backup file support
- Smart import management for time and log/slog

```

```

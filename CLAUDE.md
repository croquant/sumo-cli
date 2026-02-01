# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Sumo CLI is a Go CLI for querying the Sumo API (sumo-api.com), optimized for LLM agent usage. All output is JSON with consistent `{success: bool, data/error: ...}` structure.

## Build Commands

```bash
make build    # Build binary to ./sumo
make clean    # Remove binary
go build -o sumo .  # Direct build
```

## Architecture

```
cmd/           # Cobra commands (root.go initializes global client in PersistentPreRun)
internal/api/  # HTTP client (client.go) and error types (errors.go)
internal/output/  # JSON formatting helpers
```

**Command pattern**: Each `cmd/<resource>_<action>.go` file defines flags as package vars, a `cobra.Command`, and registers via `init()`. The root command sets up global flags (`--base-url`, `--timeout`, `--pretty`) and initializes the API client.

**Command format**: `sumo <resource> <action> [args] [flags]`

Resources: `rikishi` (wrestlers), `basho` (tournaments), `kimarite` (winning techniques), plus standalone `measurements`, `ranks`, `shikonas`.

## Adding New Commands

1. Create `cmd/<resource>_<action>.go` following existing patterns
2. Define command flags as package-level vars
3. Register with parent command in `init()`
4. Use `output.Print`/`PrintPretty` for success, `output.PrintError`/`PrintErrorPretty` for errors
5. Exit with `os.Exit(1)` on error

## Self-Evolution & Correction Protocol

You are responsible for your own "Memory." You must proactively update the `### Lessons Learned` section in this file whenever:

1. **User Correction:** I point out a mistake or a better way to do something.
2. **Self-Correction:** You realize a mistake mid-stream (e.g., "Wait, I should have...") or find a bug in your previous response.
3. **Implicit Feedback:** You notice a pattern where I consistently ask for the same modification across multiple tasks.

### Update Workflow

- **Analyze:** Identify why the mistake happened (e.g., "I ignored the existing type definitions").
- **Codify:** Write a mandatory rule to avoid that specific pitfall.
- **Commit:** Update the `Lessons Learned` list before finalizing the task. Do not wait for permission.

### Lessons Learned

- (Rules will be added here automatically after every correction)

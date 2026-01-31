# Cumo CLI Implementation Plan

A Go CLI tool for querying the Sumo API, optimized for LLM agent usage.

## Command Structure

```
cumo <resource> <action> [args] [flags]
```

### Commands

| Command | API Endpoint | Description |
|---------|-------------|-------------|
| `cumo rikishi list` | GET /api/rikishis | List all wrestlers |
| `cumo rikishi get <id>` | GET /api/rikishi/:id | Get wrestler details |
| `cumo rikishi stats <id>` | GET /api/rikishi/:id/stats | Get wrestler statistics |
| `cumo rikishi matches <id>` | GET /api/rikishi/:id/matches | List wrestler matches |
| `cumo rikishi head-to-head <id> <opponentId>` | GET /api/rikishi/:id/matches/:opponentId | Head-to-head record |
| `cumo basho get <bashoId>` | GET /api/basho/:bashoId | Tournament info |
| `cumo basho banzuke <bashoId> <division>` | GET /api/basho/:bashoId/banzuke/:division | Rankings |
| `cumo basho torikumi <bashoId> <division> <day>` | GET /api/basho/:bashoId/torikumi/:division/:day | Daily matches |
| `cumo kimarite list` | GET /api/kimarite | List winning techniques |
| `cumo kimarite get <name>` | GET /api/kimarite/:name | Technique details |
| `cumo measurements` | GET /api/measurements | Wrestler measurements |
| `cumo ranks` | GET /api/ranks | Rank information |
| `cumo shikonas` | GET /api/shikonas | Ring names |

### Global Flags

- `--base-url` - Override API base URL (default: https://sumo-api.com)
- `--timeout` - Request timeout (default: 30s)
- `--pretty` - Pretty-print JSON output

## Output Format

All output is JSON with consistent structure:

```json
// Success
{"success": true, "data": {...}}

// Error
{"success": false, "error": {"code": "http_404", "message": "Not found"}}
```

## Project Structure

```
cumo/
├── main.go
├── go.mod
├── Makefile
├── cmd/
│   ├── root.go              # Root command, global flags
│   ├── rikishi.go           # Parent command
│   ├── rikishi_list.go
│   ├── rikishi_get.go
│   ├── rikishi_stats.go
│   ├── rikishi_matches.go
│   ├── rikishi_head_to_head.go
│   ├── basho.go             # Parent command
│   ├── basho_get.go
│   ├── basho_banzuke.go
│   ├── basho_torikumi.go
│   ├── kimarite.go          # Parent command
│   ├── kimarite_list.go
│   ├── kimarite_get.go
│   ├── measurements.go
│   ├── ranks.go
│   └── shikonas.go
└── internal/
    ├── api/
    │   ├── client.go        # HTTP client
    │   └── errors.go        # Error types
    └── output/
        └── json.go          # JSON formatting
```

## Implementation Steps

1. **Initialize Go module** ✅
   - `go mod init github.com/maxime/cumo`
   - Add cobra dependency

2. **Create internal packages** ✅
   - `internal/api/client.go` - HTTP client with timeout, error wrapping
   - `internal/api/errors.go` - APIError type with code/message
   - `internal/output/json.go` - Print/PrintError functions

3. **Create root command** ✅
   - `cmd/root.go` - Global flags, client initialization, error handling

4. **Implement resource commands** (in order)
   - Rikishi commands (list, get, stats, matches, head-to-head)
   - Basho commands (get, banzuke, torikumi)
   - Kimarite commands (list, get)
   - Simple commands (measurements, ranks, shikonas)

5. **Add main.go entry point** ✅

6. **Add Makefile** ✅
   - `make build` - compile to `./cumo`
   - `make clean` - remove binary

## Key Design Decisions

- **Cobra framework**: Standard Go CLI library, generates help automatically
- **JSON-only output**: No tables, optimized for LLM parsing
- **Minimal dependencies**: Only cobra + standard library
- **Consistent error codes**: `http_404`, `request_failed`, `parse_failed`, etc.
- **Self-documenting**: Each command includes examples and output format in --help

## Verification

1. Build: `go build -o cumo .`
2. Test commands:
   ```bash
   ./cumo rikishi list
   ./cumo rikishi get 1
   ./cumo basho get 202401
   ./cumo kimarite list
   ```
3. Verify JSON output parses correctly
4. Test error cases (invalid IDs, network errors)

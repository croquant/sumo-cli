# Cumo

A Go CLI for querying the [Sumo API](https://sumo-api.com), optimized for LLM agent usage.

## Features

- Query wrestler (rikishi) information, stats, and match history
- Browse tournament (basho) data including banzuke rankings and torikumi schedules
- Explore winning techniques (kimarite) with usage statistics
- Track measurements, ranks, and shikona (ring name) changes
- Consistent JSON output format for easy parsing
- Configurable timeouts and pretty-printing

## Installation

```bash
make build
```

This creates the `cumo` binary in the current directory.

## Quick Start

```bash
# List active wrestlers
cumo rikishi list --limit 10 --pretty

# Get a specific wrestler with their rank history
cumo rikishi get 1234 --ranks --pretty

# View the January 2024 tournament
cumo basho get 202401 --pretty

# Get makuuchi division banzuke
cumo basho banzuke 202401 makuuchi --pretty
```

## Output Format

All commands return JSON with a consistent structure:

**Success:**
```json
{
  "success": true,
  "data": { ... }
}
```

**Error:**
```json
{
  "success": false,
  "error": "error message"
}
```

## Global Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--base-url` | string | `https://sumo-api.com` | Base URL for the API |
| `--timeout` | duration | `30s` | Request timeout |
| `--pretty` | bool | `false` | Pretty print JSON output |

## Commands

### Rikishi (Wrestlers)

| Command | Description |
|---------|-------------|
| [`cumo rikishi list`](docs/rikishi-list.md) | List wrestlers with filtering options |
| [`cumo rikishi get`](docs/rikishi-get.md) | Get a wrestler by ID |
| [`cumo rikishi stats`](docs/rikishi-stats.md) | Get stats for a wrestler |
| [`cumo rikishi matches`](docs/rikishi-matches.md) | Get matches for a wrestler |
| [`cumo rikishi head-to-head`](docs/rikishi-head-to-head.md) | Get head-to-head record between two wrestlers |

### Basho (Tournaments)

| Command | Description |
|---------|-------------|
| [`cumo basho get`](docs/basho-get.md) | Get tournament information |
| [`cumo basho banzuke`](docs/basho-banzuke.md) | Get banzuke (ranking) for a division |
| [`cumo basho torikumi`](docs/basho-torikumi.md) | Get torikumi (match schedule) for a day |

### Kimarite (Winning Techniques)

| Command | Description |
|---------|-------------|
| [`cumo kimarite list`](docs/kimarite-list.md) | List all winning techniques |
| [`cumo kimarite get`](docs/kimarite-get.md) | Get matches by winning technique |

### Standalone Commands

| Command | Description |
|---------|-------------|
| [`cumo measurements`](docs/measurements.md) | Query measurement records |
| [`cumo ranks`](docs/ranks.md) | Query rank records |
| [`cumo shikonas`](docs/shikonas.md) | Query shikona (ring name) records |

## Documentation

Full documentation for each command is available in the [docs/](docs/) directory.

## License

MIT

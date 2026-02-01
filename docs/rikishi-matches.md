# sumo rikishi matches

Get the match history for a wrestler.

## Usage

```bash
sumo rikishi matches <id> [flags]
```

## Arguments

| Argument | Description |
|----------|-------------|
| `id` | The wrestler's unique identifier (required) |

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--basho-id` | string | | Filter by basho ID (YYYYMM format) |

## Examples

Get all matches for a wrestler:

```bash
sumo rikishi matches 1234 --pretty
```

Get matches from a specific tournament:

```bash
sumo rikishi matches 1234 --basho-id 202401 --pretty
```

## API Endpoint

`GET /api/rikishi/{id}/matches`

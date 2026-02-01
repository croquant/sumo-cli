# sumo rikishi head-to-head

Get the head-to-head match record between two wrestlers.

## Usage

```bash
sumo rikishi head-to-head <id> <opponentId> [flags]
```

## Arguments

| Argument | Description |
|----------|-------------|
| `id` | The first wrestler's unique identifier (required) |
| `opponentId` | The opponent wrestler's unique identifier (required) |

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--basho-id` | string | | Filter by basho ID (YYYYMM format) |

## Examples

Get all head-to-head matches between two wrestlers:

```bash
sumo rikishi head-to-head 1234 5678 --pretty
```

Get head-to-head from a specific tournament:

```bash
sumo rikishi head-to-head 1234 5678 --basho-id 202401 --pretty
```

## API Endpoint

`GET /api/rikishi/{id}/matches/{opponentId}`

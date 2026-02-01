# cumo rikishi stats

Get career statistics for a wrestler.

## Usage

```bash
cumo rikishi stats <id>
```

## Arguments

| Argument | Description |
|----------|-------------|
| `id` | The wrestler's unique identifier (required) |

## Examples

Get wrestler statistics:

```bash
cumo rikishi stats 1234 --pretty
```

## API Endpoint

`GET /api/rikishi/{id}/stats`

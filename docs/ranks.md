# sumo ranks

Query wrestler rank records.

## Usage

```bash
sumo ranks [flags]
```

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--rikishi-id` | int | | Filter by wrestler ID |
| `--basho-id` | string | | Filter by basho ID (YYYYMM format) |
| `--sort-order` | string | desc | Sort order: `asc` or `desc` |

## Examples

Get all rank records:

```bash
sumo ranks --pretty
```

Get rank history for a specific wrestler:

```bash
sumo ranks --rikishi-id 1234 --pretty
```

Get ranks from a specific tournament:

```bash
sumo ranks --basho-id 202401 --pretty
```

Get a wrestler's rank progression from debut:

```bash
sumo ranks --rikishi-id 1234 --sort-order asc --pretty
```

## API Endpoint

`GET /api/ranks`

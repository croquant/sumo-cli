# cumo ranks

Query wrestler rank records.

## Usage

```bash
cumo ranks [flags]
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
cumo ranks --pretty
```

Get rank history for a specific wrestler:

```bash
cumo ranks --rikishi-id 1234 --pretty
```

Get ranks from a specific tournament:

```bash
cumo ranks --basho-id 202401 --pretty
```

Get a wrestler's rank progression from debut:

```bash
cumo ranks --rikishi-id 1234 --sort-order asc --pretty
```

## API Endpoint

`GET /api/ranks`

# sumo shikonas

Query shikona (ring name) records.

## Usage

```bash
sumo shikonas [flags]
```

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--rikishi-id` | int | | Filter by wrestler ID |
| `--basho-id` | string | | Filter by basho ID (YYYYMM format) |
| `--sort-order` | string | | Sort order: `asc` or `desc` |

## About Shikonas

A shikona is a wrestler's professional ring name. Wrestlers often change their shikona as they rise through the ranks, with higher-ranked wrestlers sometimes adopting more prestigious names from their stable's history.

## Examples

Get all shikona records:

```bash
sumo shikonas --pretty
```

Get shikona history for a specific wrestler:

```bash
sumo shikonas --rikishi-id 1234 --pretty
```

Get shikona changes from a specific tournament:

```bash
sumo shikonas --basho-id 202401 --pretty
```

Get a wrestler's name history in chronological order:

```bash
sumo shikonas --rikishi-id 1234 --sort-order asc --pretty
```

## API Endpoint

`GET /api/shikonas`

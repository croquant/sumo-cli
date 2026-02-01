# cumo measurements

Query wrestler measurement records (height and weight).

## Usage

```bash
cumo measurements [flags]
```

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--rikishi-id` | int | | Filter by wrestler ID |
| `--basho-id` | string | | Filter by basho ID (YYYYMM format) |
| `--sort-order` | string | desc | Sort order: `asc` or `desc` |

## Examples

Get all measurement records:

```bash
cumo measurements --pretty
```

Get measurements for a specific wrestler:

```bash
cumo measurements --rikishi-id 1234 --pretty
```

Get measurements from a specific tournament:

```bash
cumo measurements --basho-id 202401 --pretty
```

Get a wrestler's measurement history in chronological order:

```bash
cumo measurements --rikishi-id 1234 --sort-order asc --pretty
```

## API Endpoint

`GET /api/measurements`

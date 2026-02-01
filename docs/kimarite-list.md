# sumo kimarite list

List all winning techniques (kimarite) with usage statistics.

## Usage

```bash
sumo kimarite list [flags]
```

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--sort-field` | string | | Field to sort by |
| `--sort-order` | string | asc | Sort order: `asc` or `desc` |
| `--limit` | int | | Limit the number of results |
| `--skip` | int | | Number of records to skip |

## Examples

List all kimarite:

```bash
sumo kimarite list --pretty
```

List top 10 most common kimarite:

```bash
sumo kimarite list --sort-field count --sort-order desc --limit 10 --pretty
```

Paginate through results:

```bash
sumo kimarite list --limit 20 --skip 0 --pretty   # First page
sumo kimarite list --limit 20 --skip 20 --pretty  # Second page
```

## API Endpoint

`GET /api/kimarite`

# cumo kimarite get

Get matches where a specific winning technique was used.

## Usage

```bash
cumo kimarite get <name> [flags]
```

## Arguments

| Argument | Description |
|----------|-------------|
| `name` | Name of the kimarite (required) |

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--sort-order` | string | asc | Sort order: `asc` or `desc` |
| `--limit` | int | | Limit the number of results (max 1000) |
| `--skip` | int | | Number of records to skip |

## Common Kimarite

| Name | Description |
|------|-------------|
| `oshidashi` | Push out |
| `yorikiri` | Force out |
| `hatakikomi` | Slap down |
| `hikiotoshi` | Pull down |
| `uwatenage` | Overarm throw |
| `shitatenage` | Underarm throw |
| `okuridashi` | Rear push out |
| `tsukiotoshi` | Thrust down |

## Examples

Get matches won by oshidashi:

```bash
cumo kimarite get oshidashi --pretty
```

Get the 100 most recent yorikiri victories:

```bash
cumo kimarite get yorikiri --sort-order desc --limit 100 --pretty
```

## API Endpoint

`GET /api/kimarite/{name}`

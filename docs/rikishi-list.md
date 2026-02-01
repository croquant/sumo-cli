# sumo rikishi list

List wrestlers with filtering and pagination options.

## Usage

```bash
sumo rikishi list [flags]
```

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--limit` | int | 1000 | Maximum number of results (max 1000) |
| `--skip` | int | 0 | Number of records to skip |
| `--heya` | string | | Filter by stable name |
| `--shikona` | string | | Search by English shikona |
| `--sumodb-id` | int | | Search by sumoDB ID |
| `--nsk-id` | int | | Search by NSK ID |
| `--intai` | bool | false | Include retired rikishi |
| `--measurements` | bool | false | Include measurement history |
| `--ranks` | bool | false | Include rank history |
| `--shikonas` | bool | false | Include shikona history |

## Examples

List the first 10 wrestlers:

```bash
sumo rikishi list --limit 10 --pretty
```

Find wrestlers from a specific stable:

```bash
sumo rikishi list --heya "Tatsutaryu" --pretty
```

Search by shikona:

```bash
sumo rikishi list --shikona "Terunofuji" --pretty
```

Include retired wrestlers with their full history:

```bash
sumo rikishi list --intai --measurements --ranks --shikonas --pretty
```

Paginate through results:

```bash
sumo rikishi list --limit 100 --skip 0 --pretty   # First page
sumo rikishi list --limit 100 --skip 100 --pretty # Second page
```

## API Endpoint

`GET /api/rikishis`

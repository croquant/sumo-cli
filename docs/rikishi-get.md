# cumo rikishi get

Get detailed information about a specific wrestler by their ID.

## Usage

```bash
cumo rikishi get <id> [flags]
```

## Arguments

| Argument | Description |
|----------|-------------|
| `id` | The wrestler's unique identifier (required) |

## Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--measurements` | bool | false | Include measurement history |
| `--ranks` | bool | false | Include rank history |
| `--shikonas` | bool | false | Include shikona history |

## Examples

Get basic wrestler information:

```bash
cumo rikishi get 1234 --pretty
```

Get wrestler with measurement history:

```bash
cumo rikishi get 1234 --measurements --pretty
```

Get wrestler with complete history:

```bash
cumo rikishi get 1234 --measurements --ranks --shikonas --pretty
```

## API Endpoint

`GET /api/rikishi/{id}`

# sumo basho banzuke

Get the banzuke (ranking table) for a tournament division.

## Usage

```bash
sumo basho banzuke <bashoId> <division>
```

## Arguments

| Argument | Description |
|----------|-------------|
| `bashoId` | Tournament ID in YYYYMM format (required) |
| `division` | Division name (required) |

## Divisions

| Division | Description |
|----------|-------------|
| `makuuchi` | Top division (42 wrestlers) |
| `juryo` | Second division (28 wrestlers) |
| `makushita` | Third division |
| `sandanme` | Fourth division |
| `jonidan` | Fifth division |
| `jonokuchi` | Sixth division (entry level) |

## Examples

Get makuuchi banzuke for January 2024:

```bash
sumo basho banzuke 202401 makuuchi --pretty
```

Get juryo banzuke:

```bash
sumo basho banzuke 202401 juryo --pretty
```

## API Endpoint

`GET /api/basho/{bashoId}/banzuke/{division}`

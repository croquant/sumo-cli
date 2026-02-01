# sumo basho torikumi

Get the torikumi (match schedule) for a specific day of a tournament.

## Usage

```bash
sumo basho torikumi <bashoId> <division> <day>
```

## Arguments

| Argument | Description |
|----------|-------------|
| `bashoId` | Tournament ID in YYYYMM format (required) |
| `division` | Division name (required) |
| `day` | Day number, 1-15 (required) |

## Divisions

| Division | Description |
|----------|-------------|
| `makuuchi` | Top division |
| `juryo` | Second division |
| `makushita` | Third division |
| `sandanme` | Fourth division |
| `jonidan` | Fifth division |
| `jonokuchi` | Sixth division |

## Examples

Get makuuchi matches for day 1:

```bash
sumo basho torikumi 202401 makuuchi 1 --pretty
```

Get juryo matches for the final day:

```bash
sumo basho torikumi 202401 juryo 15 --pretty
```

## API Endpoint

`GET /api/basho/{bashoId}/torikumi/{division}/{day}`

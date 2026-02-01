# sumo basho get

Get information about a tournament.

## Usage

```bash
sumo basho get <bashoId>
```

## Arguments

| Argument | Description |
|----------|-------------|
| `bashoId` | Tournament ID in YYYYMM format (required) |

## Basho ID Format

Tournaments are identified by year and month in `YYYYMM` format:

| Month | Tournament |
|-------|------------|
| 01 | Hatsu Basho (January, Tokyo) |
| 03 | Haru Basho (March, Osaka) |
| 05 | Natsu Basho (May, Tokyo) |
| 07 | Nagoya Basho (July, Nagoya) |
| 09 | Aki Basho (September, Tokyo) |
| 11 | Kyushu Basho (November, Fukuoka) |

## Examples

Get the January 2024 tournament:

```bash
sumo basho get 202401 --pretty
```

Get the November 2023 tournament:

```bash
sumo basho get 202311 --pretty
```

## API Endpoint

`GET /api/basho/{bashoId}`

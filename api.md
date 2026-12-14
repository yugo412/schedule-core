# Schedules API

Public read-only API for listing, searching, and fetching running schedule details.

- Production: `https://api.schedules.run`
- Local: `http://127.0.0.1:18080`

## `GET /v1/schedules`

Returns upcoming schedules by default. Use `q` to search, or combine filters to narrow the list.

### Query parameters

All parameters are optional.

| Parameter | Type | Default | Description |
| --- | --- | --- | --- |
| `q` | string | – | Keyword, at most 100 characters. When set, the default sort becomes `relevance` and the response includes `highlight`. |
| `from` | `YYYY-MM-DD` | today (Asia/Jakarta) | Inclusive start date. Without it, only schedules that start today or later are returned. |
| `to` | `YYYY-MM-DD` | – | Inclusive end date, up to the end of that day. |
| `region` | string, repeatable | – | Region name, for example `Jawa Timur`. |
| `city` | string, repeatable | – | City or regency name. |
| `type` | string, repeatable | – | Schedule type, for example `Race` or `Trail Run`. |
| `badge` | string, repeatable | – | One of `unverified`, `verified`, `suspected`, `scam`, `official`, `canceled`. |
| `virtual` | boolean | – | `true` or `false`. |
| `distance` | number | – | Distance in kilometers, for example `10`, `21.1`, or `42.195`. Matched against distance labels such as `10K` and `21K`. |
| `sort` | string | `date_asc` | One of `date_asc`, `date_desc`, `relevance`. Defaults to `relevance` when `q` is set. |
| `page` | integer | `1` | Page number, starting at 1. |
| `per_page` | integer | `20` | Page size, maximum `100`. Values above the maximum are clamped. |
| `facets` | comma-separated list | – | Any of `region`, `types`, `badge`, `is_virtual`. |

Repeatable parameters can be passed more than once:

```bash
curl -s "https://api.schedules.run/v1/schedules?type=Race&type=Fun+Run&region=Jawa+Timur&per_page=5"
```

### Response

```json
{
  "data": [
    {
      "url": "https://schedules.run/event/roof-of-tulungagung-2026",
      "registration_url": "https://jadwallari.com/official/roof-of-tulungagung-2026",
      "slug": "roof-of-tulungagung-2026",
      "title": "Roof of Tulungagung",
      "highlight": {
        "title": "<mark>Roof</mark> of Tulungagung",
        "venue": "Candi Dadi",
        "city": "Kabupaten Tulungagung",
        "region": "Jawa Timur",
        "types": ["Race", "Road Run", "Trail Run"]
      },
      "badge": "unverified",
      "started_at": "2026-12-18T22:00:00.000000Z",
      "finished_at": "2026-12-19T22:00:00.000000Z",
      "local_started_at": "Sabtu, 19 Desember 2026",
      "date": { "day": "19", "month": "Des", "year": "2026" },
      "is_virtual": false,
      "venue": "Candi Dadi",
      "city": "Kabupaten Tulungagung",
      "region": "Jawa Timur",
      "types": ["Race", "Road Run", "Trail Run"],
      "distances": ["5K", "10K", "21K"]
    }
  ],
  "meta": {
    "total": 94,
    "page": 1,
    "per_page": 20,
    "total_pages": 5,
    "has_more": true,
    "query": "roof",
    "sort": "relevance"
  },
  "facets": {
    "region": { "Jawa Timur": 24, "Jawa Barat": 14 },
    "types": { "Road Run": 82, "Race": 46 }
  }
}
```

Notes:

- The internal `id` is not exposed. Use `url` or `slug`.
- `url` is the canonical event page on `schedules.run`.
- `registration_url` points to the tracked redirect on `jadwallari.com`. It is `null` when the schedule has no registration link.
- `highlight` is only present when `q` is set. Values wrap matching text in `<mark>` tags.
- `facets` is only present when requested.
- `meta.query` is only present when `q` is set.

### Examples

```bash
# Upcoming schedules with facets
curl -s "https://api.schedules.run/v1/schedules?per_page=2&facets=region,types"

# Search
curl -s "https://api.schedules.run/v1/schedules?q=borobudur&per_page=5"

# Search the archive
curl -s "https://api.schedules.run/v1/schedules?q=borobudur&from=2025-01-01"

# Trail runs in East Java with a 21K category
curl -s "https://api.schedules.run/v1/schedules?type=Trail+Run&region=Jawa+Timur&distance=21"
```

### Errors

| Status | Code | Meaning |
| --- | --- | --- |
| `400` | `invalid_parameter` | A query parameter has an invalid value. |
| `429` | `rate_limit_exceeded` | Too many requests. See the `Retry-After` header. |
| `503` | `search_unavailable` | The search backend is not configured or temporarily unavailable. |

Error body:

```json
{
  "error": {
    "code": "invalid_parameter",
    "message": "from must use YYYY-MM-DD"
  }
}
```

### Behavior

- Dates and the default `from` use `Asia/Jakarta`. Timestamps in the response are UTC.
- Responses include `Cache-Control: public, max-age=30, stale-while-revalidate=60`.
- CORS is limited to the configured origins.
- Requests are rate limited per client IP.

## `GET /v1/schedules/{slug}`

Returns details for one schedule. `slug` is the same slug used in the event URL.

```bash
curl -s "https://api.schedules.run/v1/schedules/wilis-run"
```

### Response

```json
{
  "url": "https://schedules.run/event/wilis-run",
  "registration_url": "https://jadwallari.com/official/wilis-run",
  "slug": "wilis-run",
  "title": "Wilis Run",
  "description": "Deskripsi jadwal lari.",
  "badge": "verified",
  "started_at": "2026-12-18T22:00:00Z",
  "finished_at": "2026-12-19T22:00:00Z",
  "registration_opened_at": "2026-01-01T00:00:00Z",
  "local_started_at": "Sabtu, 19 Desember 2026",
  "date": { "day": "19", "month": "Des", "year": "2026" },
  "is_virtual": false,
  "venue": "Candi Dadi",
  "city": "Kabupaten Tulungagung",
  "region": "Jawa Timur",
  "location": "Candi Dadi, Kabupaten Tulungagung, Jawa Timur",
  "types": ["Race", "Trail Run"],
  "distances": ["5K", "10K"],
  "packages": [
    {
      "title": "5K Umum",
      "price": 250000,
      "price_type": "normal",
      "is_sold": false,
      "url": "https://example.com/5k",
      "started_at": "2026-01-01T00:00:00Z",
      "ended_at": "2026-02-01T00:00:00Z",
      "quota": 100
    }
  ]
}
```

Notes:

- `description` is the stored schedule description.
- `packages` excludes hidden packages.
- `registration_url` is null when the schedule has no registration link.
- `location` is composed from venue, city, and region.

### Errors

| Status | Code | Meaning |
| --- | --- | --- |
| `400` | `invalid_parameter` | The slug is invalid. |
| `404` | `not_found` | No schedule matches the slug. |
| `429` | `rate_limit_exceeded` | Too many requests. |
| `503` | `detail_unavailable` | The database is not available. |

## Configuration

| Environment variable | Default | Description |
| --- | --- | --- |
| `MAIN_URL` | – | Base URL for canonical schedule links. |
| `APP_REDIRECT_URL` | `https://jadwallari.com` | Base URL for registration links. |
| `MEILISEARCH_HOST` | – | Meilisearch base URL. |
| `MEILISEARCH_SEARCH_KEY` | `MEILISEARCH_PUB_KEY` | Search-only Meilisearch key. |
| `MEILISEARCH_INDEX` | `schedules` | Index name. |
| `MEILISEARCH_PREFIX` | – | Index prefix for non-production environments. |
| `API_TIMEZONE` | `Asia/Jakarta` | Timezone used for date filters. |
| `API_PER_PAGE` | `20` | Default page size. |
| `API_MAX_PER_PAGE` | `100` | Maximum page size. |
| `API_CORS_ORIGINS` | `https://schedules.run,https://www.schedules.run` | Comma-separated allowed origins. |
| `API_RATE_LIMIT` | `120` | Requests per minute per IP. |

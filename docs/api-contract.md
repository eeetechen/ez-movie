# ez-movie HTTP API

The API is same-origin under `/api`. Send JSON requests with `Content-Type: application/json`. JSON responses use that media type as well. The image endpoint returns image bytes on success. Round 0 serves the embedded index and `GET /api/health`. The table specifies the API for subsequent rounds.

| Method | Path | Request | Success response | Error codes |
| --- | --- | --- | --- | --- |
| GET | `/api/config` | None | 200 `ConfigState` | `internal_error` |
| PUT | `/api/config` | `SettingsUpdate` | 200 `ConfigState` with `requiresRestart` | `invalid_request`, `internal_error` |
| POST | `/api/config/test-downloader` | `{downloader: DownloaderInput}` | 200 `{connected: true}` | `invalid_request`, `downloader_unavailable` |
| GET | `/api/discover` | Optional query `max` | 200 `TMDBCard[]` | `invalid_request`, `upstream_unavailable` |
| POST | `/api/search` | `{q: string}` | 200 `SearchResult[]` | `invalid_request`, `upstream_unavailable` |
| GET | `/api/card/{tmdbType}/{tmdbId}` | Type `movie` or `tv`, positive numeric TMDB ID | 200 `CardDetail` | `invalid_request`, `not_found`, `upstream_unavailable` |
| POST | `/api/download` | `{cardId: string}` | 202 `Download`, or 200 for a previously accepted submission | `invalid_request`, `setup_required`, `not_found`, `no_candidates`, `confirm_required`, `upstream_unavailable`, `downloader_unavailable` |
| POST | `/api/download/confirm` | `{cardId: string}` | 202 `Download`, or 200 for a previously accepted submission | `invalid_request`, `setup_required`, `not_found`, `confirmation_expired`, `upstream_unavailable`, `downloader_unavailable` |
| GET | `/api/downloads` | None | 200 `Download[]` | `internal_error` |
| GET | `/api/img` | Query `path` with a TMDB image path | 200 image bytes with the image media type | `invalid_request`, `not_found`, `upstream_unavailable` |
| GET | `/api/health` | None | 200 `{status: "ok", setupRequired: boolean}` | `method_not_allowed` for unsupported methods |

### Errors

Every API error has an `error` object with string `code` and `message`. The `confirm_required` code also includes a structured `details` object. The UI localizes by code and uses its generic localized message for unknown errors.

| HTTP status | Error codes |
| --- | --- |
| 400 | `invalid_request` |
| 404 | `not_found` |
| 405 | `method_not_allowed` |
| 409 | `setup_required`, `no_candidates`, `confirm_required`, `confirmation_expired` |
| 500 | `internal_error` |
| 502 | `upstream_unavailable`, `downloader_unavailable` |

```json
{"error":{"code":"invalid_request","message":"Enter a search query."}}
```

### Configuration

`SettingsUpdate` contains `port` (integer 1–65535), `downloader` (a `DownloaderInput`), `libraryDir` (absolute path on the NAS), `language` (`zh` or `en`), and `linkMethod` (`hardlink` or `copy`). Optional `mteamApiKey` and `tmdbApiKey` set the respective key when supplied. `DownloaderInput` contains `type` (`qbittorrent` or `transmission`), `host` (HTTP or HTTPS base URL, including port when needed), `username`, and optional `password`. Omitting a credential when saving preserves its saved value or the first-launch default. An explicit empty password clears it. API keys must contain a value when supplied.

`ConfigState` has `setupRequired` and `settings`. On first launch it returns the effective settings, including any environment overrides. Defaults include port 3000, downloader `qbittorrent` at `http://qbittorrent:8080` with username `admin`, link method `hardlink`, and the built-in API keys for wizard prefill. The downloader password is omitted. After setup, the response also omits the API keys. `PUT` writes `data/config.json` and reports whether restarting is needed to apply the port change. Environment settings continue to take precedence.

#### GET `/api/config` — 200

```json
{
  "setupRequired": false,
  "settings": {
    "port": 3000,
    "downloader": {"type": "qbittorrent", "host": "http://nas.local:8080", "username": "media"},
    "libraryDir": "/volume1/media",
    "language": "zh",
    "linkMethod": "hardlink"
  }
}
```

#### PUT `/api/config` — 200

```json
{
  "setupRequired": false,
  "requiresRestart": true,
  "settings": {
    "port": 3001,
    "downloader": {"type": "transmission", "host": "http://nas.local:9091", "username": "media"},
    "libraryDir": "/volume1/media",
    "language": "en",
    "linkMethod": "copy"
  }
}
```

#### POST `/api/config/test-downloader` — 200

Tests the submitted connection without saving it. An omitted password reuses the saved one when the type, host, and username match. An explicit empty password tests with an empty password.

```json
{"connected":true}
```

### Discovery, search, and detail

`TMDBCard` contains a stable `cardId` of the form `movie:550` or `tv:1399`, `tmdbType`, `tmdbId`, `title`, `year` (integer or null), and `posterPath` (TMDB path or null). The image URL is `/api/img?path=` with the path URL-encoded. The title follows the TMDB language fallback in AGENTS.md §5. The UI displays one poster, the localized title, and the year.

`SearchResult` contains `tmdbCard` and `candidates`. A candidate summary carries `id`, `name`, `smallDescr`, `size` (a decimal byte string), `category`, `labelsNew` (string array), and `status` with integer `seeders`, `leechers`, `timesCompleted` and string `discount`, `discountEndTime`, `status`. These names follow M-Team. The server groups by IMDb ID, uses fuzzy title grouping when that ID is missing, and deduplicates cards by TMDB type and ID.

#### GET `/api/discover?max=6` — 200

`max` defaults to 12, with positive integers clamped to 6–20. The server randomly samples distinct cards from a snapshot of the recent or hot M-Team feed. The snapshot persists across restarts and refreshes in the background every 30 minutes by default. A cold request can wait for the initial fetch. If a refresh fails, the last successful snapshot remains available, so results can be older than the refresh interval. When fewer titles resolve, the response can contain fewer cards. The example shows a single resolved title.

```json
[
  {
    "cardId": "movie:550", "tmdbType": "movie", "tmdbId": 550,
    "title": "搏击俱乐部", "year": 1999, "posterPath": "/example-poster.jpg"
  }
]
```

#### POST `/api/search` — 200

Send `{"q":"Fight Club"}`. The server trims whitespace and requires a nonempty query. An empty result is `[]`.

M-Team candidate searches remain live in search and card detail. The server caches TMDB detail metadata for seven days and can serve older metadata while a refresh runs or when TMDB is unavailable.

```json
[
  {
    "tmdbCard": {
      "cardId": "movie:550", "tmdbType": "movie", "tmdbId": 550,
      "title": "搏击俱乐部", "year": 1999, "posterPath": "/example-poster.jpg"
    },
    "candidates": [
      {
        "id": "10001", "name": "Fight Club 1999 2160p", "smallDescr": "电影",
        "size": "42949672960", "category": "402", "labelsNew": ["4k"],
        "status": {
          "seeders": 27, "leechers": 5, "timesCompleted": 142,
          "discount": "__2X_FREE__", "discountEndTime": "2026-12-11 00:00:00",
          "status": "NORMAL"
        }
      }
    ]
  }
]
```

#### GET `/api/card/movie/550` — 200

`CardDetail` adds a string `synopsis` and a boolean `downloadAvailable` to the search result shape. A missing synopsis is an empty string. The Download action submits `tmdbCard.cardId`. The server resolves current candidates so direct detail page visits work.

```json
{
  "tmdbCard": {
    "cardId": "movie:550", "tmdbType": "movie", "tmdbId": 550,
    "title": "搏击俱乐部", "year": 1999, "posterPath": "/example-poster.jpg"
  },
  "synopsis": "两个人结识后，成立了一个地下搏击俱乐部。",
  "candidates": [],
  "downloadAvailable": false
}
```

### Downloads

`Download` fields are `id` (a stable string), `cardId`, `title`, `torrentName` (the chosen raw name), `progress` (percentage from 0 to 100), `status`, `linkMethod`, `createdAt`, `updatedAt`, and `error`. Timestamps use RFC 3339. The status is one of `queued`, `downloading`, `organizing`, `completed`, or `failed`. The archive method is `hardlink`, `copy`, or null until known. If any file required copying, report `copy`. The `error` value is null or an object with `code` and `message` explaining a failed job. Download job error codes are `download_failed` and `organize_failed`.

#### POST `/api/download` — 202

Send `{"cardId":"movie:550"}`. The server selects a torrent by AGENTS.md §6 and submits it to the configured downloader if allowed.

```json
{
  "id": "download-1", "cardId": "movie:550", "title": "搏击俱乐部",
  "torrentName": "Fight Club 1999 2160p", "progress": 0, "status": "queued",
  "linkMethod": null, "createdAt": "2026-12-10T07:00:00Z",
  "updatedAt": "2026-12-10T07:00:00Z", "error": null
}
```

For a metered torrent that hits the red line, the server returns HTTP 409 and waits for confirmation. `uploaded`, `downloaded`, and `expectedSize` are decimal byte strings. `projectedRatio` is `(downloaded + expectedSize) / uploaded` or null when `uploaded` is zero, which also requires confirmation. The UI uses the server's decision.

```json
{
  "error": {
    "code": "confirm_required",
    "message": "This download needs your confirmation.",
    "details": {
      "cardId": "movie:550",
      "quota": {
        "uploaded": "100000000000", "downloaded": "80000000000",
        "expectedSize": "40000000000", "projectedRatio": 1.2
      }
    }
  }
}
```

#### POST `/api/download/confirm` — 202

Send the `cardId` from the confirmation response. The server submits the quoted torrent. If the quote has expired or its candidate is no longer available, return `confirmation_expired` so the user can request a fresh quote.

```json
{
  "id": "download-2", "cardId": "movie:550", "title": "搏击俱乐部",
  "torrentName": "Fight Club 1999 2160p", "progress": 0, "status": "queued",
  "linkMethod": null, "createdAt": "2026-12-10T07:01:00Z",
  "updatedAt": "2026-12-10T07:01:00Z", "error": null
}
```

#### GET `/api/downloads` — 200

Returns current jobs and history, newest first. An empty list is `[]`.

```json
[
  {
    "id": "download-2", "cardId": "movie:550", "title": "搏击俱乐部",
    "torrentName": "Fight Club 1999 2160p", "progress": 100, "status": "completed",
    "linkMethod": "hardlink", "createdAt": "2026-12-10T07:01:00Z",
    "updatedAt": "2026-12-10T07:15:00Z", "error": null
  }
]
```

### Images and health

#### GET `/api/img?path=%2Fexample-poster.jpg`

HTTP 200 returns the image bytes with an image media type such as `image/jpeg`. The server accepts a TMDB image path, validates it before requesting the image, and caches it under `data/imgcache/` with TTL cleanup. A missing image returns HTTP 404 with this JSON body.

```json
{"error":{"code":"not_found","message":"Image not found."}}
```

#### GET `/api/health` — 200

`setupRequired` reflects the presence of the config file. Health checks the running HTTP service.

```json
{"status":"ok","setupRequired":true}
```

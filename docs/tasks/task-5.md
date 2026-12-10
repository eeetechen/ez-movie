# Task 5 — TMDB/discover caching, compose-first defaults, downloader-aware settings UI, env config

Read `AGENTS.md` first, then this file. All facts below were verified against the current `main` (commit `ab1a753`). When memory conflicts with this file, this file wins. Do not re-derive facts from memory: open the named files and confirm before changing them.

## Goal

The deployed app on a real NAS responds slowly because every home-page request re-fetches M-Team + TMDB live. Make the home fast via caching and background prefetch, make docker-compose the zero-config happy path, make the settings UI stop showing stale credentials when the user switches downloader type, and make every backend setting overridable via container env vars. Publish sanitized compose examples.

## Verified current behavior (facts, not assumptions)

- Home discover endpoint: `internal/server/catalog_http.go` → `(*server).discover` calls `s.currentMedia().findCards(r.Context(), "", limit)` on every request. `findCards` lives in `internal/server/catalog.go` and hits M-Team's torrent list plus TMDB resolution each time. `card` similarly calls `cardDetail`. There is no cache anywhere.
- Config: `internal/config/config.go` — `Config{Port, Downloader{Type,Host,Username,Password}, LibraryDir, Language, LinkMethod, Sites, TMDBKey}`, loaded from `config.json` under the data dir. The only env var read today is `EZ_MOVIE_DATA_DIR` (in `main.go`). Nothing else reads `os.Getenv`.
- Frontend downloader form: `frontend/src/components/DownloaderFields.vue` (163 lines, props: type/username/etc., emits `update:*`). It is used by both `SetupWizard.vue` and `views/SettingsView.vue`. Today, switching the type select from qbittorrent to transmission leaves host/username/password untouched, so the form shows `qbittorrent:8080` under a transmission label.
- Compose downloaders (real deployment on a NAS, for reference only — do not hardcode this user's LAN into public docs): qBittorrent at service name `qbittorrent` port 8080 (admin/ezmovie2026), Transmission at service name `transmission` port 9091 (no auth). linuxserver images use PUID/PGID/TZ env vars.
- qBittorrent 5.x API compatibility fixes are already in `internal/downloader/qbittorrent.go` and covered by tests: login returns 204 with empty body (also accept legacy 200+"Ok."), `torrents/add` returns 204 on success, duplicate add returns 409 with body "Conflict" and must be treated as success. **Do not regress these.** Run the existing downloader tests after touching anything in that path.
- `internal/server/images.go` proxies TMDB images without caching.
- Repo has a root `docker-compose.yml` (ez-movie only, no downloaders) and a README with a NAS deployment section that embeds a full compose example.

## Work items

### 1. TMDB caching + discover prefetch (backend)

Build a disk-backed cache under the data dir (e.g. `<data>/cache/`), simple JSON files, no new dependencies:

- **TMDB detail cache**: `cardDetail`/`resolve` results keyed by `movie:<id>`/`tv:<id>`. TMDB metadata is effectively immutable for our purposes — cache with a long TTL (e.g. 7 days) and serve from cache without re-fetching when fresh. A stale entry may be refreshed in the background while serving stale data (serve-first), never blocking the response on an upstream fetch when a cached copy exists.
- **Discover cache**: the home endpoint must not call M-Team/TMDB synchronously on the hot path. Background goroutine started at server boot refreshes a discover snapshot on an interval (default 30 minutes, env-tunable) and on first boot; `GET /api/discover` serves the snapshot. If the very first boot has no snapshot yet, do one synchronous fetch but persist it — subsequent requests are instant. Cache the snapshot to disk so a container restart serves immediately from disk.
- Cache files must be safe under concurrent access (single-flight or mutex per key; `go test -race` must stay green).
- M-Team search results (`findCards` with a query) stay live — only TMDB lookups inside them get cached.
- Optional, cheap: cache proxied TMDB images on disk with a content-hash filename and far-future Cache-Control. Do it only if it stays under ~50 lines; otherwise skip and note it.

### 2. Compose-first downloader defaults

When ez-movie runs with no saved config (first launch inside the bundled compose), the default downloader settings must work out of the box:

- Default type qbittorrent, default host `http://qbittorrent:8080`, default username `admin`, default password pick ONE documented default (e.g. `ezmovie2026`) and use that same value consistently everywhere: backend defaults in `internal/config/defaults.go`-adjacent code, the compose example's qBittorrent service, and the frontend auto-fill below.
- Transmission defaults: host `http://transmission:9091`, no username/password (Transmission's linuxserver image works without RPC auth by default — verify the image docs claim before relying on it, and state in README how to enable auth if the user turns it on).
- These are only *defaults*: a saved `config.json` or an env override always wins.

### 3. Settings UI: switch type → switch defaults

In `DownloaderFields.vue` (scoped exception: you may edit this one component plus `i18n.ts` strings for it — list every frontend file you touch in PLAN.md):

- When the user changes the downloader type select, auto-fill host/username/password with that type's defaults, **unless** the current field values were customized (i.e. overwrite only when the current value equals the *other* type's default or is empty). This fixes "switch qb→trans still shows qbittorrent:8080".
- Apply the same defaults in the wizard first-launch flow so compose users see a pre-filled, already-working form.
- Rebuild `frontend/` and re-embed dist (the acceptance build does this anyway).

### 4. Env-var configuration

All backend settings must be readable from env with `EZ_MOVIE_` prefix, taking precedence over file config (except where noted), so the app is fully 12-factor configurable in containers. At minimum:

- `EZ_MOVIE_PORT`, `EZ_MOVIE_LIBRARY_DIR`, `EZ_MOVIE_LINK_METHOD`, `EZ_MOVIE_LANGUAGE`, `EZ_MOVIE_TMDB_API_KEY`, `EZ_MOVIE_MTEAM_API_KEY`
- `EZ_MOVIE_DOWNLOADER_TYPE`, `EZ_MOVIE_DOWNLOADER_HOST`, `EZ_MOVIE_DOWNLOADER_USERNAME`, `EZ_MOVIE_DOWNLOADER_PASSWORD`
- `EZ_MOVIE_DISCOVER_INTERVAL` (prefetch interval, e.g. `30m`, parsed with `time.ParseDuration`)
- Document each one in README. Env overrides apply at load time; do not build a second config system — extend `config.Load` cleanly. A test must prove precedence: file value + env value → env wins; unset env → file value used.

### 5. Public compose examples (sanitized)

- Rewrite root `docker-compose.yml` into the recommended full stack: ez-movie + qBittorrent + Transmission (linuxserver images, PUID/PGID/TZ, shared `/downloads` and `/library` volumes, all ez-movie env vars shown with sensible values), mirroring the working NAS deployment but with **no private data**: no real API keys (`your-mteam-api-key`), no LAN IPs, no personal passwords beyond the one documented default downloader password.
- In README, provide two variants: (a) the bundled all-in-one compose (downloaders alongside ez-movie, container-DNS hosts `qbittorrent:8080` / `transmission:9091`); (b) a commented template for connecting to an **external** downloader already running elsewhere (host `http://192.168.x.x:8080` style, env override lines ready to uncomment). Also update the Docker Hub description if the repo publishes one from README (do not invent a hub account flow; if only README exists, README is enough).
- Port note to preserve: qBittorrent's listen port must avoid 6881 (PT-tracker blacklisted); use 51881 in the example.

## Boundaries (do not)

- No new Go dependencies (no redis, no cache libraries — plain files + sync).
- Do not regress the qBittorrent 5.x compatibility behaviors listed above; `internal/downloader` tests must pass unmodified.
- No delete/remove calls on downloaders, ever.
- Frontend scope limited to `DownloaderFields.vue` + `i18n.ts` entries (and wizard wiring if needed); list every touched frontend file in PLAN.md.
- Never write real API keys, LAN IPs, or this user's NAS details into committed files — the README's existing deployment section must be scrubbed of private keys/IPs too (replace with placeholders).
- Keep the REST API contract (`docs/api-contract.md`) unchanged in semantics; if you add cache-related behavior, document response staleness expectations there.

## Acceptance (run all, paste output into PLAN.md Round 5 section)

1. `go vet ./... && go test ./... && go test -race -count=1 ./...`
2. `cd frontend && npm run build` then `go build -o /tmp/ezmovie .` — binary serves the rebuilt SPA.
3. A new Go test proving: second discover call within the interval performs zero upstream HTTP calls (fixture downloader/media stub), and env-var precedence works.
4. Demonstrate the cache on disk: run the binary against a stub upstream, kill it, restart, and show an instant discover response before any upstream is contacted.
5. `docker compose -f docker-compose.yml config` parses clean.
6. PLAN.md: tick the task, list touched frontend files, paste test output.

## Report

Final message: what was cached and where on disk, the chosen default credentials wording, env var list, files touched (esp. frontend), test transcript summary, and any known remaining slowness paths.

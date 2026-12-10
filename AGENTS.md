# ez-movie — Working Contract (AGENTS.md)

This file is the single authoritative context for every Codex round in this repo. At the start of each round, read this file first, then `PLAN.md` and the current task file under `docs/tasks/`. When memory conflicts with this file, this file wins.

## 0. Role and discipline

- You are the implementer of this project. The current mainline task is described by a numbered file under `docs/tasks/`. When done, tick it off in `PLAN.md` with a one-line status note.
- Division of labor: **gpt-6.2-sol owns the Go backend, architecture, contracts, and integration. gemini-4-neon owns only the `frontend/` directory.** gemini-4-neon must not touch any Go file, the backend semantics of `docs/api-contract.md`, or this AGENTS.md; it may only modify `frontend/` and the frontend-notes section of `docs/frontend-task.md`.
- Every "fact" (API shapes, field names, weight coefficients, ports) is defined below. Do not rewrite facts from your own memory. If something is uncertain, record it as an open question and report it back to the mainline.
- Code style: simple and direct first. No show-off abstractions. Every package must serve a real purpose. No reserved empty interfaces for "future extension".
- Every round must end with the acceptance commands in §9 actually run, with output pasted into `PLAN.md`.

## 1. Product identity

Product name: **ez-movie** — a Go backend plus an embedded web frontend, shipped as a **single binary** for NAS home servers.

Target users are **complete novices with zero PT/NAS experience**: the app works on first launch with at most one 3–5 step setup wizard; the UI never shows PT jargon; advanced concepts (seeding, ratio) are handled automatically by the app.

Definition of done = it actually runs + a novice can use it. Not lines of code, not architectural elegance.

## 2. Directory layout (fixed)

```
nas/
├── main.go                  # entry: load config, start HTTP server, serve embedded dist/
├── internal/
│   ├── config/              # config load/save: data/config.json; missing file = zero-config mode
│   ├── mteam/               # M-Team API client
│   ├── tmdb/                # TMDB client + image proxy
│   ├── downloader/          # downloader interface + transmission.go + qbittorrent.go
│   ├── library/             # organizer: classify → hardlink/copy → rename
│   └── server/              # HTTP handlers (REST/JSON), download polling and organizing
├── frontend/                # frontend source (gemini-4-neon owns this; Vue3+Vite+TS, no UI framework)
├── dist/                    # frontend build output, embedded via go:embed
├── data/                    # runtime data (config.json, image cache, organize log) — not committed
└── docs/
    ├── api-contract.md      # backend REST contract (gpt-6.2-sol maintains; frontend implements against it)
    ├── frontend-task.md     # frontend requirements + i18n dictionaries (gpt-6.2-sol drafts; neon may add frontend notes)
    └── tasks/              # per-round task files (task-0.md, task-1.md, ...)
```

## 3. End-to-end data flows (requirement semantics)

Search flow:

```
user submits keyword → POST /api/search {q}
  → mteam search (keyword, movie+TV categories) → candidate torrents
  → group candidates by IMDb id (regex tt\d+ from the torrent's imdb field); when missing, fall back to fuzzy title grouping
  → per group: TMDB find-by-imdb → movie/tv detail (zh-CN)
  → respond with deduplicated card array: {tmdbCard, candidates: [torrents...]}
```

Discover flow (home page): `GET /api/discover` returns 6–20 random TMDB cards (random sample from M-Team recent/hot torrents → TMDB details), no duplicates on screen, count adapts to viewport.

Download flow:

```
POST /api/download {cardId}
  → backend selects the torrent per §6
  → if not free: read /api/member/profile (uploaded/downloaded); if (downloaded + thisSize) / uploaded >= 1 → return a confirm_required error carrying the quota data (frontend shows a dialog)
  → after user confirmation: POST /api/download/confirm
  → fetch .torrent from M-Team → submit to transmission/qbittorrent
  → backend polls that torrent's status → on completion run library.Organize (§7)
  → the torrent stays in the downloader for seeding; it is never removed by the organizer
```

## 4. M-Team API facts (live-verified 2026-12-10; do not rewrite from memory)

- Base URL `https://api.m-team.cc/api/` (fallback host `api.m-team.io`, retry once when the primary fails).
- All requests are POST with a JSON body and these headers: `x-api-key: <KEY>`, `Content-Type: application/json`, and a **browser User-Agent is mandatory** (without it you get a 302 → 405 block).
- Search: `POST /api/torrent/search` body `{"mode":"normal","pageNumber":1,"pageSize":N,"keyword":"..."}`; optional `"categories":["401",...]`.
- Torrent detail: `POST /api/torrent/detail` body `{"id":"<id>"}`. **Live finding (2026-12-10): this endpoint returns API code 1 (`參數錯誤`) for known IDs — do not rely on it; build card detail from M-Team search + TMDB instead.**
- Torrent object key fields (**all numerics are strings — parse with strconv**):
  - `name`, `smallDescr`, `size` (bytes, string), `id`, `category`, `labelsNew` (e.g. `["4k"]`)
  - `imdb`: `https://www.imdb.com/title/tt0137523/`; `douban`: `https://movie.douban.com/subject/1292000/` (may be empty)
  - `status.seeders`, `status.leechers`, `status.timesCompleted`, `status.discount` (`"FREE"`, `"__2X__"`, ...), `status.discountEndTime`
  - `status.status == "NORMAL"` means healthy
- Verified categories: 401 movies 720p, 402 movies 1080p+, 403 TV 720p, 404 TV 1080p+, 405 Asian drama, 419 western movies, 439 western remux. For search use movies `["401","402","419","439"]` and TV `["403","404","405"]`; do not over-engineer the category dictionary.
- .torrent download: `POST /api/torrent/download` body `{"id":"<id>"}` first, then the query form `?id=`. **Live finding (2026-12-10): both direct forms returned API code 1.** The verified working route is the signed-URL fallback: form-encoded `POST /api/torrent/genDlToken` (body `id=<id>`, `Content-Type: application/x-www-form-urlencoded`) returns a signed HTTPS URL; GET it with the browser UA (no API key on that request) following at most 3 redirects, accepting only the M-Team hosts or a `*.halomt.com` HTTPS redirect target. The client keeps the direct forms first; keep that order and the URL validation.
- User quota: `POST /api/member/profile` body `{}` → `member.downloaded`, `member.uploaded` (bytes, strings). **Live shape: quota counters appear under `data.memberCount`; accept both `data.member` and `data.memberCount`.** **1:1 red-line rule**: `(member.downloaded + expectedSize) / member.uploaded >= 1` means the line is hit (uploaded == 0 also counts as hit).
- Built-in default API key: `d018e137-a871-4185-884a-7b30c4d7f513` (pre-filled in the wizard; user may change it).
- A captured real response sample lives at `research/mteam-search-sample.json` (repo root `research/`).

## 5. TMDB facts

- Base `https://api.themoviedb.org/3`; key `5af1f06f49782f4b92e6c58f350cdc4a` (verified working).
- `GET /find/{imdb_id}?external_source=imdb_id`; `GET /movie/{id}`; `GET /tv/{id}`; `GET /search/movie|tv?query=`.
- Language: `zh-CN` first, fall back `zh` → `en-US` → `original_title`.
- Images go through the backend proxy `GET /api/img?path=<tmdb path>` with server-side cache in `data/imgcache/` (TTL cleanup). **A card = poster + localized title + year, one poster per card; never stack resolution/format badges on cards.**

## 6. Torrent selection rules (backend-enforced; the frontend exposes a single Download button)

1. Drop candidates with `status.seeders == 0` or `status.status != "NORMAL"`.
2. Free = `status.discount == "FREE"` (including `__2X_FREE__` variants); everything else is metered.
3. Tier: 4K (name/labelsNew contains `2160p`/`4k`/`UHD`) > 1080p (`1080p`/`1080i`) > others. **Compare only within the same tier.**
4. In-tier score (metered resources only): `score = 0.6 × norm_size + 0.4 × norm_seeders`; `norm_size = (max−size)/(max−min)` (smaller scores higher); `norm_seeders = (s−min)/(max−min)` (more scores higher). When a tier holds a single candidate, each term counts as full score.
5. **Free beats everything**: within a tier a free candidate wins outright (among frees, take the one with the most seeders; no further scoring). If no 4K exists, fall back to 1080p, then to others.
6. Free resources consume no quota — skip the red-line check; metered ones are checked per §4.

## 7. Library organization rules

- On completion, classify by TMDB type: movies → `<libraryDir>/Movies/<Title> (Year)/`; TV → `<libraryDir>/TV/<Title> (Year)/Season NN/`.
- Rename archived files to the canonical resource name (movie: `Title (Year) [resolution].mkv`; episode: `Title S01E01 [resolution].mkv`). Junk files inside the download folder (nfo/jpg/txt) are not moved.
- **Hardlink first**: `os.Link` each file; on error (cross-volume EXDEV etc.) fall back to `io.Copy` (progress logged). Record which method each run used; expose it in the UI ("hardlink" / "copy").
- **The torrent in the downloader is never deleted**: Transmission and qBittorrent both keep seeding (qB seeds by default; Transmission gets no ratio limit). Organizing only links/copies; it never touches the download directory.
- A user-facing global toggle chooses hardlink vs copy (default: hardlink).

## 8. Config and setup wizard

- First launch (no `data/config.json`) enters zero-config mode: the frontend shows a setup wizard (3–5 steps: welcome → downloader, default qBittorrent with a test-connection button → media library directory → done).
- The M-Team API key and TMDB key are pre-filled in the wizard with the §4/§5 defaults; the user may change them.
- `config.json` stores: port (default 3000), downloader type and connection (qB: host/user/pass; tr: host/user/pass), `libraryDir`, language (zh/en).
- Config lives under `data/` and is editable any time from the settings page; changes apply without restart when simple, otherwise prompt for restart.

## 9. Per-round acceptance (mandatory, recorded)

```
cd /Users/apple/Documents/codex/ez-movie
go vet ./... && go test ./... && go build -o /tmp/ezmovie .
start /tmp/ezmovie → curl the home page (200) → smoke-test core endpoints (/api/search, /api/discover with the real key)
```

- Paste the command outputs into the round's section in `PLAN.md`. "It runs" requires curl evidence.
- Binary target: < 30 MB (no extreme size golf).

## 10. Frontend subcontracting protocol (gpt-6.2-sol → gemini-4-neon)

When the mainline (gpt-6.2-sol) needs frontend work:

1. First finalize `docs/api-contract.md` and `docs/frontend-task.md` (including the full zh/en i18n dictionaries).
2. Then launch a gemini-4-neon round (non-interactive `codex exec`, cwd = repo root); the prompt points at those two docs and instructs it to **only modify `frontend/`**.
3. After neon finishes, the mainline integrates: build frontend → `dist/` → embed into the Go binary → contract-driven joint debugging → fix bugs.
4. Frontend stack is fixed: Vue 3 + Vite + TypeScript + hand-written CSS; **UI component libraries (element-plus/naive-ui/etc.) and jQuery are forbidden.**
5. i18n: a self-built zh/en dictionary in a single file `frontend/src/i18n.ts`; default language from the browser, switchable and persisted.

## 11. Prohibitions

- Never rename the M-Team/TMDB/downloader fact fields (§4/§5).
- Never expose the torrent-selection rules as user configuration (rules are fixed; one button only).
- Never surface PT jargon in the UI beyond raw torrent names (seeding/ratio are phrased as friendly "keep your account healthy" copy).
- No empty interfaces or dead code for "future extension".
- No ORM/database; state lives in memory + JSON files.
- Neon rounds never touch Go files.

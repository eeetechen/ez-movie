# Task 1 — Backend core: M-Team + TMDB clients, search/discover/card/img endpoints (gpt-6.2-sol)

Round 1 of 5. You are the mainline engineer. Re-read `AGENTS.md` (especially §4 M-Team facts, §5 TMDB facts, §6 selection rules, §9 acceptance) and `docs/api-contract.md` — the contract is now frozen and every handler must match it exactly. Then execute this checklist.

## Goal

Make the server actually resolve media: live M-Team search → TMDB enrichment → deduplicated cards, plus the image proxy and config endpoints. By the end of this round the API contract's read paths are fully real (download submission stays Round 3).

## Checklist

1. **`internal/mteam/client.go`** — `Client` with `Search(keyword string, categories []string, page int)`, `Detail(id string)`, `DownloadTorrent(id string) ([]byte, error)`, and `MemberProfile()`. Requirements:
   - Every request sends `x-api-key`, `Content-Type: application/json`, and the browser User-Agent from §4 — no exceptions.
   - Primary host `api.m-team.cc`; on transport error retry once against `api.m-team.io`.
   - Non-zero API `code` maps to a typed error the server surfaces as `upstream_unavailable` (502).
   - Unit-test the error mapping with httptest servers; no live calls in tests.
2. **`internal/tmdb/client.go`** — `FindByIMDb(imdbID)`, `MovieDetail(id)`, `TVDetail(id)`, `GetImage(path)`. Language fallback chain per §5: `zh-CN` → `zh` → `en-US` → original title (fallback only when the title is empty). Unit-test the fallback chain with httptest.
3. **`internal/server/`** — implement per contract:
   - `GET/PUT /api/config` and `POST /api/config/test-downloader` (this round: a login-only ping — qBittorrent `POST /api/v2/auth/login` then `GET /api/v2/app/version`; Transmission RPC `session-get` with the 401/session-id retry dance). Full downloader ops stay Round 3.
   - `GET /api/discover?max=` — random sample from M-Team recent/hot torrents (categories from §4), resolve each via TMDB, dedupe by cardId, clamp 6–20 (default 12). Randomness: shuffle the sample pool; do NOT just take the first N every time.
   - `POST /api/search` — per §3 search flow: search movies + TV categories, group by IMDb id (regex `tt\d+`; fuzzy title grouping as fallback), resolve one TMDB card per group, return `SearchResult[]`.
   - `GET /api/card/{tmdbType}/{tmdbId}` — re-resolve live candidates for the title so direct visits work; `downloadAvailable` is true when §6 selection finds a winner.
   - `GET /api/img?path=` — validate the path, fetch via TMDB client, cache under `data/imgcache/` keyed by path hash, TTL cleanup on access (best-effort). Correct `Content-Type` from bytes.
   - `GET /api/downloads` — returns `[]` this round (job store arrives with Round 3).
   - `POST /api/download` + `/api/download/confirm` — this round they validate input and return real errors (`setup_required` when config is missing, `not_found` for unknown cards, `no_candidates` when §6 finds nothing). No submission yet.
4. **`internal/server/select.go`** — pure function `SelectTorrent(candidates []mteam.Torrent) *mteam.Torrent` implementing §6 exactly: drop seeders==0 / non-NORMAL; tier 4K > 1080p > rest (name + labelsNew, case-insensitive `2160p`/`4k`/`uhd`, `1080p`/`1080i`); free (`discount` `FREE` or `__2X_FREE__`) beats metered within a tier (most seeders among frees); metered scored `0.6*norm_size + 0.4*norm_seeders`, single-candidate tier = full score; fall back tier by tier. **Exhaustive unit tests**: tier detection, free preference, scoring math, single candidate, all-excluded returns nil.
5. **In-memory caches** — TMDB detail cache (title/poster/synopsis keyed by type+id, short TTL is fine) and a per-search candidate store so `/api/download` can later quote the exact torrent for a cardId. Keep it simple: `map` + mutex in server state.
6. **Acceptance (§9, live, with the real built-in key)**:
   - `go vet ./... && go test ./... && go build -o /tmp/ezmovie .`
   - Run the binary; `curl -X POST /api/search -d '{"q":"Fight Club"}'` → expect ≥1 card whose title contains `搏击俱乐部` (zh) and candidates grouped (dedup — Fight Club has 419/439 duplicates).
   - `curl '/api/discover?max=8'` twice → two different random sets (or at least distinct cardIds within each), each ≤8 cards.
   - `curl /api/card/movie/550` → synopsis non-empty, `downloadAvailable` true.
   - `curl '/api/img?path=<a real poster path from a card>''` -o file` → bytes > 10 KB with an image `Content-Type`.
   - Paste all outputs into the Round 1 section of `PLAN.md`.

## Boundaries (do not)

- No frontend code. No downloader torrent-add/poll/remove (Round 3). No library organizer (Round 3).
- Do not implement `/api/download` submission yet — only its validation/error paths.
- Do not add a database, ORM, or config library.
- Do not modify `docs/api-contract.md` semantics; if you believe the contract needs a fix, note it as an open question in PLAN.md instead.

## Report

Final message: completed items, live smoke output summary (cards found, zh titles verified, image size), open questions.

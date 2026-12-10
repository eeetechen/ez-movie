# Task 0 — Architecture design and project scaffold (gpt-6.2-sol)

Your model for this round is `codex/gpt-6.2-sol` with reasoning effort high. You are the mainline engineer of this repo (/Users/apple/Documents/codex/ez-movie). **Before doing anything, read `AGENTS.md` at the repo root** — it is the working contract and the source of all facts. This task file is only the checklist for this round.

## Goal

Deliver: the Go project scaffold, the API contract document, the frontend task document, and test seed data. This lays the foundation for later rounds (backend core, frontend, integration). This round does not aim for feature completeness, but **every item below must be real — no placeholder empty functions**.

## Checklist

1. **PLAN.md**: create `PLAN.md` with the stage list (0 architecture → 1 backend core → 2 frontend → 3 download pipeline → 4 i18n/home polish → 5 final acceptance), one line per stage: goal + acceptance method. Register this task (0) as the first entry; tick it off at round end with evidence.
2. **Go module**: `go mod init ezmovie`. Go 1.27 is already installed (verify with `go version`).
3. **Directory skeleton**: per AGENTS.md §2 create `internal/{config,mteam,tmdb,downloader,library,server}`, `docs/tasks/` (already exists — this file lives there), and `data/` (add a .gitignore for it). `main.go` must compile and run a minimal version: load config (defaults when missing), start an HTTP server (default port 3000), serve an embedded placeholder `dist/` (provide a placeholder `dist/index.html` so `//go:embed all:dist` compiles).
4. **API contract**: write `docs/api-contract.md` with the full endpoint table (method / path / request / response JSON shape / error shape). At minimum:
   - `GET /api/config`, `PUT /api/config`
   - `GET /api/discover` (home random cards; `max` param, default 12, capped at 20)
   - `POST /api/search {q}` (returns the card array: tmdbCard + candidate torrent summaries)
   - `GET /api/card/{tmdbType}/{tmdbId}` (detail page: synopsis + candidates + what the Download button needs)
   - `POST /api/download {cardId}` (may return a `confirm_required` error carrying quota data)
   - `POST /api/download/confirm {cardId}` (retry after the red-line confirmation)
   - `GET /api/downloads` (in-progress/history: progress, status, chosen torrent name, link method)
   - `GET /api/img?path=` (TMDB image proxy)
   - `GET /api/health`
   Every endpoint gets an example response JSON. The error envelope is uniform: `{error:{code,message}}`.
5. **Frontend task doc**: write `docs/frontend-task.md`: page structure (home: search box + random card wall + settings entry at bottom side; search results page; detail page: synopsis + Download button; downloads page; 3–5 step setup wizard), component list, stack constraints (Vue3+Vite+TS, no UI framework, hand-written CSS), the **full zh/en i18n dictionary** (every UI word, each wizard step, buttons, error toasts, the red-line dialog copy), and the acceptance list (`npm run build` output lands in `dist/`, embeddable by Go).
6. **Test seed**: copy `research/mteam-search-sample.json` into `internal/mteam/testdata/sample-search.json` (if missing, write a minimal sample from the §4 field structure). Write a unit test for `mteam.ParseSearchResponse` (string-number parsing: seeders/size/discount), TDD style.
7. **Acceptance**: `go vet ./... && go test ./... && go build -o /tmp/ezmovie .` all green; run `/tmp/ezmovie` and `curl localhost:3000` returns the placeholder index; paste the three command outputs into the task-0 section of `PLAN.md`.

## Boundaries (do not)

- Do not implement the full live M-Team/TMDB HTTP logic this round (next round); but the mteam response types + unit test must be real.
- Do not write any frontend code (no `frontend/` directory this round; it belongs to neon).
- Do not pull in gin/echo frameworks; the standard library `net/http` is enough.
- Do not pull in a config library; the standard library json is enough.

## Report

When done, record it in PLAN.md and end with a final message listing: completed items, acceptance output summary, and open questions if any.

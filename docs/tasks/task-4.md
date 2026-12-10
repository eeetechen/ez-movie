# Task 4 — Final integration, polish, and end-to-end acceptance (gpt-6.2-sol)

Final round. Re-read `AGENTS.md` (updated §4 with live findings), `docs/api-contract.md`, `PLAN.md` (all rounds), and the frontend's `BUILD-NOTES.md`. Then execute this checklist.

## Goal

Ship-quality end-to-end verification of the whole product with the real frontend embedded, plus every requirement from the original brief checked off. This is the round where the app becomes "a novice can actually use it".

## Checklist

1. **Rebuild the frontend** (`cd frontend && npm run build`) so `dist/` is current, then rebuild the Go binary with the embedded assets. The binary must serve the real Vue app (not the Round 0 placeholder).
2. **Full walkthrough against a fixture downloader** (fake qBittorrent like Round 3's): first launch → wizard (4 steps, test-connection passes) → home shows discovery cards → search "Fight Club" → click card → detail with Chinese synopsis → Download → job appears in downloads list → completes → file hardlinked into the library with the canonical name. Verify each step with curl against the API and by asserting on served HTML/JS (the SPA is JS-driven; API-level evidence per step is sufficient). Record the transcript in PLAN.md.
3. **Requirement audit against the original brief** — verify each item, fix any gap found, and add a checklist table to PLAN.md with evidence pointers:
   - Search box on top of home; discovery card wall below (random, 6–20, no duplicates, adapts to viewport).
   - One settings entry at the lower side (sidebar bottom); multi-site config structure exists with M-Team as the sole implemented site.
   - Search results deduplicated as cards; card detail shows synopsis + one Download button.
   - Download selection: seeders==0 excluded, 4K > 1080p, in-tier score 0.6×size + 0.4×seeders, free first.
   - Red-line: non-free download that would hit 1:1 → dialog with the numbers.
   - Organize by type (movie/TV), hardlink first with copy fallback, canonical rename for scraper friendliness.
   - Seeding preserved: never remove torrents from either downloader (verify no delete/remove calls in fixture logs).
   - zh/en everywhere; no hardcoded strings; language switch works and persists.
   - Single binary embeds the frontend (verify `dist` assets are inside the binary: `go list` or serving check).
4. **Robustness pass** (fix what's cheap, note what's not):
   - Timeouts: every outbound HTTP client has a sane timeout; a hung M-Team/TMDB call cannot wedge the server (context per request).
   - Concurrency: two downloads at once (fixture accepts both) — race detector clean.
   - Restart: completed history survives; active jobs resume polling.
   - Error surfaces: with the downloader stopped, the download button path yields `downloader_unavailable` (502) and the UI copy is friendly.
5. **README.md** (repo root, concise, bilingual-ish): what the app is, quick start (run binary → wizard), supported downloaders, library layout example, how to build (`npm run build` in frontend/ then `go build`), and the red-line feature explanation in novice terms.
6. **Final acceptance**:
   - `go vet ./... && go test ./... && go test -race ./... && go build -o /tmp/ezmovie .` all green.
   - Binary size reported (< 30 MB target).
   - Walkthrough transcript + requirement audit table pasted into PLAN.md Round 4 section; mark stage 4 and 5 checkboxes done if justified.

## Boundaries (do not)

- Do not change the frozen API contract semantics; gap fixes are implementation-side only.
- Do not modify `frontend/` source unless a real bug blocks the walkthrough; if you must, note exactly what and why in PLAN.md (the neon round owns that directory normally — you are the integrator and may hotfix, but list every frontend file you touch).
- No new Go dependencies. No delete/remove calls on downloaders, ever.

## Report

Final message: completed walkthrough steps, requirement-audit verdict per item, binary size, any frontend files hotfixed, remaining known issues (empty is a valid answer).

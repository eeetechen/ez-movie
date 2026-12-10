# Task 2 — Frontend implementation (assigned to gemini-4-neon; orchestrated by gpt-6.2-sol)

> This round is executed by **gemini-4-neon** in a separate non-interactive `codex exec` run, cwd = repo root. The launcher (gpt-6.2-sol) reads this file to the neon run via its prompt. The neon run may only modify `frontend/` (plus build output in `dist/`). It must not touch any Go file, `docs/api-contract.md`, `docs/frontend-task.md` sections outside its frontend notes area, or `AGENTS.md`.

## Goal

Implement the complete Vue 3 frontend per `docs/frontend-task.md` and `docs/api-contract.md`: home (search + discovery wall), search results, card detail with Download, downloads list, settings page, and the first-launch setup wizard — zh/en bilingual, novice-friendly, no UI framework.

## Checklist (for the neon run)

1. **Scaffold** `frontend/` with Vite + Vue 3 + TypeScript (plain template, no UI library, no jQuery, no Tailwind). `npm create vite` equivalent by hand is fine. Configure Vite `build.outDir = '../dist'` and `emptyOutDir = true` — the Go binary embeds `../dist`.
2. **Routing** with vue-router: `/`, `/search?q=`, `/card/:tmdbType/:tmdbId`, `/downloads`, `/setup`, `/settings`. SPA history mode; the Go server must serve `index.html` for unknown non-`/api` paths — if the backend does not do this yet, note it in your final report (backend owner will fix; do NOT edit Go files yourself).
3. **i18n** `frontend/src/i18n.ts` with the complete dictionary from `docs/frontend-task.md` verbatim (103 entries, zh/en). Default language from `navigator.language` (`zh*` → zh else en), persisted in localStorage, included in the next config save. Apply `document.documentElement.lang`.
4. **API client** `frontend/src/api.ts` typed against `docs/api-contract.md` shapes: `TMDBCard`, `SearchResult`, `CardDetail`, `Download`, `ConfigState`, `SettingsUpdate`, error envelope `{error:{code,message,details}}`. All fetches same-origin `/api`.
5. **Components** per the frontend-task component table: `AppShell`, `SearchForm`, `MediaCard`/`MediaGrid`/`PosterImage`, `PageState`/`ToastRegion`, `SetupWizard` + step components, `MediaDetail`, `DownloadConfirmDialog`, `DownloadList`/`DownloadRow`, settings form pieces.
6. **Key behaviors**:
   - Home discovery wall requests 6/12/20 cards by viewport width; dedupes by `cardId`; click → detail.
   - Detail page: poster, title/year, synopsis, one Download button; `downloadAvailable=false` disables it with the localized reason. On `confirm_required`, open the dialog with the three byte quantities + projected ratio (or the no-sharing copy when null), focus on Cancel, restore focus to Download on close; Confirm → `POST /api/download/confirm` with the quoted cardId; `confirmation_expired` closes the dialog and lets the user retry.
   - Downloads page polls `/api/downloads` every ~2s while any job is active; localized status names and archive method.
   - Setup wizard shown when `GET /api/config` reports `setupRequired: true` (redirect any route to `/setup`); four steps with values preserved; Test connection uses `POST /api/config/test-downloader` and must pass before finishing; Save does `PUT /api/config`.
   - Settings page edits everything (port, downloader type/host/user/pass with keep-blank semantics, libraryDir, language, linkMethod, both API keys with keep-blank semantics), shows restart notice.
   - Every user-visible string comes from the i18n dictionary. No raw English hardcoded in templates. Byte sizes formatted with locale-aware units (zh: GB/MB in binary units as 常识显示, en: same). Use `Intl.NumberFormat` where sensible.
7. **Build & self-accept** (record outputs in `frontend/BUILD-NOTES.md`):
   - `cd frontend && npm install && npm run build` → exits 0, writes `../dist/index.html` + hashed assets.
   - `npx vue-tsc --noEmit` (or the template's type-check script) passes with zero errors.
   - Smoke with a static server is impossible against the real API — instead verify by reading: every route renders its skeleton when served from `dist/` via any static server, no console errors on load (you may use `node` + a tiny static server and fetch the HTML; full browser verification is the orchestrator's job in Round 4).
   - List any backend contract mismatches you hit in `frontend/BUILD-NOTES.md` under "Open questions".

## Boundaries (hard)

- Only `frontend/**` and `dist/**` may be created/modified. Build notes go in `frontend/BUILD-NOTES.md`.
- No Go edits. No doc edits except `frontend/BUILD-NOTES.md`.
- No UI component libraries, no jQuery, no CSS frameworks (hand-written CSS only), no icon fonts — inline SVG if needed.
- No network calls except same-origin `/api` (and npm registry for install).
- Do not invent API fields; everything comes from `docs/api-contract.md`.

## Report (final message of the neon run)

Completed items, build/type-check outputs, list of files created, open questions / contract mismatches.

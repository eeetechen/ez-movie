# Frontend Build Notes (Task 2 — gemini-4-neon)

## Summary

Implemented the complete Vue 3 + Vite + TypeScript + hand-written CSS frontend under `frontend/`, building into `../dist` for Go `embed.FS` integration.

- Zero UI frameworks, zero CSS frameworks, zero jQuery, zero icon fonts (inline SVGs only).
- Complete 103-entry zh/en dictionary copied verbatim from `docs/frontend-task.md` into `frontend/src/i18n.ts`; all 103 entries are wired and verified.
- All HTTP types and endpoints implemented strictly against `docs/api-contract.md`.

## Build & Type-Check Evidence

Environment: Node `v26.12.1`, npm `11.20.0`.

### 1. Dependency installation (`cd frontend && npm install`)

```
added 51 packages in 15s
```

*(Note: npm 11 displayed a non-fatal warning regarding `esbuild@0.25.12` postinstall script under `allowScripts`; Vite builds cleanly using the prebuilt platform binary.)*

### 2. Type check (`cd frontend && npx vue-tsc --noEmit`)

Exited with code `0` (zero errors).

### 3. Production build (`cd frontend && npm run build`)

```
> ez-movie-frontend@0.1.0 build
> vue-tsc --noEmit && vite build

vite v6.4.6 building for production...
transforming...
✓ 73 modules transformed.
rendering chunks...
computing gzip size...
../dist/index.html                   0.41 kB │ gzip:  0.28 kB
../dist/assets/index-CBGb3WRB.css   19.39 kB │ gzip:  4.38 kB
../dist/assets/index-BhRvnJis.js   157.25 kB │ gzip: 54.22 kB
✓ built in 1.24s
```

### 4. Static SPA smoke verification (`dist/`)

Served `dist/` on a local ephemeral Node HTTP server with SPA fallback and fetched all routes and emitted assets:

```
200 / (407 bytes)
200 /search?q=Fight+Club (407 bytes)
200 /card/movie/550 (407 bytes)
200 /downloads (407 bytes)
200 /setup (407 bytes)
200 /settings (407 bytes)
200 /assets/index-BhRvnJis.js (155554 bytes)
200 /assets/index-CBGb3WRB.css (19388 bytes)
```

### 5. Dictionary & template audit

- Verified `frontend/src/i18n.ts` `messages` object is an exact byte-for-byte match with `docs/frontend-task.md` (103 entries).
- Verified 0 unused i18n keys across `frontend/src/`.
- Verified no hardcoded prose strings in `.vue` templates (only product names `qBittorrent` and `Transmission`, permitted verbatim by `docs/frontend-task.md`).

## Files Created

### Frontend configuration & entry
- `frontend/.gitignore`
- `frontend/package.json`
- `frontend/package-lock.json`
- `frontend/tsconfig.json`
- `frontend/vite.config.ts`
- `frontend/index.html`
- `frontend/BUILD-NOTES.md`

### Core modules (`frontend/src/`)
- `frontend/src/env.d.ts`
- `frontend/src/main.ts`
- `frontend/src/App.vue`
- `frontend/src/router.ts`
- `frontend/src/i18n.ts`
- `frontend/src/api.ts`
- `frontend/src/state.ts`
- `frontend/src/validation.ts`
- `frontend/src/styles.css`

### Components (`frontend/src/components/`)
- `frontend/src/components/AppShell.vue`
- `frontend/src/components/SearchForm.vue`
- `frontend/src/components/PosterImage.vue`
- `frontend/src/components/MediaCard.vue`
- `frontend/src/components/MediaGrid.vue`
- `frontend/src/components/PageState.vue`
- `frontend/src/components/ToastRegion.vue`
- `frontend/src/components/DownloaderFields.vue`
- `frontend/src/components/LibraryFields.vue`
- `frontend/src/components/ServiceKeyFields.vue`
- `frontend/src/components/SetupWizard.vue`
- `frontend/src/components/MediaDetail.vue`
- `frontend/src/components/DownloadConfirmDialog.vue`
- `frontend/src/components/DownloadList.vue`
- `frontend/src/components/DownloadRow.vue`

### Views (`frontend/src/views/`)
- `frontend/src/views/HomeView.vue`
- `frontend/src/views/SearchView.vue`
- `frontend/src/views/CardDetailView.vue`
- `frontend/src/views/DownloadsView.vue`
- `frontend/src/views/SetupView.vue`
- `frontend/src/views/SettingsView.vue`

### Built output (`dist/`)
- `dist/index.html`
- `dist/assets/index-BhRvnJis.js`
- `dist/assets/index-CBGb3WRB.css`

## Open Questions & Backend Contract Notes

1. **Go SPA history-mode fallback needed (`internal/server/server.go`)**:
   - Currently `internal/server/server.go` mounts `mux.Handle("/", http.FileServerFS(assets))`.
   - Because the frontend uses `vue-router` HTML5 history mode (`createWebHistory()`) with `base: '/'`, direct navigation or browser reload on `/search`, `/card/:tmdbType/:tmdbId`, `/downloads`, `/setup`, or `/settings` will return 404 until the Go handler serves `index.html` for unknown non-`/api` paths (while still returning 404 for missing `/assets/*` files if desired, or serving existing files from `assets` and falling back to `index.html`).
2. **Download endpoints currently stubbed in backend**:
   - `POST /api/download`, `POST /api/download/confirm`, and `GET /api/downloads` in `internal/server/server.go` are currently stubbed pending Round 3 backend implementation. All frontend flows (`confirm_required` 409 dialog with `details.quota`, `confirmation_expired`, `no_candidates`, `setup_required`, and 2s active-job polling) are coded strictly to `docs/api-contract.md` and ready for joint debugging once Round 3 lands.
3. **No contract mismatches found** in `/api/config`, `/api/config/test-downloader`, `/api/discover`, `/api/search`, `/api/card/{tmdbType}/{tmdbId}`, or `/api/img`: request/response JSON shapes, strict unknown-field handling (`DisallowUnknownFields`), and validation rules align with `docs/api-contract.md`.

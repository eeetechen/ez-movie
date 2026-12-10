# Task 3 — Download pipeline: selection→quota→downloader→organize (gpt-6.2-sol)

Round 3 of 5. Re-read `AGENTS.md` (§6 selection, §4 red line, §7 organizer), `docs/api-contract.md` (Downloads section), and `frontend/BUILD-NOTES.md` (the frontend's open questions — you owe fixes for #1 and #2 there). Then execute this checklist.

## Goal

End-to-end download: `POST /api/download` runs §6 selection on live candidates, applies the §4 red line (returns `confirm_required` with quota details), on confirmation fetches the .torrent, submits to qBittorrent or Transmission, polls to completion, organizes via §7 (hardlink→copy fallback + rename), and keeps the torrent seeding forever. `GET /api/downloads` becomes real.

## Checklist

1. **Fix frontend's backend gaps** (from `frontend/BUILD-NOTES.md`):
   - SPA fallback in the static handler: unknown non-`/api` GET paths serve `index.html` (200), so deep links like `/card/movie/550` survive reload. `/api` 404s stay JSON.
2. **`internal/downloader/` full clients** (the connection-test plumbing exists):
   - qBittorrent: login+SID (re-login on 401 once), `POST /api/v2/torrents/add` with the .torrent file in `torrents` field, `GET /api/v2/torrents/info?hashes=<hash>` for progress/state, `GET /api/v2/torrents/files?hash=<hash>` for file paths. Map qB states to your job states (`downloading`, completed via `progress==1` + state `pausedUP`/`stalledUP`/`uploading`).
   - Transmission: session-id 401 retry (already there), `torrent-add` with `metainfo` (base64), `torrent-get` fields `percentDone, status, name, downloadDir, files` for progress and completion.
   - Both: never remove or delete a torrent. **No ratio/idle limits are set** (seed forever), per AGENTS.md §7.
3. **Quota / red line** (`internal/server/` + mteam client):
   - `MemberProfile()` already exists; ensure it parses both `data.member` and `data.memberCount` shapes (live API uses `memberCount` — handle both).
   - Red-line decision per §4: metered candidate + `(downloaded + expectedSize) / uploaded >= 1` or `uploaded == 0` → `confirm_required` with `details.quota {uploaded, downloaded, expectedSize, projectedRatio|null}`. Free candidates skip the check entirely.
   - Confirmation expiry: store the quoted candidate (cardId → torrent) with a TTL (e.g. 10 min); `/api/download/confirm` re-validates the torrent is still in a recent candidate list before submitting, else `confirmation_expired`.
4. **Job store** `internal/server/jobs.go` (in-memory, mutex): `Download` records per contract (id, cardId, title, torrentName, progress, status queued/downloading/organizing/completed/failed, linkMethod, timestamps, error). Persist a JSON snapshot to `data/downloads.json` on every state change so restarts keep history (best-effort). Poll loop: every 2s per active job, update progress from the downloader, on completion trigger the organizer once.
5. **Organizer `internal/library/organizer.go`** per §7:
   - Input: job + downloader file list. Classify by card type: movie → `<libraryDir>/Movies/<Title> (<Year>)/`; TV → `<libraryDir>/TV/<Title> (<Year>)/Season NN/` (season from the torrent's episode naming S01E01; if a TV torrent is a full-pack, archive the pack directory itself renamed to the canonical name — decide and document in PLAN.md).
   - Rename to canonical: movie file `Title (Year) [2160p|1080p|<labels>].<ext>`; episode `Title S01E01 [resolution].<ext>`. Use the torrent name resolution from the candidate (4K/1080p from §6 tier).
   - Hardlink first (`os.Link`), fall back to `io.Copy` on error (EXDEV, EPERM...). Per-file, not per-job: a job's `linkMethod` is `copy` if ANY file fell back; else `hardlink`.
   - Junk files (nfo/jpg/txt/url) are skipped. Only video files (by extension: mkv/mp4/avi/ts/m2ts/iso/wmv/mov/flv/webm) and subtitle files (srt/ass/ssa/sub/vtt) are archived.
   - Honors `config.linkMethod`: user chose `copy` → always copy.
   - Test the organizer with temp dirs: same-volume hardlink success, cross-device fallback (simulate by making the copy fail? no — test by forcing the link error via a read-only parent or a file that exists), skip-list, rename correctness. Real unit tests, no network.
6. **Wire the endpoints** per contract: `POST /api/download` (validation from Round 1 stays; now real submission), `POST /api/download/confirm`, `GET /api/downloads`. Error codes: `setup_required`, `not_found`, `no_candidates` (initial request, §6 found nothing), `confirmation_expired`, `upstream_unavailable`, `downloader_unavailable`. Keep them consistent with the frozen contract table.
7. **Acceptance (live where possible)**:
   - `go vet ./... && go test ./... && go test -race ./... && go build -o /tmp/ezmovie .`
   - Unit/integration: fake downloader HTTP servers (httptest) covering add+poll+complete for BOTH qB and tr; organizer temp-dir tests; quota math tests (free skip, 1:1 boundary, uploaded=0).
   - Live smoke without a real downloader binary: configure the app against a local fake qBittorrent (a tiny Go/Python fixture serving the v2 API endpoints) — submit a real `Fight Club` download, verify job appears in `/api/downloads` with progress, completes, files land under the library dir with canonical names, and the fake downloader was asked to keep seeding (no delete calls recorded).
   - Live red-line: temporarily craft a profile response (fake mteam host in tests) — unit tests suffice here; do NOT hit the real mteam profile repeatedly.
   - Paste outputs into the Round 3 section of PLAN.md.

## Boundaries (do not)

- Do not modify frontend/ (if a frontend bug surfaces, record it in PLAN.md open questions; the orchestrator relays it in Round 4).
- Do not touch the frozen contract semantics; if a mismatch is unavoidable, note it as an open question.
- Never call torrent-remove/delete in either client. Never set ratio/idle limits.
- No new dependencies beyond the Go standard library.

## Report

Final message: completed items, test summary, live smoke summary, open questions.

# ez-movie plan

- [x] 0. Architecture and scaffold — delivered the contracts, M-Team parsing tests, and a running 10.2 MB binary with an embedded home page.
- [x] 1. Backend core — verified live search, discovery, card detail and poster caching with the built-in keys.
- [x] 2. Frontend — built Vue into `dist/` and verified setup, discovery, search, detail, downloads, and settings in the embedded app.
- [x] 3. Download pipeline — verified both downloader clients, quota confirmation, media organization, and live Fight Club submission to a qBittorrent fixture.
- [x] 4. Localization and home polish — verified the four-step wizard, persisted zh/en switching, and 6–20 responsive discovery cards.
- [x] 5. TMDB and discovery caching, Compose defaults, downloader settings, and environment overrides — verified a warm snapshot across restart and the wizard against both bundled downloaders.

## Round 0 acceptance · December 10, 2026

Go 1.27.5 was installed. The captured search sample was absent, so the parser test uses a minimal fixture based on AGENTS.md §4 and the observed response envelope. The test-first run failed with `undefined: ParseSearchResponse`. After implementation, the fixture, invalid-number, and envelope tests passed.

```text
$ go version
go version go1.27.5 darwin/amd64
$ go vet ./... && go test ./... && go build -o /tmp/ezmovie .
?   	ezmovie	[no test files]
?   	ezmovie/internal/config	[no test files]
ok  	ezmovie/internal/mteam	0.057s
?   	ezmovie/internal/server	[no test files]
```

The command chain exited 0. Vet and build produced no output. The binary measured 10,192,704 bytes.

```text
2026/12/10 15:25:40 ez-movie listening on :3000 (setup required: true)
$ curl -sS -w '\nHTTP %{http_code}\n' http://localhost:3000
<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>ez-movie</title>
  </head>
  <body>
    <main>
      <h1>ez-movie</h1>
      <p>The server is running.</p>
    </main>
  </body>
</html>

HTTP 200
$ curl -sS -w '\nHTTP %{http_code}\n' http://localhost:3000/api/health
{"status":"ok","setupRequired":true}

HTTP 200
$ curl -sS -w '\nHTTP %{http_code}\n' -H 'Content-Type: application/json' -d '{"q":"Fight Club"}' http://localhost:3000/api/search
{"error":{"code":"not_found","message":"API route not found"}}

HTTP 404
$ curl -sS -w '\nHTTP %{http_code}\n' 'http://localhost:3000/api/discover?max=12'
{"error":{"code":"not_found","message":"API route not found"}}

HTTP 404
```

An isolated saved config with `{"port":49351}` started on the configured port. The health curl returned HTTP 200 and `{"status":"ok","setupRequired":false}`.

Round 1 owns the live local search and discovery handlers, including TMDB resolution. For Round 0, separate real-key POST probes sent the keyword and feed requests directly to M-Team and passed the response bodies through the Go parser.

```text
search keyword via api.m-team.cc: HTTP 200, API code 0, Go parser decoded 6 torrents
discover feed via api.m-team.cc: HTTP 200, API code 0, Go parser decoded 12 torrents
```

Documentation checks passed for 11 endpoint sections, 13 JSON examples, and 103 bilingual entries with matching interpolation variables.

## Round 1 acceptance · December 10, 2026

Implemented the M-Team and TMDB clients, the catalog and image endpoints, config persistence and downloader connection probes, and download request validation. Local HTTP fixtures cover M-Team failures and fallback, the TMDB title fallback, both downloader protocols, and the torrent selection rules.

```text
$ go vet ./... && go test ./... && go build -o /tmp/ezmovie .
?   	ezmovie	[no test files]
?   	ezmovie/internal/config	[no test files]
ok  	ezmovie/internal/downloader	(cached)
ok  	ezmovie/internal/mteam	(cached)
ok  	ezmovie/internal/server	0.070s
ok  	ezmovie/internal/tmdb	0.068s
$ go test -race ./...
?   	ezmovie	[no test files]
?   	ezmovie/internal/config	[no test files]
ok  	ezmovie/internal/downloader	(cached)
ok  	ezmovie/internal/mteam	(cached)
ok  	ezmovie/internal/server	1.100s
ok  	ezmovie/internal/tmdb	1.094s
$ stat -f %z /tmp/ezmovie
11664512
```

Both Go runs exited 0. Vet and build produced no output. The smoke run started `/tmp/ezmovie` from an isolated directory with no config file, using the two built-in keys for live M-Team and TMDB requests. Curl saved response bodies to files and printed the HTTP statuses. The assertions below summarize the saved bodies.

```text
2026/12/10 15:43:29 ez-movie listening on :3000 (setup required: true)
$ curl -sS --max-time 75 -w '%{http_code}' -o home.html http://127.0.0.1:3000/
HTTP 200
<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>ez-movie</title>
  </head>
  <body>
    <main>
      <h1>ez-movie</h1>
      <p>The server is running.</p>
    </main>
  </body>
</html>
$ curl -sS --max-time 75 -w '%{http_code}' -o health.json http://127.0.0.1:3000/api/health
HTTP 200
{"status": "ok", "setupRequired": true}
$ curl -sS --max-time 75 -w '%{http_code}' -o search.json -X POST -H 'Content-Type: application/json' -d '{"q":"Fight Club"}' http://127.0.0.1:3000/api/search
HTTP 200
3 distinct cards
  movie:550 搏击俱乐部: 34 unique candidates
  tv:71906 动物搏击会: 1 unique candidates
  movie:289732 尸城: 2 unique candidates
  movie:550 categories: 419
$ curl -sS --max-time 75 -w '%{http_code}' -o discover-1.json 'http://127.0.0.1:3000/api/discover?max=8'
HTTP 200
8 distinct cards: tv:155545, tv:7225, movie:1534530, movie:287703, movie:394836, tv:292741, tv:300451, movie:1516724
$ curl -sS --max-time 75 -w '%{http_code}' -o discover-2.json 'http://127.0.0.1:3000/api/discover?max=8'
HTTP 200
8 distinct cards: tv:155545, movie:38751, tv:300451, tv:274660, tv:318634, movie:394836, movie:1516724, movie:822124
Discovery sets differ: true
$ curl -sS --max-time 75 -w '%{http_code}' -o card.json http://127.0.0.1:3000/api/card/movie/550
HTTP 200
搏击俱乐部: synopsis 338 characters, downloadAvailable=true, 34 candidates
$ curl -sS --max-time 75 -w '%{http_code}' -o poster.jpg -D poster.headers --get --data-urlencode path=/qkrH7rjYKU4KOwwIl6wF6H3ISvm.jpg http://127.0.0.1:3000/api/img
HTTP 200
Content-Type: image/jpeg
89506 bytes
$ curl -sS --max-time 75 -w '%{http_code}' -o poster-cached.jpg --get --data-urlencode path=/qkrH7rjYKU4KOwwIl6wF6H3ISvm.jpg http://127.0.0.1:3000/api/img
HTTP 200
Repeated image and disk cache match byte for byte.
$ curl -sS --max-time 75 -w '%{http_code}' -o poster-cleanup.jpg --get --data-urlencode path=/qkrH7rjYKU4KOwwIl6wF6H3ISvm.jpg http://127.0.0.1:3000/api/img
HTTP 200
An 8-day-old cache file was removed on image access.
$ curl -sS --max-time 75 -w '%{http_code}' -o downloads.json http://127.0.0.1:3000/api/downloads
HTTP 200
[]
$ curl -sS --max-time 75 -w '%{http_code}' -o download.json -H 'Content-Type: application/json' -d '{"cardId":"movie:550"}' http://127.0.0.1:3000/api/download
HTTP 409
{"error":{"code":"setup_required","message":"Complete setup to download."}}
$ curl -sS --max-time 75 -w '%{http_code}' -o first-launch.json http://127.0.0.1:3000/api/config
HTTP 200
First-launch settings include both wizard keys.
$ curl -sS --max-time 75 -w '%{http_code}' -o config-saved.json -X PUT -H 'Content-Type: application/json' -d '{"port":3001,"downloader":{"type":"qbittorrent","host":"http://127.0.0.1:8080","username":"media"},"libraryDir":"/media","language":"zh","linkMethod":"hardlink"}' http://127.0.0.1:3000/api/config
HTTP 200
Settings persisted. setupRequired=false, requiresRestart=true. Response omitted saved credentials.
```

The live M-Team profile exposes quota counters under `data.memberCount`. The client accepts that shape and the documented `data.member`. TMDB returned a movie and a TV match for the same Animal Fight Night IMDb ID. The release category broke the tie and produced the TV card `动物搏击会`.

### Open questions

- Should category 439 be added to the search allowlist? The Round 1 example mentions 419/439 deduplication. AGENTS.md §4 specifies 401, 402 and 419 for movies. The local smoke run therefore verified deduplication with 34 releases in category 419. A separate read-only query scoped to 439 returned 13 releases for the same IMDb ID.
- Why does M-Team reject the documented JSON body at `POST /api/torrent/detail`? The built-in key got HTTP 200 with API code 1 (`參數錯誤`) for both known IDs 1188310 and 1303917. The endpoint client returns a typed error. The local card endpoint passed using TMDB metadata and M-Team search.
- Should the task and contract align their confirmation errors in Round 3? The frozen contract lists `confirmation_expired` for an absent quote or unavailable quoted candidate, while the checklist also mentions `no_candidates`. Round 1 uses `no_candidates` for initial download requests and `confirmation_expired` for confirmation requests. A configured initial request with a valid candidate returns `downloader_unavailable` until submission is implemented.

## Round 3 acceptance · December 10, 2026

The three Downloads endpoints implement the frozen contract. Initial submissions select from a fresh candidate list, and confirmations recheck the quoted torrent within a 10-minute window. Accepted submissions are idempotent by card ID. Download history is saved to `data/downloads.json`, and active jobs resume at startup when the configured downloader type and host match the job. The app polls every two seconds and archives under the library path. Both downloader clients submit and poll without issuing removal or ratio/idle-limit requests.

TV packs with identifiable episodes use canonical episode names in their season directories. For packs without episode identifiers, the organizer keeps the filtered directory layout under a canonical `Season NN` directory when a season can be identified. It uses `<Title> (<Year>) [resolution]` under the series directory when the season is unknown. The downloader's original directory and files stay in place. The app must be able to read the paths reported by the downloader.

SPA deep links serve the embedded Vue index. Missing API routes return JSON 404s, and missing assets return 404s. The search category allowlist includes 439 as specified in the current AGENTS.md. The two backend gaps in `frontend/BUILD-NOTES.md` are closed.

```text
$ go vet ./... && go test ./... && go test -race ./... && go build -o /tmp/ezmovie .
?   	ezmovie	[no test files]
?   	ezmovie/internal/config	[no test files]
ok  	ezmovie/internal/downloader	(cached)
ok  	ezmovie/internal/library	(cached)
ok  	ezmovie/internal/mteam	0.078s
ok  	ezmovie/internal/server	4.101s
ok  	ezmovie/internal/tmdb	(cached)
?   	ezmovie	[no test files]
?   	ezmovie/internal/config	[no test files]
ok  	ezmovie/internal/downloader	1.109s
ok  	ezmovie/internal/library	1.115s
ok  	ezmovie/internal/mteam	1.142s
ok  	ezmovie/internal/server	5.132s
ok  	ezmovie/internal/tmdb	(cached)
$ stat -f %z /tmp/ezmovie
12127424
```

The command chain exited 0. Vet and build were silent. Tests exercised qBittorrent login and SID refresh, Transmission session negotiation and refresh, submission and progress for both clients, history after restart, confirmation expiry and candidate removal, both profile shapes, free skip, a 1:1 red line, and zero uploaded bytes. Temporary-directory tests verified same-volume hardlinks, a simulated `EXDEV` followed by a real copy, copy mode, canonical names, junk filtering, and protection of the source directory. The metered quota tests used fixtures, and the live selection was free.

### Live M-Team download evidence

Both documented forms of `POST /api/torrent/download` returned API code `1` for the selected Fight Club release. The form-encoded probe to that route returned `No static resource torrent/download for request '/api/torrent/download'.` The client retains both documented attempts. Its live compatibility fallback requests a signed URL with a form-encoded `POST /api/torrent/genDlToken` and follows the HTTPS download redirect without forwarding the API key.

```text
genDlToken (JSON): HTTP 200, API code 1, 參數錯誤
genDlToken (form): HTTP 200, API code 0, URL host api.m-team.cc
Signed download URL: HTTP 302 to fr1.halomt.com, then HTTP 200
Final body: 41582 bytes, bencoded torrent envelope true
```

### Live binary and downloader fixture

The built binary ran with the built-in M-Team and TMDB keys and a temporary config on port 53047. Curl checked the embedded frontend, live catalog and download APIs. The qBittorrent fixture received the real `.torrent` file and simulated transfer progress with a local media file. Transmission ran against a separate HTTP fixture in the Go test suite.

```text
2026/12/10 16:14:11 ez-movie listening on :53047 (setup required: false)
home: / HTTP 200
search: /search?q=Fight+Club HTTP 200
card_movie_550: /card/movie/550 HTTP 200
downloads: /downloads HTTP 200
setup: /setup HTTP 200
settings: /settings HTTP 200
bundle: /assets/index-BhRvnJis.js HTTP 200
missing-api: /api/missing HTTP 404
{"error":{"code":"not_found","message":"API route not found."}}
missing-asset: /assets/missing.js HTTP 404
live-search: /api/search HTTP 200
search: 3 cards; Fight Club: 47 candidates
live-discover: /api/discover?max=8 HTTP 200
discover: 8 distinct cards
download: /api/download HTTP 202
accepted: 搏击俱乐部, Fight Club 1999 UHD BluRay 2160p x265 DV HDR10+ DTS-HD MA 5.1 UC REPACK mUHD-FRDS, queued
jobs-0: /api/downloads HTTP 200
job: queued, 0%
jobs-1: /api/downloads HTTP 200
jobs-2: /api/downloads HTTP 200
jobs-3: /api/downloads HTTP 200
job: downloading, 45%
jobs-4: /api/downloads HTTP 200
jobs-5: /api/downloads HTTP 200
jobs-6: /api/downloads HTTP 200
job: completed, 100%
archived: Movies/搏击俱乐部 (1999)/搏击俱乐部 (1999) [2160p].mkv (same inode; junk skipped)
fake qBittorrent requests: /api/v2/auth/login, /api/v2/torrents/add, /api/v2/torrents/info, /api/v2/torrents/info, /api/v2/torrents/files
duplicate: /api/download HTTP 200
duplicate returned the existing job ID
restarted: /api/downloads HTTP 200
restart restored the completed job exactly
```

### Open question

- Should AGENTS.md §4 document the signed-download flow as the primary M-Team route? It succeeded live after both direct forms returned API code `1`.

## Round 4 acceptance · December 10, 2026

The final binary embeds the Vue build. The walkthrough used live M-Team and TMDB requests, a local qBittorrent HTTP fixture, and isolated config, download, and library directories. The fixture accepted real torrent metadata and simulated transfer progress with local files. Transmission was verified against its RPC fixture. The browser quota check used a deterministic response, and the server integration test exercised the actual 1:1 decision and confirmation endpoint.

The configuration now saves tracker credentials by site under `sites.mteam.apiKey`. Existing flat `mteamApiKey` files still load, and the HTTP settings shape is unchanged. `TestLoadSiteSettings` verified the legacy key, precedence of the site entry when both are present, the default key, and round-tripping another site entry. M-Team is the only implemented tracker.

The browser reproduced a responsive bug by widening the home page while its six-card request was pending. The page stayed at six cards. The only frontend source hotfix was `frontend/src/views/HomeView.vue`, which supersedes the in-flight request when the viewport needs more cards and ignores responses from an aborted request. The frontend assets were then rebuilt.

### Build and acceptance commands

```text
$ cd frontend && npm run build
> ez-movie-frontend@0.1.0 build
> vue-tsc --noEmit && vite build

vite v6.4.6 building for production...
transforming...
✓ 73 modules transformed.
rendering chunks...
computing gzip size...
../dist/index.html                   0.41 kB │ gzip:  0.28 kB
../dist/assets/index-CBGb3WRB.css   19.39 kB │ gzip:  4.38 kB
../dist/assets/index-DcEL4beM.js   157.23 kB │ gzip: 54.22 kB
✓ built in 1.05s

$ go vet ./... && go test ./... && go test -race ./... && go build -o /tmp/ezmovie .
?   	ezmovie	[no test files]
ok  	ezmovie/internal/config	0.071s
ok  	ezmovie/internal/downloader	0.068s
ok  	ezmovie/internal/library	(cached)
ok  	ezmovie/internal/mteam	(cached)
ok  	ezmovie/internal/server	4.104s
ok  	ezmovie/internal/tmdb	(cached)
?   	ezmovie	[no test files]
ok  	ezmovie/internal/config	1.065s
ok  	ezmovie/internal/downloader	1.087s
ok  	ezmovie/internal/library	(cached)
ok  	ezmovie/internal/mteam	(cached)
ok  	ezmovie/internal/server	5.133s
ok  	ezmovie/internal/tmdb	(cached)
$ stat -f %z /tmp/ezmovie
12127584
$ go list -f '{{.EmbedFiles}}' .
[dist/assets/index-CBGb3WRB.css dist/assets/index-DcEL4beM.js dist/index.html]
```

The command chain exited 0. Vet and build were silent. The binary measured 12,127,584 bytes against a 30 MB target.

### Walkthrough transcript

The app began with an empty runtime directory. The initial process had the race detector enabled. Both restarts used the normal `/tmp/ezmovie` build. Curl checked the API and embedded output, and headless Chrome exercised the rendered UI. The served JS and CSS matched the built assets byte for byte.

```text
curl GET /api/health -> HTTP 200
curl GET /api/config -> HTTP 200
First launch: four-step wizard config, default qBittorrent, both keys present (redacted)
curl GET / -> HTTP 200
curl GET /setup -> HTTP 200
curl GET /search?q=Fight+Club -> HTTP 200
curl GET /card/movie/550 -> HTTP 200
curl GET /downloads -> HTTP 200
curl GET /settings -> HTTP 200
curl GET /assets/index-DcEL4beM.js -> HTTP 200
curl GET /assets/index-CBGb3WRB.css -> HTTP 200
curl GET /assets/missing.js -> HTTP 404
curl GET /api/unknown -> HTTP 404
curl POST /api/config/test-downloader -> HTTP 200
Browser wizard: first-launch redirect, steps 1–4, connection required and successful (200), saved (200), redirected home
Browser discovery: 20 distinct rendered cards
Browser discovery: 12 distinct rendered cards
Browser discovery: 6 distinct rendered cards
Browser locale: Chinese wizard and home, switched to English at mobile width, persisted after reload
Browser search: clicked Fight Club result, opened Chinese synopsis and exactly one Download button
curl GET /api/config -> HTTP 200
Saved config: zh, hardlink, absolute fixture library, M-Team site on disk, credentials omitted from API
curl GET /api/discover?max=6 -> HTTP 200
curl GET /api/discover?max=8 -> HTTP 200
curl GET /api/discover?max=8 -> HTTP 200
curl POST /api/search -> HTTP 200
curl GET /api/discover?max=20 -> HTTP 200
curl GET /api/discover?max=12 -> HTTP 200
Discovery: rendered targets 6 / 12 / 20 returned unique cards; the two sets of 8 differed
Fight Club search: 3 distinct cards; 47 unique releases under movie:550
curl GET /api/card/tv/1399 -> HTTP 200
curl GET /api/card/movie/550 -> HTTP 200
Fight Club details: 搏击俱乐部, Chinese synopsis (338 characters), Download available
curl GET /api/img?path=/qkrH7rjYKU4KOwwIl6wF6H3ISvm.jpg -> HTTP 200
curl GET /api/downloads -> HTTP 200
qBittorrent fixture accepted 41582 metainfo bytes
curl POST /api/download -> HTTP 202
qBittorrent fixture accepted 287441 metainfo bytes
curl POST /api/download -> HTTP 202
Concurrent submissions under the race detector: both accepted and queued with distinct IDs
curl GET /api/downloads -> HTTP 200; both jobs downloading at 45%
curl GET /api/downloads -> HTTP 200
Active restart: same jobs restored, polling resumed without resubmission; curl GET /api/downloads -> HTTP 200, both completed (100%)
Archive: Movies/搏击俱乐部 (1999)/搏击俱乐部 (1999) [2160p].mkv (same inode as source; junk retained only at source)
Archive: TV/权力的游戏 (2011)/Season 01/权力的游戏 S01E01 [480p].mkv (same inode as source; junk retained only at source)
qBittorrent fixture log: /api/v2/auth/login, /api/v2/app/version, /api/v2/auth/login, /api/v2/app/version, /api/v2/auth/login, /api/v2/torrents/add, /api/v2/auth/login, /api/v2/torrents/add, /api/v2/torrents/info, /api/v2/torrents/info, /api/v2/auth/login, /api/v2/auth/login, /api/v2/torrents/info, /api/v2/torrents/info, /api/v2/torrents/files, /api/v2/torrents/files
curl GET /api/downloads -> HTTP 200
Completed restart: both history records restored exactly
Browser Download button returned the existing job and its Downloads row showed completion and hardlink
Browser quota fixture: visible dialog displayed the three labeled amounts and closed on Cancel
curl POST /api/download -> HTTP 502
Stopped downloader: download route returned downloader_unavailable (502)
Browser downloader outage: submit reached HTTP 502; localized toast identified the address and sign-in details
Browser discovery: 20 distinct rendered cards
Browser responsive race: grew viewport while mobile discovery was pending
Server log: no race detector reports
```

The browser verified search above discovery and one visible Settings entry at desktop and mobile widths. It opened Settings and confirmed the saved library path. The quota dialog displayed 1 GB shared, 768 MB downloaded, and 256 MB for this download.

A separate build smoke test ran `/tmp/ezmovie` from an isolated directory without a `dist/` folder. Search and discovery used the built-in keys.

```text
2026/12/10 16:29:25 ez-movie listening on :61234 (setup required: false)
curl / -> HTTP 200
curl /assets/index-DcEL4beM.js -> HTTP 200
curl /api/discover?max=6 -> HTTP 200
curl /api/search -> HTTP 200
Standalone /tmp/ezmovie used the built-in keys: 3 search cards, 6 discovery cards.
```

### Robustness evidence

Outbound M-Team, TMDB, and downloader HTTP clients each have an eight-second per-call timeout and use request contexts. Search, discovery, card detail, and the upstream portion of download submission have a 30-second budget so successive upstream calls stay bounded. An accepted-job submission uses a separate 30-second context, and each background poll has a 25-second budget. A local proxy stalled HTTPS CONNECT requests without returning a byte.

```text
curl GET /api/health during both hangs -> HTTP 200 in 0.06s
curl TMDB detail with stalled HTTPS CONNECT -> HTTP 502 upstream_unavailable in 8.06s
curl M-Team search with stalled HTTPS CONNECT -> HTTP 502 upstream_unavailable in 16.06s
Proxy saw both M-Team hosts and TMDB; all three CONNECT requests received zero response bytes.
```

`go test -race -count=1 -v ./internal/server -run '^TestDownloadsEndToEnd$'` passed both protocol fixtures. The fixtures reject unexpected calls. The Transmission fixture also verified an exact 1:1 quota quote with 100 bytes shared, 75 downloaded, and 25 expected, then submitted the quoted torrent only after confirmation.

```text
downloader fixture requests: [torrent-add torrent-get torrent-get]
downloader fixture requests: [/api/v2/auth/login /api/v2/torrents/add /api/v2/torrents/info /api/v2/auth/login /api/v2/torrents/info /api/v2/torrents/info /api/v2/torrents/files]
--- PASS: TestDownloadsEndToEnd (0.00s)
    --- PASS: TestDownloadsEndToEnd/transmission (4.01s)
    --- PASS: TestDownloadsEndToEnd/qbittorrent (4.01s)
PASS
ok  	ezmovie/internal/server	5.101s
```

### Original requirement audit

| Requirement | Verdict | Evidence |
| --- | --- | --- |
| Home search above randomized, responsive discovery | Pass | The browser rendered 6, 12, and 20 unique cards and passed the resize-during-load check after the hotfix. Two live eight-card samples differed. |
| One Settings entry at the lower side and a multi-site config structure | Pass | Browser verified one visible entry at both widths and the desktop entry at the bottom of the sidebar. `TestLoadSiteSettings` and the saved wizard settings verified the site-keyed file and legacy migration. |
| Deduplicated search cards and detail with synopsis and one Download action | Pass | Live Fight Club search returned three distinct cards with 47 unique candidates under one Fight Club card. The browser opened its Chinese synopsis and found one Download button. |
| Torrent selection follows the fixed rules | Pass | `TestSelectTorrent` covered zero-seeder and unhealthy exclusion, tier order, 0.6 size and 0.4 seeder weighting, and free preference inside each tier. |
| Metered download at the 1:1 red line shows the numbers | Pass | `TestDownloadsEndToEnd/transmission` verified the HTTP 409 quota payload and explicit confirmation. `TestQuoteQuota` covered free releases and zero sharing. The browser fixture verified the three displayed amounts. |
| Movie and TV organization, hardlink first, copy fallback, canonical naming | Pass | The walkthrough verified both paths and inode equality. `TestOrganizeEpisodesWithCopyFallback` injected `EXDEV` and verified a real copy. `TestOrganizeEpisodeLessPackInCopyMode` covered packs without episode numbers. |
| Existing torrents stay with both downloaders | Pass | The qBittorrent and Transmission fixture traces included login, add, or read operations only. The movie and TV fixture files and junk remained in their original directories. |
| zh/en application copy, switch, and persistence | Pass | The browser switched from zh to en and retained the language on reload. The 103 bilingual entries matched the frontend brief. An audit of 22 Vue templates found no hardcoded UI prose in template text. |
| A single binary embeds the Vue frontend | Pass | `go list` listed the three files. The standalone `/tmp/ezmovie` served the real Vue app from a directory without `dist/`. |

The bilingual [README](README.md) covers running the binary, the four-step setup, both downloaders, library layout, building, and the account prompt. The fixture verifies metadata submission, progress, organization, and downloader calls using local files. Real media transfers and live seeding remain outside that evidence. M-Team's direct download endpoint quirk remains documented in AGENTS.md §4, and the signed fallback delivered real metainfo in the walkthrough.

## Round 5 acceptance · December 10, 2026

Discovery now samples distinct cards from `<data>/cache/discover.json`. The app populates the snapshot at boot, persists it with an atomic replace, and refreshes it every 30 minutes by default. The first uncached request can wait for that shared fetch. TMDB metadata lives in `<data>/cache/tmdb/` as per-card JSON files with a seven-day freshness period. Cached detail remains available during refresh. M-Team candidate searches remain live. The existing proxy caches posters separately in `<data>/imgcache/`.

The bundled Compose stack seeds a fresh qBittorrent config with the public default password `ezmovie2026` for `admin`. Its one-shot initializer also prepares the shared directories. Transmission starts with empty credentials. The README documents both stacks and all 12 `EZ_MOVIE_*` variables. The image-publishing workflow publishes the container image and has no README-to-Docker-Hub description step.

Frontend source changed in `frontend/src/components/DownloaderFields.vue` and `frontend/src/components/SetupWizard.vue`. The frontend build regenerated `dist/index.html`, `dist/assets/index-CBGb3WRB.css`, and `dist/assets/index-CnDPI4aQ.js`.

### Build and regression checks

```text
$ go vet ./... && go test ./... && go test -race -count=1 ./...
?   ezmovie                     [no test files]
ok  ezmovie/internal/config     0.245s
ok  ezmovie/internal/downloader (cached)
ok  ezmovie/internal/library    (cached)
ok  ezmovie/internal/mteam      (cached)
ok  ezmovie/internal/server     4.282s
ok  ezmovie/internal/tmdb       (cached)
?   ezmovie                     [no test files]
ok  ezmovie/internal/config     1.250s
ok  ezmovie/internal/downloader 1.309s
ok  ezmovie/internal/library    1.206s
ok  ezmovie/internal/mteam      1.332s
ok  ezmovie/internal/server     5.383s
ok  ezmovie/internal/tmdb       1.295s

$ cd frontend && npm run build
> ez-movie-frontend@0.1.0 build
> vue-tsc --noEmit && vite build

vite v6.4.6 building for production...
transforming...
✓ 73 modules transformed.
rendering chunks...
computing gzip size...
../dist/index.html                   0.40 kB │ gzip:  0.27 kB
../dist/assets/index-CBGb3WRB.css   19.39 kB │ gzip:  4.38 kB
../dist/assets/index-CnDPI4aQ.js   157.75 kB │ gzip: 54.56 kB
✓ built in 1.49s

$ go build -o /tmp/ezmovie .
$ stat -f %z /tmp/ezmovie
12171040
$ go list -f '{{.EmbedFiles}}' .
[dist/assets/index-CBGb3WRB.css dist/assets/index-CnDPI4aQ.js dist/index.html]

$ go test -count=1 -v ./internal/server -run 'TestDiscoverUsesSnapshot|TestStaleTMDBDetailServesWhileRefreshing'
=== RUN   TestDiscoverUsesSnapshot
    discover_test.go:106: cold discover: 3 upstream calls; warm discover and restart: 0; two searches: 2 live M-Team calls and 0 TMDB detail calls
--- PASS: TestDiscoverUsesSnapshot (0.01s)
=== RUN   TestStaleTMDBDetailServesWhileRefreshing
--- PASS: TestStaleTMDBDetailServesWhileRefreshing (0.00s)
PASS
ok  ezmovie/internal/server 0.084s

$ go test -count=1 -v ./internal/config -run 'TestLoadEnvironmentPrecedence|TestDownloaderDefaults'
=== RUN   TestLoadEnvironmentPrecedence
--- PASS: TestLoadEnvironmentPrecedence (0.00s)
=== RUN   TestDownloaderDefaults
--- PASS: TestDownloaderDefaults (0.00s)
PASS
ok  ezmovie/internal/config 0.071s
```

### Standalone binary and live upstreams

The native binary ran from a clean directory without `dist/`, using the built-in service credentials. The served JavaScript matched the local build's SHA-256 digest.

```text
2026/12/10 21:56:49 ez-movie listening on :58134 (setup required: true)
GET / -> HTTP 200
GET /assets/index-CnDPI4aQ.js -> HTTP 200
Embedded JS SHA-256: 7a654ec653f71e4732704b244ed57f70837c9f83d2842e5320a1ff24796d68ef
POST /api/search -> HTTP 200 in 3.712959s
GET /api/discover?max=8 -> HTTP 200 in 8.064424s
GET /api/discover?max=20 -> HTTP 200 in 0.001688s
Live search: 3 unique cards including movie:550
discover.json: 8 unique cards
warm.json: 20 unique cards
```

### Disk cache and restart

The Linux build used a local HTTPS fixture for both upstream services and an empty data directory. The test stopped the process with SIGTERM and started a new process against the same directory. The response body matched byte for byte. The fixture kept counting CONNECTs and requests through startup and the curl check.

```text
Cold binary: HTTP 200 in 0.003355s
Persisted files:
cache/discover.json
cache/tmdb/movie-550.json
Upstream transcript before restart:
CONNECT api.m-team.cc:443
POST api.m-team.cc /api/torrent/search
CONNECT api.themoviedb.org:443
GET api.themoviedb.org /3/find/tt0000550
CONNECT api.themoviedb.org:443
GET api.themoviedb.org /3/movie/550
Restarted binary: HTTP 200 in 0.003056s
Upstream requests after restart: 0
```

### Compose and browser

Compose 5.8.1 parsed both the root stack and the external downloader template. The runtime check used temporary bind mounts, the freshly built Linux executable, and both real LinuxServer images. The initializer exited 0. qBittorrent listened on 51881 for TCP and UDP.

```text
$ docker compose -f docker-compose.yml config > /tmp/ezmovie-task5-compose.yaml
Compose parsed 189 lines
$ docker compose -f docker-compose.yml config --services
initialize
qbittorrent
transmission
ez-movie
$ docker compose -f /tmp/ezmovie-task5-external.yml config --quiet
External template parsed

First-launch config: qbittorrent:8080, admin, /library; password omitted from API
Compose qBittorrent connection test -> HTTP 200
Compose Transmission connection test -> HTTP 200
Wizard: bundled qBittorrent host and credentials prefilled; connection test passed
Wizard: type change swapped all defaults; Transmission connection test passed without credentials
Wizard: /library was prefilled; setup saved and redirected to Home
Settings: switched both default sets, explicitly cleared empty password, and preserved independently customized values
```

Cold discovery, M-Team searches and card availability checks, uncached TMDB lookups, and uncached poster requests can still wait for upstream services. Warm discovery needs only the local snapshot.

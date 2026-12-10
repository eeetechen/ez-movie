package server

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"ezmovie/internal/config"
	"ezmovie/internal/mteam"
	"ezmovie/internal/tmdb"
)

const (
	fightClubRequest = `{"cardId":"movie:550"}`
	testInfo         = "d4:name4:teste"
	testMetainfo     = "d4:info" + testInfo + "e"
)

func TestQuoteQuota(t *testing.T) {
	for _, tc := range []struct {
		name, discount             string
		uploaded, downloaded, size uint64
		wantRatio                  *float64
		ask, called                bool
	}{
		{name: "free", discount: "FREE"},
		{name: "double upload and free", discount: "__2X_FREE__"},
		{name: "double upload only", discount: "__2X__", uploaded: 100, downloaded: 75, size: 25, wantRatio: new(1.0), ask: true, called: true},
		{name: "below boundary without float rounding", uploaded: math.MaxUint64, downloaded: math.MaxUint64 - 10, size: 9, called: true},
		{name: "above boundary", uploaded: 80, downloaded: 80, size: 20, wantRatio: new(1.25), ask: true, called: true},
		{name: "zero uploaded", size: 5, ask: true, called: true},
		{name: "sum overflows uint64", uploaded: math.MaxUint64, downloaded: math.MaxUint64, size: math.MaxUint64, wantRatio: new(2.0), ask: true, called: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			reply, err := quoteQuota(t.Context(), testTorrent("Movie", tc.size, 3, tc.discount), func(context.Context) (mteam.Profile, error) {
				called = true
				return mteam.Profile{Uploaded: tc.uploaded, Downloaded: tc.downloaded}, nil
			})
			if err != nil || called != tc.called || (reply != nil) != tc.ask {
				t.Fatalf("quota=%+v err=%v called=%v", reply, err, called)
			}
			if reply != nil && !sameRatio(reply.ProjectedRatio, tc.wantRatio) {
				t.Fatalf("projected ratio: got %v want %v", reply.ProjectedRatio, tc.wantRatio)
			}
		})
	}
}

func sameRatio(a, b *float64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func downloadFixture(t *testing.T, settings config.Config) *server {
	t.Helper()
	path := filepath.Join(t.TempDir(), "data", "downloads.json")
	media := newMediaStore("unused", "unused")
	ref := tmdb.Reference{Type: "movie", ID: 550}
	media.details[ref] = cachedDetail{
		detail:  tmdb.Detail{Reference: ref, Title: "Fight Club", Date: "1999-10-15", IMDb: "tt0137523"},
		expires: time.Now().Add(time.Minute),
	}
	return &server{media: media, settings: settings, jobs: newJobStore(path)}
}

func candidate(id, name string, bytes uint64, discount string) mteam.Torrent {
	torrent := testTorrent(name, bytes, 13, discount)
	torrent.ID, torrent.IMDb = id, "tt0137523"
	return torrent
}

func TestConfirmationExpiresOrCandidateDisappears(t *testing.T) {
	for _, expired := range []bool{false, true} {
		t.Run(fmt.Sprintf("ttl_expired_%t", expired), func(t *testing.T) {
			s := downloadFixture(t, config.Config{})
			release := candidate("123", "Fight Club 2160p", 25, "")
			list := []mteam.Torrent{release}
			searches := 0
			s.media.search = func(context.Context, string, []string) ([]mteam.Torrent, error) {
				searches++
				return list, nil
			}
			s.media.profile = func(context.Context) (mteam.Profile, error) {
				return mteam.Profile{Uploaded: 100, Downloaded: 75}, nil
			}
			handler := s.routes(fstest.MapFS{})
			request(t, handler, http.MethodPost, "/api/download", fightClubRequest, http.StatusConflict)
			if expired {
				s.updateQuote("movie:550", confirmation{torrent: release, expires: time.Now().Add(-time.Minute), media: s.media})
			} else {
				list = []mteam.Torrent{candidate("replacement", "Fight Club other 2160p", 25, "")}
			}
			body := request(t, handler, http.MethodPost, "/api/download/confirm", fightClubRequest, http.StatusConflict)
			if !bytes.Contains(body, []byte(`"code":"confirmation_expired"`)) {
				t.Errorf("unexpected error %s", body)
			}
			if want := 2; (expired && searches != 1) || (!expired && searches != want) {
				t.Errorf("unexpected candidate searches: %d", searches)
			}
		})
	}
}

func TestDownloadsEndToEnd(t *testing.T) {
	for _, kind := range []string{"qbittorrent", "transmission"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			downloads, library := t.TempDir(), t.TempDir()
			source := filepath.Join(downloads, "original.mkv")
			if err := os.WriteFile(source, []byte("original movie"), 0644); err != nil {
				t.Fatal(err)
			}
			hash := sha1.Sum([]byte(testInfo))
			fake := &downloaderFixture{t: t, dir: downloads, hash: hex.EncodeToString(hash[:])}
			handle := fake.qbittorrent
			method := "hardlink"
			if kind == "transmission" {
				handle, method = fake.transmission, "copy"
			}
			upstream := httptest.NewServer(http.HandlerFunc(handle))
			defer upstream.Close()

			s := downloadFixture(t, config.Config{
				Downloader: config.Downloader{Type: kind, Host: upstream.URL},
				LibraryDir: library, LinkMethod: method,
			})
			release := candidate("123", "Fight Club 2160p", 25, "")
			if kind == "qbittorrent" {
				release.Status.Discount = "__2X_FREE__"
			}
			candidates := []mteam.Torrent{release, candidate("lower", "Fight Club 1080p", 10, "FREE")}
			s.media.search = func(context.Context, string, []string) ([]mteam.Torrent, error) {
				return candidates, nil
			}
			profiles, fetches := 0, 0
			s.media.profile = func(context.Context) (mteam.Profile, error) {
				profiles++
				return mteam.Profile{Uploaded: 100, Downloaded: 75}, nil
			}
			s.media.metainfo = func(_ context.Context, id string) ([]byte, error) {
				fetches++
				if id != "123" {
					return nil, fmt.Errorf("expected quoted or selected torrent 123, got %q", id)
				}
				return []byte(testMetainfo), nil
			}
			handler := s.routes(fstest.MapFS{})
			if result := request(t, handler, http.MethodGet, "/api/downloads", "", http.StatusOK); string(result) != "[]\n" {
				t.Fatalf("initial history: %s", result)
			}
			path := "/api/download"
			if kind == "transmission" {
				body := request(t, handler, http.MethodPost, path, fightClubRequest, http.StatusConflict)
				var response struct {
					Error struct {
						Code    string
						Details struct {
							CardID string
							Quota  quotaDetails
						}
					}
				}
				if err := json.Unmarshal(body, &response); err != nil {
					t.Fatal(err)
				}
				details := response.Error.Details
				if response.Error.Code != "confirm_required" || details.CardID != "movie:550" ||
					details.Quota.Uploaded != "100" || details.Quota.Downloaded != "75" || details.Quota.ExpectedSize != "25" ||
					!sameRatio(details.Quota.ProjectedRatio, new(1.0)) || fetches != 0 {
					t.Fatalf("invalid confirmation: %s, %d fetches", body, fetches)
				}
				// A better release appears, but confirmation still submits the quoted one.
				candidates = append(candidates, candidate("better", "Fight Club better 2160p", 25, "FREE"))
				path = "/api/download/confirm"
			}
			accepted := request(t, handler, http.MethodPost, path, fightClubRequest, http.StatusAccepted)
			var initial Download
			if err := json.Unmarshal(accepted, &initial); err != nil || initial.Status != "queued" || initial.Progress != 0 ||
				initial.LinkMethod != nil || initial.Error != nil || initial.ID == "" || initial.CardID != "movie:550" ||
				initial.Title != "Fight Club" || initial.TorrentName != release.Name || initial.CreatedAt.IsZero() || initial.UpdatedAt.IsZero() {
				t.Fatalf("invalid submission: %s, %v", accepted, err)
			}
			for _, repeat := range []string{"/api/download", "/api/download/confirm"} {
				body := request(t, handler, http.MethodPost, repeat, fightClubRequest, http.StatusOK)
				if !bytes.Equal(body, accepted) {
					t.Fatalf("duplicate differs from queued job: %s", body)
				}
			}
			if fetches != 1 || (kind == "qbittorrent" && profiles != 0) || (kind == "transmission" && profiles != 1) {
				t.Fatalf("unexpected tracker calls: %d profile, %d metainfo", profiles, fetches)
			}

			seenDownloading := false
			var job Download
			for deadline := time.Now().Add(9 * time.Second); time.Now().Before(deadline); {
				body := request(t, handler, http.MethodGet, "/api/downloads", "", http.StatusOK)
				var jobs []Download
				if err := json.Unmarshal(body, &jobs); err != nil || len(jobs) != 1 || jobs[0].ID != initial.ID {
					t.Fatalf("invalid history: %s, %v", body, err)
				}
				job = jobs[0]
				if job.Status == "downloading" && job.Progress == 35 {
					seenDownloading = true
				}
				if job.Status == "failed" || job.Status == "completed" {
					break
				}
				time.Sleep(25 * time.Millisecond)
			}
			if job.Status != "completed" || job.Progress != 100 || job.LinkMethod == nil || *job.LinkMethod != method ||
				job.Error != nil || !seenDownloading || !job.UpdatedAt.After(initial.UpdatedAt) {
				t.Fatalf("download did not complete as expected: %+v, progress observed %t", job, seenDownloading)
			}
			dest := filepath.Join(library, "Movies", "Fight Club (1999)", "Fight Club (1999) [2160p].mkv")
			a, err := os.Stat(source)
			if err != nil {
				t.Fatal(err)
			}
			b, err := os.Stat(dest)
			if err != nil || os.SameFile(a, b) != (method == "hardlink") {
				t.Fatalf("expected %s archive, stat error %v", method, err)
			}
			body, err := os.ReadFile(dest)
			if err != nil || string(body) != "original movie" {
				t.Fatalf("archive body %q: %v", body, err)
			}
			restarted := newServer(s.settings, false, filepath.Join(filepath.Dir(s.jobs.path), "config.json")).routes(fstest.MapFS{})
			body = request(t, restarted, http.MethodGet, "/api/downloads", "", http.StatusOK)
			var history []Download
			if err := json.Unmarshal(body, &history); err != nil || len(history) != 1 || history[0].ID != job.ID || history[0].Status != "completed" {
				t.Fatalf("restart history: %s, %v", body, err)
			}
			fake.check()
		})
	}
}

type downloaderFixture struct {
	t         *testing.T
	dir, hash string
	mu        sync.Mutex
	events    []string
	logins    int
	polls     int
}

func (f *downloaderFixture) check() {
	f.t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	f.t.Logf("downloader fixture requests: %v", f.events)
	adds := 0
	for _, event := range f.events {
		if event == "/api/v2/torrents/add" || event == "torrent-add" {
			adds++
		}
	}
	if adds != 1 || f.polls != 2 {
		f.t.Errorf("downloader fixture requests: %v", f.events)
	}
}

func (f *downloaderFixture) qbittorrent(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, r.URL.Path)
	if r.Method == http.MethodPost && r.URL.Path == "/api/v2/auth/login" {
		f.logins++
		http.SetCookie(w, &http.Cookie{Name: "SID", Value: fmt.Sprint(f.logins), Path: "/"})
		fmt.Fprint(w, "Ok.")
		return
	}
	sid, err := r.Cookie("SID")
	if err != nil || sid.Value != fmt.Sprint(f.logins) {
		f.t.Error("qBittorrent request missing valid SID")
		http.Error(w, "SID required", http.StatusForbidden)
		return
	}
	switch r.Method + " " + r.URL.Path {
	case "POST /api/v2/torrents/add":
		file, _, err := r.FormFile("torrents")
		if err != nil {
			f.t.Error(err)
			http.Error(w, "file required", http.StatusBadRequest)
			return
		}
		defer file.Close()
		body, err := io.ReadAll(file)
		if err != nil || string(body) != testMetainfo || len(r.MultipartForm.Value) != 0 {
			f.t.Errorf("unexpected qBittorrent multipart: %q (%v), fields %v", body, err, r.MultipartForm.Value)
		}
		fmt.Fprint(w, "Ok.")
	case "GET /api/v2/torrents/info":
		if r.URL.Query().Get("hashes") != f.hash {
			f.t.Errorf("unexpected qBittorrent hash query: %q", r.URL.RawQuery)
		}
		if f.logins == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		f.polls++
		progress, state := .35, "downloading"
		if f.polls == 2 {
			progress, state = 1, "uploading"
		}
		fmt.Fprintf(w, `[{"hash":%q,"progress":%v,"state":%q,"save_path":%q}]`, f.hash, progress, state, f.dir)
	case "GET /api/v2/torrents/files":
		if r.URL.Query().Get("hash") != f.hash || f.polls != 2 {
			f.t.Errorf("unexpected qBittorrent file request: %q after %d polls", r.URL.RawQuery, f.polls)
		}
		fmt.Fprint(w, `[{"name":"original.mkv","progress":1},{"name":"partial.mkv","progress":0.5}]`)
	default:
		f.t.Errorf("unexpected qBittorrent request %s %s", r.Method, r.URL)
		w.WriteHeader(http.StatusBadRequest)
	}
}

func (f *downloaderFixture) transmission(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var request struct {
		Method    string
		Arguments json.RawMessage
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || r.Method != http.MethodPost || r.URL.Path != "/transmission/rpc" {
		f.t.Errorf("invalid Transmission request: %s %s %v", r.Method, r.URL.Path, err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	session := r.Header.Get("X-Transmission-Session-Id")
	if session == "" {
		w.Header().Set("X-Transmission-Session-Id", "session-1")
		w.WriteHeader(http.StatusConflict)
		return
	}
	if request.Method == "torrent-get" && session == "session-1" {
		w.Header().Set("X-Transmission-Session-Id", "session-2")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	f.events = append(f.events, request.Method)
	switch request.Method {
	case "torrent-add":
		var fields map[string]json.RawMessage
		err := json.Unmarshal(request.Arguments, &fields)
		if err != nil || string(fields["metainfo"]) != `"`+base64.StdEncoding.EncodeToString([]byte(testMetainfo))+`"` ||
			len(fields) != 2 || string(fields["paused"]) != "false" {
			f.t.Errorf("unexpected Transmission add arguments: %s, %v", request.Arguments, err)
		}
		fmt.Fprintf(w, `{"result":"success","arguments":{"torrent-added":{"hashString":%q}}}`, f.hash)
	case "torrent-get":
		var fields map[string][]string
		err := json.Unmarshal(request.Arguments, &fields)
		if err != nil || !slices.Equal(fields["ids"], []string{f.hash}) ||
			!slices.Contains(fields["fields"], "downloadDir") || !slices.Contains(fields["fields"], "files") ||
			session != "session-2" {
			f.t.Errorf("unexpected Transmission get arguments: %s, %v", request.Arguments, err)
		}
		f.polls++
		progress, status := .35, 4
		if f.polls == 2 {
			progress, status = 1, 6
		}
		fmt.Fprintf(w, `{"result":"success","arguments":{"torrents":[{"hashString":%q,"percentDone":%v,"status":%d,"downloadDir":%q,"files":[{"name":"original.mkv","length":14,"bytesCompleted":14}]}]}}`, f.hash, progress, status, f.dir)
	default:
		f.t.Errorf("unexpected Transmission method %q", request.Method)
		w.WriteHeader(http.StatusBadRequest)
	}
}

func TestSPAHistoryFallback(t *testing.T) {
	assets := fstest.MapFS{
		"index.html":    &fstest.MapFile{Data: []byte("<html>ez-movie</html>")},
		"assets/app.js": &fstest.MapFile{Data: []byte("app()")},
		"favicon.ico":   &fstest.MapFile{Data: []byte("icon")},
	}
	handler := newServer(config.Config{}, true, filepath.Join(t.TempDir(), "data", "config.json")).routes(assets)
	for _, path := range []string{"/", "/search?q=Fight+Club", "/card/movie/550", "/downloads", "/settings", "/setup"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK || w.Body.String() != "<html>ez-movie</html>" {
			t.Errorf("SPA route %s: %d %s", path, w.Code, w.Body)
		}
	}
	for path, content := range map[string]string{"/assets/app.js": "app()", "/favicon.ico": "icon"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK || w.Body.String() != content {
			t.Errorf("static file %s: %d %s", path, w.Code, w.Body)
		}
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/assets/missing.js", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("missing asset: %d %s", w.Code, w.Body)
	}
	for _, path := range []string{"/api", "/api/missing"} {
		request(t, handler, http.MethodGet, path, "", http.StatusNotFound)
	}
}

func TestDownloadFallsBackWhenPreferredTorrentUnavailable(t *testing.T) {
	library := t.TempDir()
	s := downloadFixture(t, config.Config{LibraryDir: library})
	preferred := candidate("123", "Fight Club 2160p", 25, "")
	alternate := candidate("456", "Fight Club 1080p", 10, "")
	s.media.search = func(context.Context, string, []string) ([]mteam.Torrent, error) {
		return []mteam.Torrent{preferred, alternate}, nil
	}
	s.media.profile = func(context.Context) (mteam.Profile, error) {
		return mteam.Profile{Uploaded: 100, Downloaded: 0}, nil
	}
	var attempted []string
	s.media.metainfo = func(_ context.Context, id string) ([]byte, error) {
		attempted = append(attempted, id)
		if id == "123" {
			return nil, &mteam.APIError{Code: "1"}
		}
		return []byte(testMetainfo), nil
	}
	hash := sha1.Sum([]byte(testInfo))
	fake := &downloaderFixture{t: t, dir: t.TempDir(), hash: hex.EncodeToString(hash[:])}
	upstream := httptest.NewServer(http.HandlerFunc(fake.qbittorrent))
	defer upstream.Close()
	s.settings.Downloader = config.Downloader{Type: "qbittorrent", Host: upstream.URL}

	handler := s.routes(fstest.MapFS{})
	request(t, handler, http.MethodPost, "/api/download", fightClubRequest, http.StatusAccepted)
	if len(attempted) < 2 || attempted[0] != "123" || attempted[len(attempted)-1] != "456" {
		t.Fatalf("expected fallback from 123 to 456, attempted %v", attempted)
	}
}

func TestQBittorrentJSONAddResponse(t *testing.T) {
	// qBittorrent 5.3 returns 200 with a JSON result object on success.
	s := downloadFixture(t, config.Config{})
	release := candidate("123", "Fight Club 2160p", 25, "")
	s.media.search = func(context.Context, string, []string) ([]mteam.Torrent, error) {
		return []mteam.Torrent{release}, nil
	}
	s.media.profile = func(context.Context) (mteam.Profile, error) {
		return mteam.Profile{Uploaded: 100, Downloaded: 0}, nil
	}
	s.media.metainfo = func(context.Context, string) ([]byte, error) {
		return []byte(testMetainfo), nil
	}
	hash := sha1.Sum([]byte(testInfo))
	fake := &downloaderFixture{t: t, dir: t.TempDir(), hash: hex.EncodeToString(hash[:])}
	jsonAdd := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v2/auth/login" {
			fmt.Fprint(w, "Ok.")
			return
		}
		if r.URL.Path == "/api/v2/torrents/add" {
			fmt.Fprint(w, `{"added_torrent_ids":["abc"],"failure_count":0,"pending_count":0,"success_count":1}`)
			return
		}
		fake.qbittorrent(w, r)
	}
	upstream := httptest.NewServer(http.HandlerFunc(jsonAdd))
	defer upstream.Close()
	s.settings.Downloader = config.Downloader{Type: "qbittorrent", Host: upstream.URL}

	handler := s.routes(fstest.MapFS{})
	request(t, handler, http.MethodPost, "/api/download", fightClubRequest, http.StatusAccepted)
}

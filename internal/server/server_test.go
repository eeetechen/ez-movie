package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"ezmovie/internal/config"
	"ezmovie/internal/mteam"
	"ezmovie/internal/tmdb"
)

func TestSettingsLifecycle(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "data", "config.json")
	defaults, setup, err := config.Load(configPath)
	if err != nil || !setup {
		t.Fatalf("load defaults: setup %t, %v", setup, err)
	}
	handler := newServer(defaults, setup, configPath).routes(fstest.MapFS{})
	var first configState
	reply := request(t, handler, http.MethodGet, "/api/config", "", http.StatusOK)
	if err := json.Unmarshal(reply, &first); err != nil || !first.SetupRequired ||
		first.Settings.MTeamKey == nil || *first.Settings.MTeamKey != defaults.Sites[config.MTeamSite].APIKey ||
		first.Settings.TMDBKey == nil || *first.Settings.TMDBKey != defaults.TMDBKey {
		t.Fatal("first launch did not prefill the default credentials")
	}

	qb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/auth/login":
			if r.Method != http.MethodPost || r.FormValue("username") != "media" || r.FormValue("password") != "test-secret" {
				_, _ = io.WriteString(w, "Fails.")
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "SID", Value: "test-session", Path: "/"})
			_, _ = io.WriteString(w, "Ok.")
		case "/api/v2/app/version":
			cookie, err := r.Cookie("SID")
			if r.Method != http.MethodGet || err != nil || cookie.Value != "test-session" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			_, _ = io.WriteString(w, "v5.0.0")
		default:
			http.NotFound(w, r)
		}
	}))
	defer qb.Close()

	original := `{"type":"qbittorrent","host":"` + qb.URL + `","username":"media"`
	connection := `{"downloader":` + original
	request(t, handler, http.MethodPost, "/api/config/test-downloader", connection+`,"password":"test-secret"}}`, http.StatusOK)
	if _, setup, err := config.Load(configPath); err != nil || !setup {
		t.Fatal("testing a connection wrote config")
	}
	settings := func(port string, downloader string) string {
		return `{"port":` + port + `,"libraryDir":"/media","language":"en","linkMethod":"copy","downloader":` + downloader + `}`
	}

	reply = request(t, handler, http.MethodPut, "/api/config",
		settings("3001", original+`,"password":"test-secret"}`), http.StatusOK)
	var saved configState
	if err := json.Unmarshal(reply, &saved); err != nil || saved.SetupRequired ||
		saved.RequiresRestart == nil || !*saved.RequiresRestart || saved.Settings.Downloader.Password != nil ||
		saved.Settings.MTeamKey != nil || saved.Settings.TMDBKey != nil {
		t.Fatal("saved settings response has incorrect flags or contains credentials")
	}
	request(t, handler, http.MethodPost, "/api/config/test-downloader", connection+"}}", http.StatusOK)
	request(t, handler, http.MethodPost, "/api/config/test-downloader", connection+`,"password":""}}`, http.StatusBadGateway)

	request(t, handler, http.MethodPut, "/api/config", settings("3000", original+"}"), http.StatusOK)
	stored, required, err := config.Load(configPath)
	if err != nil || required || stored.Sites[config.MTeamSite] != defaults.Sites[config.MTeamSite] || stored.TMDBKey != defaults.TMDBKey ||
		stored.Downloader.Password != "test-secret" {
		t.Fatal("omitted credentials were not preserved on disk")
	}

	request(t, handler, http.MethodPut, "/api/config", settings("3000", original+`,"password":""}`), http.StatusOK)
	stored, _, err = config.Load(configPath)
	if err != nil || stored.Downloader.Password != "" {
		t.Fatal("explicit empty password was not saved")
	}
}

func TestTrackerErrorAndDownloadValidation(t *testing.T) {
	store := newMediaStore("test", "test")
	store.search = func(context.Context, string, []string) ([]mteam.Torrent, error) {
		return nil, &mteam.APIError{Code: "1"}
	}
	handler := &server{media: store, setupRequired: true, jobs: newJobStore(filepath.Join(t.TempDir(), "downloads.json"))}
	check := func(handle http.HandlerFunc, target, body string, status int, code string) {
		t.Helper()
		response := request(t, handle, http.MethodPost, target, body, status)
		var result struct {
			Error struct{ Code string }
		}
		if err := json.Unmarshal(response, &result); err != nil || result.Error.Code != code {
			t.Fatalf("got %s, want %s", response, code)
		}
	}
	check(handler.search, "/api/search", `{"q":"Fight Club"}`, http.StatusBadGateway, "upstream_unavailable")
	check(handler.download, "/api/download", `{"cardId":"unknown"}`, http.StatusBadRequest, "invalid_request")
	check(handler.download, "/api/download", `{"cardId":"movie:550"}`, http.StatusConflict, "setup_required")

	handler.setupRequired = false
	ref := tmdb.Reference{Type: "movie", ID: 550}
	detail := tmdb.Detail{Reference: ref, Title: "Fight Club"}
	store.details[ref] = cachedDetail{detail, time.Now().Add(time.Minute)}
	store.search = func(context.Context, string, []string) ([]mteam.Torrent, error) {
		return nil, nil
	}
	check(handler.download, "/api/download", `{"cardId":"movie:550"}`, http.StatusConflict, "no_candidates")
	store.search = func(context.Context, string, []string) ([]mteam.Torrent, error) {
		return []mteam.Torrent{testTorrent("Fight Club", 100, 2, "FREE")}, nil
	}
	check(handler.download, "/api/download", `{"cardId":"movie:550"}`, http.StatusBadGateway, "downloader_unavailable")
	check(handler.download, "/api/download/confirm", `{"cardId":"movie:550"}`, http.StatusConflict, "confirmation_expired")
}

func TestDirectCardFiltersLiveCandidates(t *testing.T) {
	store := newMediaStore("test", "test")
	ref := tmdb.Reference{Type: "movie", ID: 550}
	store.details[ref] = cachedDetail{
		tmdb.Detail{Reference: ref, Title: "搏击俱乐部", OriginalTitle: "Fight Club", IMDb: "tt0137523", Date: "1999-10-15", Synopsis: "Synopsis"},
		time.Now().Add(time.Minute),
	}
	var queries []string
	store.search = func(_ context.Context, query string, categories []string) ([]mteam.Torrent, error) {
		queries = append(queries, query)
		if strings.Join(categories, ",") != "401,402,419,439" {
			return nil, errors.New("unexpected categories")
		}
		return []mteam.Torrent{
			{ID: "1", Name: "Fight Club 1999 2160p", IMDb: "https://www.imdb.com/title/tt0137523", Status: mteam.TorrentStatus{Seeders: 3, Status: "NORMAL"}},
			{ID: "2", Name: "Fight.Club.1999.BluRay"},
			{ID: "3", Name: "Fight Club 1999 alternate", IMDb: "tt1111111"},
			{ID: "4", Name: "Fight Club 2020 1080p"},
		}, nil
	}
	result, err := store.cardDetail(t.Context(), ref)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.candidates) != 2 || result.candidates[0].ID != "1" || result.candidates[1].ID != "2" ||
		result.detail.Synopsis == "" || SelectTorrent(result.candidates) == nil || len(queries) != 2 {
		t.Fatalf("unexpected detail %+v after queries %v", result, queries)
	}
}

func TestGroupTorrentsFuzzyTitle(t *testing.T) {
	groups := groupTorrents([]mteam.Torrent{
		{ID: "1", Name: "Fight Club (1999) 1080p", IMDb: "https://www.imdb.com/title/tt0137523/", Category: "419"},
		{ID: "2", Name: "Fight Club 1999 2160p", IMDb: "tt0137523", Category: "402"},
		{ID: "3", Name: "Fight.Club.1999.Blu-ray", Category: "419"},
		{ID: "4", Name: "Fight Club 2020 1080p", Category: "419"},
		{ID: "5", Name: "Fight_Club (2020) 2160p", Category: "402"},
		{ID: "6", Name: "Fight Club S01 720p", Category: "403"},
	})
	if len(groups) != 3 || groups[0].imdb != "tt0137523" || len(groups[0].candidates) != 3 ||
		len(groups[1].candidates) != 2 || groups[2].mediaType != "tv" {
		t.Fatalf("unexpected resolution groups: %+v", groups)
	}
}

func request(t *testing.T, handler http.Handler, method, target, body string, status int) []byte {
	t.Helper()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	handler.ServeHTTP(w, r)
	if w.Code != status || w.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("%s %s returned %d, body %s", method, target, w.Code, w.Body)
	}
	return w.Body.Bytes()
}

func TestPreferredIMDbReference(t *testing.T) {
	movie := tmdb.Reference{Type: "movie", ID: 1764494}
	tv := tmdb.Reference{Type: "tv", ID: 71906}
	if got := preferredReference([]tmdb.Reference{movie, tv}, "tv"); got != tv {
		t.Errorf("TV release resolved to %+v", got)
	}
	if got := preferredReference([]tmdb.Reference{tv, movie}, "movie"); got != movie {
		t.Errorf("movie release resolved to %+v", got)
	}
	if got := preferredReference([]tmdb.Reference{movie}, "tv"); got != movie {
		t.Errorf("single match resolved to %+v", got)
	}
}

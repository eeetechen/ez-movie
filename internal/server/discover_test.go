package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"ezmovie/internal/config"
	"ezmovie/internal/tmdb"
)

type testRoundTrip func(*http.Request) (*http.Response, error)

func (f testRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDiscoverUsesSnapshot(t *testing.T) {
	var feeds, searches, finds, details atomic.Int32
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/torrent/search":
			var input struct{ Keyword string }
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				http.Error(w, "bad search", http.StatusBadRequest)
				return
			}
			if input.Keyword == "" {
				feeds.Add(1)
			} else {
				searches.Add(1)
			}
			_, _ = io.WriteString(w, `{"code":"0","data":{"data":[
				{"id":"1","name":"Film 2001 1080p","category":"401","size":"100","imdb":"tt0000550",
				"status":{"seeders":"10","leechers":"0","timesCompleted":"1","status":"NORMAL"}}
			]}}`)
		case "/3/find/tt0000550":
			finds.Add(1)
			_, _ = io.WriteString(w, `{"movie_results":[{"id":550}]}`)
		case "/3/movie/550":
			details.Add(1)
			_, _ = io.WriteString(w, `{"title":"Film","imdb_id":"tt0000550","release_date":"2001-01-01"}`)
		default:
			t.Errorf("unexpected upstream path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer stub.Close()

	base, err := url.Parse(stub.URL)
	if err != nil {
		t.Fatal(err)
	}
	// Route both upstream clients to the fixture without changing their production URLs.
	transport := http.DefaultTransport
	http.DefaultTransport = testRoundTrip(func(r *http.Request) (*http.Response, error) {
		req := r.Clone(r.Context())
		req.URL.Scheme, req.URL.Host = base.Scheme, base.Host
		return transport.RoundTrip(req)
	})
	defer func() { http.DefaultTransport = transport }()

	path := filepath.Join(t.TempDir(), "config.json")
	cfg := config.Config{DiscoverInterval: time.Hour}
	s := newServer(cfg, true, path)
	handler := s.routes(fstest.MapFS{})
	first := request(t, handler, http.MethodGet, "/api/discover?max=6", "", http.StatusOK)
	var cards []tmdbCard
	if err := json.Unmarshal(first, &cards); err != nil || len(cards) != 1 || cards[0].CardID != "movie:550" {
		t.Fatalf("unexpected cold response %s", first)
	}
	firstCalls := [4]int32{feeds.Load(), searches.Load(), finds.Load(), details.Load()}
	if firstCalls != [4]int32{1, 0, 1, 1} {
		t.Fatalf("unexpected initial upstream call counts: %v", firstCalls)
	}
	second := request(t, handler, http.MethodGet, "/api/discover?max=20", "", http.StatusOK)
	restarted := newServer(cfg, true, path)
	afterRestart := request(t, restarted.routes(fstest.MapFS{}), http.MethodGet, "/api/discover", "", http.StatusOK)
	if calls := [4]int32{feeds.Load(), searches.Load(), finds.Load(), details.Load()}; firstCalls != calls {
		t.Fatalf("cached discover made upstream calls: before %v, after %v", firstCalls, calls)
	}
	if !slices.Equal(first, second) || !slices.Equal(first, afterRestart) {
		t.Fatal("cached responses differ from the cold snapshot")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(path), "cache", "discover.json")); err != nil {
		t.Fatal(err)
	}
	detail, err := restarted.media.detail(t.Context(), tmdb.Reference{Type: "movie", ID: 550})
	if err != nil || detail.Title != "Film" || details.Load() != 1 {
		t.Fatalf("TMDB detail was not restored from disk: %v", err)
	}

	request(t, handler, http.MethodPost, "/api/search", `{"q":"Film"}`, http.StatusOK)
	request(t, handler, http.MethodPost, "/api/search", `{"q":"Film"}`, http.StatusOK)
	if searches.Load() != 2 || details.Load() != 1 {
		t.Fatal("search should fetch fresh M-Team results and reuse TMDB details")
	}
	t.Log("cold discover: 3 upstream calls; warm discover and restart: 0; two searches: 2 live M-Team calls and 0 TMDB detail calls")
}

func TestStaleTMDBDetailServesWhileRefreshing(t *testing.T) {
	cached := tmdb.Detail{Reference: tmdb.Reference{Type: "movie", ID: 550}, Title: "Cached"}
	media := newMediaStore("fixture", "fixture")
	media.details[cached.Reference] = cachedDetail{cached, time.Now().Add(-time.Hour)}

	started, release := make(chan struct{}), make(chan struct{})
	transport := http.DefaultTransport
	http.DefaultTransport = testRoundTrip(func(r *http.Request) (*http.Response, error) {
		close(started)
		<-release
		w := httptest.NewRecorder()
		_, _ = io.WriteString(w, `{"title":"Refreshed"}`)
		return w.Result(), nil
	})
	defer func() { http.DefaultTransport = transport }()
	defer close(release)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	for range 2 {
		detail, err := media.detail(ctx, cached.Reference)
		if err != nil || detail != cached {
			t.Fatalf("could not serve stale detail: %v", err)
		}
	}
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("refresh did not start")
	}
	media.detailMu.Lock()
	load := media.detailLoads[cached.Reference]
	media.detailMu.Unlock()
	release <- struct{}{}
	<-load.done
	detail, err := media.detail(ctx, cached.Reference)
	if err != nil || detail.Title != "Refreshed" {
		t.Fatalf("could not serve refreshed detail: %v", err)
	}
}

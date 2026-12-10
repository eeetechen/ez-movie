package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"ezmovie/internal/config"
)

type server struct {
	mu               sync.RWMutex
	settings         config.Config
	setupRequired    bool
	listeningPort    int
	configPath       string
	imagesDir        string
	discoverInterval time.Duration
	media            *mediaStore
	jobs             *jobStore
	submissions      [64]sync.Mutex
	quotesMu         sync.Mutex
	quotes           map[string]confirmation
}

func New(assets fs.FS, settings config.Config, setupRequired bool, configPath string) http.Handler {
	s := newServer(settings, setupRequired, configPath)
	go s.prefetchDiscover(context.Background())
	return s.routes(assets)
}

func newServer(settings config.Config, setupRequired bool, configPath string) *server {
	dataDir := filepath.Dir(configPath)
	media := newMediaStore(settings.Sites[config.MTeamSite].APIKey, settings.TMDBKey)
	media.mediaCache = newMediaCache(filepath.Join(dataDir, "cache"))
	s := &server{
		settings: settings, setupRequired: setupRequired, listeningPort: settings.Port,
		configPath: configPath, imagesDir: filepath.Join(dataDir, "imgcache"),
		discoverInterval: settings.DiscoverInterval,
		media:            media,
		jobs:             newJobStore(filepath.Join(dataDir, "downloads.json")),
	}
	if s.discoverInterval <= 0 {
		s.discoverInterval = config.DefaultDiscoverInterval
	}
	if !setupRequired {
		s.jobs.resume(settings.Downloader)
	}
	return s
}

func (s *server) routes(assets fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/config", s.handleConfig)
	mux.HandleFunc("/api/config/test-downloader", method(http.MethodPost, s.testDownloader))
	mux.HandleFunc("/api/discover", method(http.MethodGet, s.discover))
	mux.HandleFunc("/api/search", method(http.MethodPost, s.search))
	mux.HandleFunc("/api/card/{tmdbType}/{tmdbId}", method(http.MethodGet, s.card))
	mux.HandleFunc("/api/img", method(http.MethodGet, s.image))
	mux.HandleFunc("/api/download", method(http.MethodPost, s.download))
	mux.HandleFunc("/api/download/confirm", method(http.MethodPost, s.download))
	mux.HandleFunc("/api/downloads", method(http.MethodGet, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, s.jobs.list())
	}))
	mux.HandleFunc("/api/health", method(http.MethodGet, s.health))
	apiNotFound := func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "API route not found.")
	}
	mux.HandleFunc("/api", apiNotFound)
	mux.HandleFunc("/api/", apiNotFound)
	mux.Handle("/", spaHandler(assets))
	return mux
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	setup := s.setupRequired
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, struct {
		Status        string `json:"status"`
		SetupRequired bool   `json:"setupRequired"`
	}{Status: "ok", SetupRequired: setup})
}

func (s *server) currentMedia() *mediaStore {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.media
}

func method(expected string, handle http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == expected || (expected == http.MethodGet && r.Method == http.MethodHead) {
			handle(w, r)
			return
		}
		allow := expected
		if expected == http.MethodGet {
			allow += ", HEAD"
		}
		methodNotAllowed(w, allow)
	}
}

func methodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed.")
}

func readJSON(w http.ResponseWriter, r *http.Request, value any) bool {
	reader := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	reader.DisallowUnknownFields()
	if err := reader.Decode(value); err == nil && reader.Decode(new(json.RawMessage)) == io.EOF {
		return true
	}
	writeError(w, http.StatusBadRequest, "invalid_request", "Send a valid JSON request.")
	return false
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	type apiError struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	writeJSON(w, status, struct {
		Error apiError `json:"error"`
	}{Error: apiError{Code: code, Message: message}})
}

func upstreamUnavailable(w http.ResponseWriter) {
	writeError(w, http.StatusBadGateway, "upstream_unavailable", "The media service is unavailable.")
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

var errMissingCard = errors.New("media card not found")

func spaHandler(assets fs.FS) http.Handler {
	static := http.FileServerFS(assets)
	return method(http.MethodGet, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && !strings.HasPrefix(r.URL.Path, "/assets/") && r.URL.Path != "/assets" {
			name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
			if _, err := fs.Stat(assets, name); errors.Is(err, fs.ErrNotExist) {
				r = r.Clone(r.Context())
				r.URL.Path, r.URL.RawPath = "/", ""
			}
		}
		static.ServeHTTP(w, r)
	})
}

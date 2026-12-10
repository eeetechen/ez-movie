package server

import (
	"maps"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"ezmovie/internal/config"
	"ezmovie/internal/downloader"
)

type downloaderInput struct {
	Type     string  `json:"type"`
	Host     string  `json:"host"`
	Username string  `json:"username"`
	Password *string `json:"password,omitempty"`
}

func (d downloaderInput) settings() config.Downloader {
	return config.Downloader{Type: d.Type, Host: d.Host, Username: d.Username}
}

func (d downloaderInput) valid() bool {
	if d.Type != "qbittorrent" && d.Type != "transmission" {
		return false
	}
	base, err := url.Parse(d.Host)
	if err != nil || base.Hostname() == "" || (base.Scheme != "http" && base.Scheme != "https") ||
		base.User != nil || base.ForceQuery || base.RawQuery != "" || strings.Contains(d.Host, "#") || strings.HasSuffix(base.Host, ":") {
		return false
	}
	if port := base.Port(); port != "" {
		value, err := strconv.Atoi(port)
		return err == nil && value >= 1 && value <= 65535
	}
	return true
}

type settingsInput struct {
	Port       int             `json:"port"`
	Downloader downloaderInput `json:"downloader"`
	LibraryDir string          `json:"libraryDir"`
	Language   string          `json:"language"`
	LinkMethod string          `json:"linkMethod"`
	MTeamKey   *string         `json:"mteamApiKey,omitempty"`
	TMDBKey    *string         `json:"tmdbApiKey,omitempty"`
}

type configState struct {
	SetupRequired   bool          `json:"setupRequired"`
	Settings        settingsInput `json:"settings"`
	RequiresRestart *bool         `json:"requiresRestart,omitempty"`
}

func configResponse(c config.Config, setupRequired bool, restart *bool) configState {
	view := settingsInput{
		Port: c.Port, LibraryDir: c.LibraryDir, Language: c.Language, LinkMethod: c.LinkMethod,
		Downloader: downloaderInput{Type: c.Downloader.Type, Host: c.Downloader.Host, Username: c.Downloader.Username},
	}
	if setupRequired {
		key := c.Sites[config.MTeamSite].APIKey
		view.MTeamKey, view.TMDBKey = &key, &c.TMDBKey
	}
	return configState{SetupRequired: setupRequired, Settings: view, RequiresRestart: restart}
}

func (s *server) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		s.mu.RLock()
		result := configResponse(s.settings, s.setupRequired, nil)
		s.mu.RUnlock()
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, result)
	case http.MethodPut:
		s.saveConfig(w, r)
	default:
		methodNotAllowed(w, "GET, HEAD, PUT")
	}
}

func (s *server) saveConfig(w http.ResponseWriter, r *http.Request) {
	var input settingsInput
	if !readJSON(w, r, &input) {
		return
	}
	if input.Port < 1 || input.Port > 65535 || !input.Downloader.valid() ||
		!filepath.IsAbs(input.LibraryDir) || strings.ContainsRune(input.LibraryDir, 0) ||
		(input.Language != "zh" && input.Language != "en") ||
		(input.LinkMethod != "copy" && input.LinkMethod != "hardlink") ||
		(input.MTeamKey != nil && strings.TrimSpace(*input.MTeamKey) == "") ||
		(input.TMDBKey != nil && strings.TrimSpace(*input.TMDBKey) == "") {
		writeError(w, http.StatusBadRequest, "invalid_request", "Check your settings and try again.")
		return
	}

	result, err := s.updateSettings(input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "Could not save the configuration.")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, result)
}

func (s *server) updateSettings(input settingsInput) (configState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current := s.settings
	next := current
	next.Port, next.LibraryDir = input.Port, input.LibraryDir
	next.Language, next.LinkMethod = input.Language, input.LinkMethod
	next.Downloader = input.Downloader.settings()
	next.Downloader.Password = current.Downloader.Password
	if input.Downloader.Password != nil {
		next.Downloader.Password = *input.Downloader.Password
	}
	if input.MTeamKey != nil {
		next.Sites = maps.Clone(current.Sites)
		if next.Sites == nil {
			next.Sites = make(map[string]config.Site)
		}
		next.Sites[config.MTeamSite] = config.Site{APIKey: strings.TrimSpace(*input.MTeamKey)}
	}
	if input.TMDBKey != nil {
		next.TMDBKey = strings.TrimSpace(*input.TMDBKey)
	}
	if err := config.Save(s.configPath, next); err != nil {
		return configState{}, err
	}
	s.settings, s.setupRequired = next, false
	mteamKey := next.Sites[config.MTeamSite].APIKey
	if mteamKey != current.Sites[config.MTeamSite].APIKey || next.TMDBKey != current.TMDBKey {
		s.media = newMediaStore(mteamKey, next.TMDBKey)
	}
	restart := next.Port != s.listeningPort
	return configResponse(next, false, &restart), nil
}

func (s *server) testDownloader(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Downloader downloaderInput `json:"downloader"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if !input.Downloader.valid() {
		writeError(w, http.StatusBadRequest, "invalid_request", "Enter a valid downloader connection.")
		return
	}
	connection := input.Downloader.settings()
	if input.Downloader.Password != nil {
		connection.Password = *input.Downloader.Password
	} else {
		s.mu.RLock()
		saved := s.settings.Downloader
		s.mu.RUnlock()
		if saved.Type == connection.Type && saved.Host == connection.Host && saved.Username == connection.Username {
			connection.Password = saved.Password
		}
	}

	if err := downloader.TestConnection(r.Context(), connection); err != nil {
		writeError(w, http.StatusBadGateway, "downloader_unavailable", "Could not connect to the downloader.")
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Connected bool `json:"connected"`
	}{Connected: true})
}

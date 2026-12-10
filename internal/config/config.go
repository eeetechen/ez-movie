package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Port       int             `json:"port"`
	Downloader Downloader      `json:"downloader"`
	LibraryDir string          `json:"libraryDir"`
	Language   string          `json:"language"`
	LinkMethod string          `json:"linkMethod"`
	Sites      map[string]Site `json:"sites"`
	TMDBKey    string          `json:"tmdbApiKey"`
}

const MTeamSite = "mteam"

type Site struct {
	APIKey string `json:"apiKey"`
}

type Downloader struct {
	Type     string `json:"type"`
	Host     string `json:"host"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// Load returns the configuration and whether this is a first launch.
func Load(path string) (Config, bool, error) {
	defaults := Config{
		Port:       3000,
		Downloader: Downloader{Type: "qbittorrent"},
		LinkMethod: "hardlink",
		TMDBKey:    defaultTMDBKey,
	}
	body, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		defaults.Sites = map[string]Site{MTeamSite: {APIKey: defaultMTeamKey}}
		return defaults, true, nil
	}
	if err != nil {
		return Config{}, false, fmt.Errorf("read config: %w", err)
	}

	saved := &struct {
		Config
		LegacyMTeamKey *string `json:"mteamApiKey"`
	}{Config: defaults}
	if err := json.Unmarshal(body, &saved); err != nil {
		// Type errors can contain field values. Keep credentials out of startup logs.
		return Config{}, false, errors.New("config contains invalid JSON or field types")
	}
	if saved == nil {
		return Config{}, false, errors.New("config must be a JSON object")
	}
	if saved.Port < 1 || saved.Port > 65535 {
		return Config{}, false, errors.New("config port must be between 1 and 65535")
	}
	if saved.Sites == nil {
		saved.Sites = make(map[string]Site)
	}
	if _, ok := saved.Sites[MTeamSite]; !ok {
		key := defaultMTeamKey
		if saved.LegacyMTeamKey != nil {
			key = *saved.LegacyMTeamKey
		}
		saved.Sites[MTeamSite] = Site{APIKey: key}
	}
	return saved.Config, false, nil
}

// Save atomically replaces the configuration with a private file.
func Save(path string, settings Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".config-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(settings)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

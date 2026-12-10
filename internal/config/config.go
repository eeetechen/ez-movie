package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Config struct {
	Port             int             `json:"port"`
	Downloader       Downloader      `json:"downloader"`
	LibraryDir       string          `json:"libraryDir"`
	Language         string          `json:"language"`
	LinkMethod       string          `json:"linkMethod"`
	Sites            map[string]Site `json:"sites"`
	TMDBKey          string          `json:"tmdbApiKey"`
	DiscoverInterval time.Duration   `json:"discoverInterval,omitempty"`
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
	kind, _ := os.LookupEnv("EZ_MOVIE_DOWNLOADER_TYPE")
	settings, firstLaunch, err := loadFile(path, kind)
	if err != nil {
		return Config{}, false, err
	}
	settings, err = settings.WithEnv()
	return settings, firstLaunch, err
}

// LoadFile reads the editable settings layer for a settings update.
func LoadFile(path string) (Config, bool, error) {
	return loadFile(path, "")
}

func loadFile(path, envDownloaderType string) (Config, bool, error) {
	defaults := Config{
		Port:             3000,
		LinkMethod:       "hardlink",
		TMDBKey:          defaultTMDBKey,
		DiscoverInterval: DefaultDiscoverInterval,
	}
	body, err := os.ReadFile(path)
	firstLaunch := errors.Is(err, os.ErrNotExist)
	if err != nil && !firstLaunch {
		return Config{}, false, fmt.Errorf("read config: %w", err)
	}
	if firstLaunch {
		body = []byte("{}")
	}

	saved := &struct {
		Config
		Downloader     json.RawMessage `json:"downloader"`
		LegacyMTeamKey *string         `json:"mteamApiKey"`
	}{Config: defaults}
	if err := json.Unmarshal(body, &saved); err != nil {
		// Type errors can contain field values. Keep credentials out of startup logs.
		return Config{}, false, errors.New("config contains invalid JSON or field types")
	}
	if saved == nil {
		return Config{}, false, errors.New("config must be a JSON object")
	}
	downloaderType := Downloader{Type: "qbittorrent"}
	if len(saved.Downloader) != 0 && json.Unmarshal(saved.Downloader, &downloaderType) != nil {
		return Config{}, false, errors.New("config contains invalid downloader fields")
	}
	kind := downloaderType.Type
	if envDownloaderType != "" {
		kind = envDownloaderType
	}
	saved.Config.Downloader = DefaultDownloader(kind)
	if len(saved.Downloader) != 0 && json.Unmarshal(saved.Downloader, &saved.Config.Downloader) != nil {
		return Config{}, false, errors.New("config contains invalid downloader fields")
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
	return saved.Config, firstLaunch, nil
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

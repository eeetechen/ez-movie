package config

import (
	"fmt"
	"maps"
	"os"
	"strconv"
	"time"
)

// WithEnv applies the process environment to the file settings. Empty downloader
// credentials are meaningful, for example with an unauthenticated Transmission.
func (c Config) WithEnv() (Config, error) {
	if value, ok := os.LookupEnv("EZ_MOVIE_PORT"); ok {
		port, err := strconv.Atoi(value)
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("EZ_MOVIE_PORT must be between 1 and 65535")
		}
		c.Port = port
	}
	if c.Port < 1 || c.Port > 65535 {
		return Config{}, fmt.Errorf("config port must be between 1 and 65535")
	}
	if value, ok := os.LookupEnv("EZ_MOVIE_DISCOVER_INTERVAL"); ok {
		interval, err := time.ParseDuration(value)
		if err != nil || interval <= 0 {
			return Config{}, fmt.Errorf("EZ_MOVIE_DISCOVER_INTERVAL must be a positive duration")
		}
		c.DiscoverInterval = interval
	}
	if c.DiscoverInterval <= 0 {
		return Config{}, fmt.Errorf("config discover interval must be positive")
	}
	for _, field := range []struct {
		name string
		dest *string
	}{
		{"LIBRARY_DIR", &c.LibraryDir},
		{"LINK_METHOD", &c.LinkMethod},
		{"LANGUAGE", &c.Language},
		{"TMDB_API_KEY", &c.TMDBKey},
		{"DOWNLOADER_TYPE", &c.Downloader.Type},
		{"DOWNLOADER_HOST", &c.Downloader.Host},
		{"DOWNLOADER_USERNAME", &c.Downloader.Username},
		{"DOWNLOADER_PASSWORD", &c.Downloader.Password},
	} {
		if value, ok := os.LookupEnv("EZ_MOVIE_" + field.name); ok {
			*field.dest = value
		}
	}
	if c.Downloader.Type != "qbittorrent" && c.Downloader.Type != "transmission" {
		return Config{}, fmt.Errorf("downloader type must be qbittorrent or transmission")
	}
	if c.LinkMethod != "hardlink" && c.LinkMethod != "copy" {
		return Config{}, fmt.Errorf("link method must be hardlink or copy")
	}
	if c.Language != "" && c.Language != "zh" && c.Language != "en" {
		return Config{}, fmt.Errorf("language must be zh or en")
	}
	if value, ok := os.LookupEnv("EZ_MOVIE_MTEAM_API_KEY"); ok {
		c.Sites = maps.Clone(c.Sites)
		c.Sites[MTeamSite] = Site{APIKey: value}
	}
	return c, nil
}

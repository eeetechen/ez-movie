package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadSiteSettings(t *testing.T) {
	for _, tc := range []struct {
		name, body, key string
	}{
		{"legacy", `{"mteamApiKey":"legacy","sites":{"other":{"apiKey":"keep"}}}`, "legacy"},
		{"site takes precedence", `{"mteamApiKey":"old","sites":{"mteam":{"apiKey":"new"},"other":{"apiKey":"keep"}}}`, "new"},
		{"default", `{"sites":{"other":{"apiKey":"keep"}}}`, defaultMTeamKey},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tc.body), 0600); err != nil {
				t.Fatal(err)
			}
			settings, setup, err := Load(path)
			if err != nil || setup || settings.Sites[MTeamSite].APIKey != tc.key || settings.Sites["other"].APIKey != "keep" {
				t.Fatalf("incorrect loaded site settings (setup=%t): %v", setup, err)
			}
			if err := Save(path, settings); err != nil {
				t.Fatal(err)
			}
			saved, setup, err := Load(path)
			if err != nil || setup || saved.Sites[MTeamSite] != settings.Sites[MTeamSite] || saved.Sites["other"] != settings.Sites["other"] {
				t.Fatalf("incorrect saved site settings (setup=%t): %v", setup, err)
			}
		})
	}
}

func TestLoadEnvironmentPrecedence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	body := `{
		"port":3100, "libraryDir":"/file", "language":"zh", "linkMethod":"copy",
		"downloader":{"type":"qbittorrent","host":"http://file:8080","username":"file","password":"file-password"},
		"tmdbApiKey":"file-tmdb", "sites":{"mteam":{"apiKey":"file-mteam"}}, "discoverInterval":60000000000
	}`
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	variables := map[string]string{
		"PORT": "3200", "LIBRARY_DIR": "/env", "LANGUAGE": "en", "LINK_METHOD": "hardlink",
		"DOWNLOADER_TYPE": "transmission", "DOWNLOADER_HOST": "http://env:9091",
		"DOWNLOADER_USERNAME": "", "DOWNLOADER_PASSWORD": "",
		"TMDB_API_KEY": "env-tmdb", "MTEAM_API_KEY": "env-mteam", "DISCOVER_INTERVAL": "5m",
	}
	for name, value := range variables {
		name = "EZ_MOVIE_" + name
		t.Setenv(name, value)
	}
	settings, firstLaunch, err := Load(path)
	if err != nil || firstLaunch {
		t.Fatalf("load with environment: first launch=%t, %v", firstLaunch, err)
	}
	if settings.Port != 3200 || settings.LibraryDir != "/env" || settings.Language != "en" ||
		settings.LinkMethod != "hardlink" || settings.TMDBKey != "env-tmdb" ||
		settings.Sites[MTeamSite].APIKey != "env-mteam" || settings.DiscoverInterval != 5*time.Minute ||
		settings.Downloader != (Downloader{Type: "transmission", Host: "http://env:9091"}) {
		t.Fatal("environment did not override all file settings")
	}
	for name := range variables {
		if err := os.Unsetenv("EZ_MOVIE_" + name); err != nil {
			t.Fatal(err)
		}
	}
	settings, firstLaunch, err = Load(path)
	if err != nil || firstLaunch {
		t.Fatalf("load without environment: first launch=%t, %v", firstLaunch, err)
	}
	if settings.Port != 3100 || settings.LibraryDir != "/file" || settings.Language != "zh" ||
		settings.LinkMethod != "copy" || settings.TMDBKey != "file-tmdb" ||
		settings.Sites[MTeamSite].APIKey != "file-mteam" || settings.DiscoverInterval != time.Minute ||
		settings.Downloader != (Downloader{Type: "qbittorrent", Host: "http://file:8080", Username: "file", Password: "file-password"}) {
		t.Fatal("unsetting the environment did not restore file settings")
	}
}

func TestDownloaderDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	cfg, setup, err := Load(path)
	if err != nil || !setup || cfg.Downloader != (Downloader{
		Type: "qbittorrent", Host: "http://qbittorrent:8080", Username: "admin", Password: "ezmovie2026",
	}) {
		t.Fatalf("incorrect first-launch qBittorrent defaults: setup=%t, %v", setup, err)
	}
	t.Setenv("EZ_MOVIE_DOWNLOADER_TYPE", "transmission")
	cfg, setup, err = Load(path)
	if err != nil || !setup || cfg.Downloader != (Downloader{Type: "transmission", Host: "http://transmission:9091"}) {
		t.Fatalf("incorrect first-launch Transmission defaults: setup=%t, %v", setup, err)
	}
}

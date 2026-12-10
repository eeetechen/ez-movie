package config

import (
	"os"
	"path/filepath"
	"testing"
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

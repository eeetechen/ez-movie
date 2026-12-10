package config

import "time"

const (
	defaultMTeamKey = "d018e137-a871-4185-884a-7b30c4d7f513"
	defaultTMDBKey  = "5af1f06f49782f4b92e6c58f350cdc4a"
)

const DefaultDiscoverInterval = 30 * time.Minute

func DefaultDownloader(kind string) Downloader {
	if kind == "transmission" {
		return Downloader{Type: kind, Host: "http://transmission:9091"}
	}
	return Downloader{Type: "qbittorrent", Host: "http://qbittorrent:8080", Username: "admin", Password: "ezmovie2026"}
}

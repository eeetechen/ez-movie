package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"ezmovie/internal/config"
	"ezmovie/internal/server"
)

//go:embed all:dist
var webAssets embed.FS

func main() {
	configPath := os.Getenv("EZ_MOVIE_DATA_DIR")
	if configPath == "" {
		configPath = "data"
	}
	configPath = filepath.Join(configPath, "config.json")
	settings, setupRequired, err := config.Load(configPath)
	if err != nil {
		log.Fatal(err)
	}
	assets, err := fs.Sub(webAssets, "dist")
	if err != nil {
		log.Fatal(err)
	}

	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", settings.Port),
		Handler:           server.New(assets, settings, setupRequired, configPath),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("ez-movie listening on %s (setup required: %t)", httpServer.Addr, setupRequired)
	log.Fatal(httpServer.ListenAndServe())
}

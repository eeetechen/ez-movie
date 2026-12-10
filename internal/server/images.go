package server

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"ezmovie/internal/tmdb"
)

const imageTTL = 7 * 24 * time.Hour

func (s *server) image(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if !tmdb.ValidImagePath(path) {
		writeError(w, http.StatusBadRequest, "invalid_request", "Enter a valid image path.")
		return
	}
	now := time.Now()
	s.cleanImages(now)
	cachePath := filepath.Join(s.imagesDir, fmt.Sprintf("%x.img", sha256.Sum256([]byte(path))))
	var body []byte
	var contentType string
	if info, err := os.Stat(cachePath); err == nil && now.Sub(info.ModTime()) < imageTTL {
		if cached, err := os.ReadFile(cachePath); err == nil {
			body, contentType = cached, http.DetectContentType(cached)
		}
	}
	if !strings.HasPrefix(contentType, "image/") {
		var err error
		body, err = s.currentMedia().tmdb.GetImage(r.Context(), path)
		switch {
		case errors.Is(err, tmdb.ErrNotFound):
			writeError(w, http.StatusNotFound, "not_found", "Image not found.")
			return
		case err != nil:
			upstreamUnavailable(w)
			return
		}
		contentType = http.DetectContentType(body)
		if !strings.HasPrefix(contentType, "image/") {
			upstreamUnavailable(w)
			return
		}
		saveImage(cachePath, body)
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.Header().Set("Cache-Control", "public, max-age=86400")
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

func (s *server) cleanImages(now time.Time) {
	entries, err := os.ReadDir(s.imagesDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".img") || !entry.Type().IsRegular() {
			continue
		}
		if info, err := entry.Info(); err == nil && now.Sub(info.ModTime()) >= imageTTL {
			_ = os.Remove(filepath.Join(s.imagesDir, entry.Name()))
		}
	}
}

func saveImage(path string, body []byte) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return
	}
	file, err := os.CreateTemp(dir, ".image-*")
	if err != nil {
		return
	}
	defer os.Remove(file.Name())
	_, err = file.Write(body)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		_ = os.Rename(file.Name(), path)
	}
}

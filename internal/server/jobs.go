package server

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"ezmovie/internal/config"
	"ezmovie/internal/downloader"
	"ezmovie/internal/library"
)

const jobPollInterval = 2 * time.Second

type downloadError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Download struct {
	ID          string         `json:"id"`
	CardID      string         `json:"cardId"`
	Title       string         `json:"title"`
	TorrentName string         `json:"torrentName"`
	Progress    float64        `json:"progress"`
	Status      string         `json:"status"`
	LinkMethod  *string        `json:"linkMethod"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	Error       *downloadError `json:"error"`
}

type jobRecord struct {
	Download
	Archive        library.Archive `json:"archive"`
	DownloaderType string          `json:"downloaderType"`
	DownloaderHost string          `json:"downloaderHost"`
	RemoteID       string          `json:"remoteId"`
}

type jobStore struct {
	mu      sync.Mutex
	path    string
	records map[string]jobRecord
}

func newJobStore(path string) *jobStore {
	store := &jobStore{path: path, records: make(map[string]jobRecord)}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return store
	}
	var records []jobRecord
	if err == nil {
		err = json.Unmarshal(data, &records)
	}
	if err != nil {
		log.Printf("Read download history: %v", err)
		return store
	}
	for _, job := range records {
		if job.CardID != "" {
			store.records[job.CardID] = job
		}
	}
	return store
}

func (s *jobStore) get(cardID string) (Download, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	job, ok := s.records[cardID]
	return job.Download, ok
}

func (s *jobStore) list() []Download {
	s.mu.Lock()
	defer s.mu.Unlock()
	downloads := make([]Download, 0, len(s.records))
	for _, job := range s.records {
		downloads = append(downloads, job.Download)
	}
	slices.SortFunc(downloads, func(a, b Download) int {
		if order := b.CreatedAt.Compare(a.CreatedAt); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})
	return downloads
}

func (s *jobStore) add(card tmdbCard, archive library.Archive, settings config.Downloader, remoteID string) jobRecord {
	now := time.Now().UTC()
	job := jobRecord{
		Download: Download{
			ID: "download-" + rand.Text(), CardID: card.CardID, Title: card.Title,
			TorrentName: archive.Torrent, Status: "queued", CreatedAt: now, UpdatedAt: now,
		},
		Archive: archive, DownloaderType: settings.Type, DownloaderHost: settings.Host, RemoteID: remoteID,
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records[job.CardID] = job
	s.persist()
	return job
}

func (s *jobStore) update(cardID, status string, progress float64, method *string, problem *downloadError) {
	s.mu.Lock()
	defer s.mu.Unlock()
	job := s.records[cardID]
	if job.Status == status && job.Progress == progress && job.LinkMethod == method && job.Error == problem {
		return
	}
	job.Status, job.Progress, job.LinkMethod, job.Error = status, progress, method, problem
	job.UpdatedAt = time.Now().UTC()
	s.records[cardID] = job
	s.persist()
}

func (s *jobStore) persist() {
	if err := s.writeSnapshot(); err != nil {
		log.Printf("Save download history: %v", err)
	}
}

func (s *jobStore) writeSnapshot() error {
	records := make([]jobRecord, 0, len(s.records))
	for _, job := range s.records {
		records = append(records, job)
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".downloads-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(records)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), s.path)
}

func (s *jobStore) resume(settings config.Downloader) {
	// Called during startup, before the HTTP handler is published.
	pending := make([]jobRecord, 0)
	for _, job := range s.records {
		switch job.Status {
		case "queued", "downloading", "organizing":
			pending = append(pending, job)
		}
	}
	for _, job := range pending {
		if job.RemoteID == "" || job.DownloaderType != settings.Type || job.DownloaderHost != settings.Host {
			s.failDownload(job.CardID, job.Progress, "The original downloader configuration is unavailable.")
			continue
		}
		client, err := downloader.New(settings)
		if err != nil {
			s.failDownload(job.CardID, job.Progress, "The original downloader configuration is unavailable.")
			continue
		}
		go s.poll(job, client, jobPollInterval)
	}
}

func (s *jobStore) failDownload(cardID string, progress float64, message string) {
	s.update(cardID, "failed", progress, nil, &downloadError{Code: "download_failed", Message: message})
}

func (s *jobStore) poll(job jobRecord, client downloader.Client, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	progress := job.Progress
	var failedPolls int
	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		status, err := client.Poll(ctx, job.RemoteID)
		cancel()
		if err != nil {
			failedPolls++
			if failedPolls >= 3 {
				log.Printf("Poll download %s: %v", job.ID, err)
				s.failDownload(job.CardID, progress, "The downloader could not report the download status.")
				return
			}
			continue
		}
		failedPolls = 0
		if !status.Complete {
			progress = min(max(status.Progress, 0), 100)
			s.update(job.CardID, "downloading", progress, nil, nil)
			continue
		}

		s.update(job.CardID, "organizing", 100, nil, nil)
		method, err := library.Organize(job.Archive, status.Directory, status.Files)
		if err != nil {
			log.Printf("Organize download %s: %v", job.ID, err)
			s.update(job.CardID, "failed", 100, nil, &downloadError{
				Code: "organize_failed", Message: "Could not organize the downloaded files.",
			})
			return
		}
		s.update(job.CardID, "completed", 100, &method, nil)
		return
	}
}

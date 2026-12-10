package server

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"ezmovie/internal/tmdb"
)

const detailTTL = 7 * 24 * time.Hour

type mediaCache struct {
	dir string

	detailMu    sync.Mutex
	details     map[tmdb.Reference]cachedDetail
	detailLoads map[tmdb.Reference]*detailLoad
	detailRetry map[tmdb.Reference]time.Time

	discoverMu   sync.Mutex
	snapshot     discoverSnapshot
	discoverLoad *discoverLoad
	discoverErr  error
	discoverAt   time.Time
}

type cachedDetail struct {
	detail  tmdb.Detail
	expires time.Time
}

type detailLoad struct {
	done   chan struct{}
	detail tmdb.Detail
	err    error
}

func newMediaCache(dir string) *mediaCache {
	c := &mediaCache{
		dir:         dir,
		details:     make(map[tmdb.Reference]cachedDetail),
		detailLoads: make(map[tmdb.Reference]*detailLoad),
		detailRetry: make(map[tmdb.Reference]time.Time),
	}
	var snapshot discoverSnapshot
	if !c.readJSON("discover.json", &snapshot).IsZero() && !snapshot.FetchedAt.IsZero() && snapshot.Cards != nil {
		c.snapshot = snapshot
	}
	return c
}

func (s *mediaStore) detail(ctx context.Context, ref tmdb.Reference) (tmdb.Detail, error) {
	filename := filepath.Join("tmdb", ref.Type+"-"+strconv.Itoa(ref.ID)+".json")
	now := time.Now()
	s.detailMu.Lock()
	cached, ok := s.details[ref]
	if !ok {
		var detail tmdb.Detail
		if modified := s.readJSON(filename, &detail); !modified.IsZero() && detail.Reference == ref && detail.Title != "" {
			cached = cachedDetail{detail, modified.Add(detailTTL)}
			s.details[ref], ok = cached, true
		}
	}
	load := s.detailLoads[ref]
	if load == nil && (!ok || (!now.Before(cached.expires) && !now.Before(s.detailRetry[ref]))) {
		load = &detailLoad{done: make(chan struct{})}
		s.detailLoads[ref] = load
		go s.loadDetail(ref, filename, load)
	}
	s.detailMu.Unlock()

	if ok {
		return cached.detail, nil
	}
	select {
	case <-ctx.Done():
		return tmdb.Detail{}, ctx.Err()
	case <-load.done:
		return load.detail, load.err
	}
}

func (s *mediaStore) loadDetail(ref tmdb.Reference, filename string, load *detailLoad) {
	ctx, cancel := context.WithTimeout(context.Background(), mediaRequestTimeout)
	defer cancel()
	if ref.Type == "movie" {
		load.detail, load.err = s.tmdb.MovieDetail(ctx, ref.ID)
	} else {
		load.detail, load.err = s.tmdb.TVDetail(ctx, ref.ID)
	}
	if load.err == nil {
		s.writeJSON(filename, load.detail)
	}
	s.detailMu.Lock()
	defer s.detailMu.Unlock()
	if load.err == nil {
		s.details[ref] = cachedDetail{load.detail, time.Now().Add(detailTTL)}
		delete(s.detailRetry, ref)
	} else if _, ok := s.details[ref]; ok {
		s.detailRetry[ref] = time.Now().Add(time.Minute)
	}
	delete(s.detailLoads, ref)
	close(load.done)
}

func (c *mediaCache) readJSON(name string, target any) time.Time {
	if c.dir == "" {
		return time.Time{}
	}
	file, err := os.Open(filepath.Join(c.dir, name))
	if err != nil {
		return time.Time{}
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || json.NewDecoder(file).Decode(target) != nil {
		return time.Time{}
	}
	return info.ModTime()
}

func (c *mediaCache) writeJSON(name string, value any) {
	if c.dir == "" {
		return
	}
	if err := writeCacheJSON(filepath.Join(c.dir, name), value); err != nil {
		log.Printf("write media cache: %v", err)
	}
}

func writeCacheJSON(path string, value any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".cache-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(value)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

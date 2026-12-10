package server

import (
	"context"
	"math/rand/v2"
	"slices"
	"time"
)

const discoverPoolSize = 40

type discoverSnapshot struct {
	FetchedAt time.Time  `json:"fetchedAt"`
	Cards     []tmdbCard `json:"cards"`
}

type discoverLoad struct {
	done chan struct{}
	err  error
}

func (s *server) prefetchDiscover(ctx context.Context) {
	for ctx.Err() == nil {
		media := s.currentMedia()
		media.discoverMu.Lock()
		next := media.nextDiscover(s.discoverInterval)
		if !time.Now().Before(next) {
			load := media.refreshDiscover()
			media.discoverMu.Unlock()
			select {
			case <-ctx.Done():
				return
			case <-load.done:
			}
			continue
		}
		media.discoverMu.Unlock()
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (s *mediaStore) discoverCards(ctx context.Context, interval time.Duration, limit int) ([]tmdbCard, error) {
	s.discoverMu.Lock()
	cards := s.snapshot.Cards
	if cards == nil {
		if time.Now().Before(s.nextDiscover(interval)) {
			err := s.discoverErr
			s.discoverMu.Unlock()
			return nil, err
		}
		load := s.refreshDiscover()
		s.discoverMu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-load.done:
			if load.err != nil {
				return nil, load.err
			}
		}
		s.discoverMu.Lock()
		cards = s.snapshot.Cards
	}
	s.discoverMu.Unlock()
	sample := slices.Clone(cards)
	rand.Shuffle(len(sample), func(i, j int) { sample[i], sample[j] = sample[j], sample[i] })
	return sample[:min(limit, len(sample))], nil
}

// Caller holds discoverMu.
func (s *mediaStore) nextDiscover(interval time.Duration) time.Time {
	if s.discoverErr != nil {
		return s.discoverAt.Add(min(interval, 15*time.Second))
	}
	return s.snapshot.FetchedAt.Add(interval)
}

// Caller holds discoverMu. The shared fetch outlives any individual request.
func (s *mediaStore) refreshDiscover() *discoverLoad {
	if s.discoverLoad != nil {
		return s.discoverLoad
	}
	load := &discoverLoad{done: make(chan struct{})}
	s.discoverLoad = load
	go func() {
		groups, err := s.findCards(context.Background(), "", discoverPoolSize)
		var snapshot discoverSnapshot
		if err == nil {
			snapshot = discoverSnapshot{FetchedAt: time.Now(), Cards: make([]tmdbCard, 0, len(groups))}
			for _, group := range groups {
				snapshot.Cards = append(snapshot.Cards, makeCard(group.detail))
			}
			s.writeJSON("discover.json", snapshot)
		}
		s.discoverMu.Lock()
		defer s.discoverMu.Unlock()
		if err == nil {
			s.snapshot = snapshot
		}
		load.err, s.discoverErr, s.discoverAt = err, err, time.Now()
		s.discoverLoad = nil
		close(load.done)
	}()
	return load
}

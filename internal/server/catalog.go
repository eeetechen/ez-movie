package server

import (
	"context"
	"errors"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"ezmovie/internal/mteam"
	"ezmovie/internal/tmdb"
)

var (
	movieCategories = []string{"401", "402", "419", "439"}
	tvCategories    = []string{"403", "404", "405"}
	mediaCategories = slices.Concat(movieCategories, tvCategories)
	imdbID          = regexp.MustCompile(`tt[0-9]+`)
	numericID       = regexp.MustCompile(`^[0-9]+$`)
	releaseMarkers  = regexp.MustCompile(`(?i)\b(?:18[89][0-9]|19[0-9]{2}|20[0-9]{2}|s[0-9]{1,3}(?:e[0-9]{1,3})?|[0-9]{3,4}[pi]|4k|uhd|blu[ ._-]?ray|web[ ._-]?(?:dl|rip)|hdtv)\b`)
)

const (
	mediaTTL            = 15 * time.Minute
	mediaRequestTimeout = 30 * time.Second
)

type trackerSearch func(context.Context, string, []string) ([]mteam.Torrent, error)

type mediaStore struct {
	search   trackerSearch
	profile  func(context.Context) (mteam.Profile, error)
	metainfo func(context.Context, string) ([]byte, error)
	tmdb     *tmdb.Client
	mu       sync.Mutex
	details  map[tmdb.Reference]cachedDetail
}

type cachedDetail struct {
	detail  tmdb.Detail
	expires time.Time
}

func newMediaStore(mteamKey, tmdbKey string) *mediaStore {
	tracker := mteam.NewClient(mteamKey)
	return &mediaStore{
		search: func(ctx context.Context, title string, categories []string) ([]mteam.Torrent, error) {
			return tracker.WithContext(ctx).Search(title, categories, 1)
		},
		profile: func(ctx context.Context) (mteam.Profile, error) {
			return tracker.WithContext(ctx).MemberProfile()
		},
		metainfo: func(ctx context.Context, id string) ([]byte, error) {
			return tracker.WithContext(ctx).DownloadTorrent(id)
		},
		tmdb: tmdb.NewClient(tmdbKey), details: make(map[tmdb.Reference]cachedDetail),
	}
}

func (s *mediaStore) detail(ctx context.Context, ref tmdb.Reference) (tmdb.Detail, error) {
	s.mu.Lock()
	cached, ok := s.details[ref]
	s.mu.Unlock()
	if ok && time.Now().Before(cached.expires) {
		return cached.detail, nil
	}

	var detail tmdb.Detail
	var err error
	if ref.Type == "movie" {
		detail, err = s.tmdb.MovieDetail(ctx, ref.ID)
	} else {
		detail, err = s.tmdb.TVDetail(ctx, ref.ID)
	}
	if err != nil {
		return tmdb.Detail{}, err
	}
	now := time.Now()
	s.mu.Lock()
	for ref, entry := range s.details {
		if !now.Before(entry.expires) {
			delete(s.details, ref)
		}
	}
	s.details[ref] = cachedDetail{detail: detail, expires: now.Add(mediaTTL)}
	s.mu.Unlock()
	return detail, nil
}

type torrentGroup struct {
	imdb       string
	title      string
	year       int
	mediaType  string
	candidates []mteam.Torrent
}

type releaseTitle struct {
	title string
	key   string
	year  int
}

func parseRelease(name string) releaseTitle {
	name = strings.Join(strings.Fields(strings.NewReplacer(".", " ", "_", " ").Replace(name)), " ")
	for _, marker := range releaseMarkers.FindAllStringIndex(name, -1) {
		title := strings.TrimSpace(strings.TrimRight(strings.TrimSpace(name[:marker[0]]), "([-"))
		key := titleKey(title)
		if key == "" {
			continue
		}
		year, _ := strconv.Atoi(name[marker[0]:marker[1]])
		return releaseTitle{title: title, key: key, year: year}
	}
	return releaseTitle{title: name, key: titleKey(name)}
}

func titleKey(title string) string {
	var key strings.Builder
	for _, ch := range strings.ToLower(title) {
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) || unicode.IsMark(ch) {
			key.WriteRune(ch)
		}
	}
	return key.String()
}

func categorize(torrent mteam.Torrent) string {
	if slices.Contains(tvCategories, torrent.Category) {
		return "tv"
	}
	return "movie"
}

func groupTorrents(rows []mteam.Torrent) []*torrentGroup {
	type releaseKey struct{ mediaType, title string }
	byIMDb := make(map[string]*torrentGroup)
	byTitle := make(map[releaseKey][]*torrentGroup)
	groups := make([]*torrentGroup, 0)
	for _, row := range rows {
		imdb := imdbID.FindString(row.IMDb)
		if imdb == "" {
			continue
		}
		release, mediaType := parseRelease(row.Name), categorize(row)
		group := byIMDb[imdb]
		if group == nil {
			group = &torrentGroup{imdb: imdb, title: release.title, year: release.year, mediaType: mediaType}
			groups = append(groups, group)
			byIMDb[imdb] = group
		}
		group.candidates = append(group.candidates, row)
		key := releaseKey{mediaType, release.key}
		if !slices.Contains(byTitle[key], group) {
			byTitle[key] = append(byTitle[key], group)
		}
	}
	for _, row := range rows {
		if imdbID.MatchString(row.IMDb) {
			continue
		}
		release, mediaType := parseRelease(row.Name), categorize(row)
		if release.key == "" {
			continue
		}
		key := releaseKey{mediaType, release.key}
		var group *torrentGroup
		for _, match := range byTitle[key] {
			if release.year > 0 && match.year > 0 && release.year != match.year {
				continue
			}
			if group != nil {
				group = nil
				break
			}
			group = match
		}
		if group == nil {
			group = &torrentGroup{title: release.title, year: release.year, mediaType: mediaType}
			groups = append(groups, group)
			byTitle[key] = append(byTitle[key], group)
		}
		group.candidates = append(group.candidates, row)
	}
	return groups
}

type resolvedGroup struct {
	detail     tmdb.Detail
	candidates []mteam.Torrent
}

func (s *mediaStore) resolve(ctx context.Context, group *torrentGroup) (tmdb.Detail, error) {
	if group.imdb != "" {
		matches, err := s.tmdb.FindByIMDb(ctx, group.imdb)
		if err != nil {
			return tmdb.Detail{}, err
		}
		return s.detail(ctx, preferredReference(matches, group.mediaType))
	}
	matches, err := s.tmdb.SearchTitle(ctx, group.mediaType, group.title, group.year)
	if err != nil {
		return tmdb.Detail{}, err
	}
	key := titleKey(group.title)
	var match tmdb.Reference
	for _, candidate := range matches {
		if key != titleKey(candidate.Title) && key != titleKey(candidate.OriginalTitle) {
			continue
		}
		if match.ID != 0 {
			return tmdb.Detail{}, tmdb.ErrNotFound
		}
		match = candidate.Reference
	}
	if match.ID == 0 {
		return tmdb.Detail{}, tmdb.ErrNotFound
	}
	return s.detail(ctx, match)
}

func preferredReference(matches []tmdb.Reference, mediaType string) tmdb.Reference {
	for _, ref := range matches {
		if ref.Type == mediaType {
			return ref
		}
	}
	return matches[0]
}

func (s *mediaStore) resolveGroups(ctx context.Context, groups []*torrentGroup, limit int) ([]resolvedGroup, error) {
	const parallel = 8
	type resolution struct {
		detail tmdb.Detail
		err    error
	}
	results := make([]resolvedGroup, 0)
	byCard := make(map[tmdb.Reference]int)
	var upstreamErr error
	for batch := range slices.Chunk(groups, parallel) {
		if ctx.Err() != nil || (limit > 0 && len(results) >= limit) {
			break
		}
		resolved := make([]resolution, len(batch))
		var wg sync.WaitGroup
		for i, group := range batch {
			wg.Go(func() {
				resolved[i].detail, resolved[i].err = s.resolve(ctx, group)
			})
		}
		wg.Wait()
		for i, result := range resolved {
			if result.err != nil {
				if !errors.Is(result.err, tmdb.ErrNotFound) {
					upstreamErr = result.err
				}
				continue
			}
			if position, ok := byCard[result.detail.Reference]; ok {
				results[position].candidates = mergeCandidates(results[position].candidates, batch[i].candidates)
			} else if limit == 0 || len(results) < limit {
				byCard[result.detail.Reference] = len(results)
				results = append(results, resolvedGroup{result.detail, mergeCandidates(nil, batch[i].candidates)})
			}
		}
	}
	if len(results) == 0 && upstreamErr != nil {
		return nil, upstreamErr
	}
	if len(results) == 0 && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return results, nil
}

func mergeCandidates(existing, extra []mteam.Torrent) []mteam.Torrent {
	seen := make(map[string]bool, len(existing)+len(extra))
	for _, torrent := range existing {
		seen[torrent.ID] = true
	}
	for _, torrent := range extra {
		if !seen[torrent.ID] {
			seen[torrent.ID] = true
			existing = append(existing, torrent)
		}
	}
	return existing
}

func (s *mediaStore) findCards(ctx context.Context, title string, limit int) ([]resolvedGroup, error) {
	ctx, cancel := context.WithTimeout(ctx, mediaRequestTimeout)
	defer cancel()

	rows, err := s.search(ctx, title, mediaCategories)
	if err != nil {
		return nil, err
	}
	groups := groupTorrents(rows)
	if limit > 0 {
		rand.Shuffle(len(groups), func(i, j int) { groups[i], groups[j] = groups[j], groups[i] })
	}
	return s.resolveGroups(ctx, groups, limit)
}

func (s *mediaStore) cardDetail(ctx context.Context, ref tmdb.Reference) (resolvedGroup, error) {
	detail, err := s.detail(ctx, ref)
	if errors.Is(err, tmdb.ErrNotFound) {
		return resolvedGroup{}, errMissingCard
	}
	if err != nil {
		return resolvedGroup{}, err
	}

	categories := movieCategories
	if ref.Type == "tv" {
		categories = tvCategories
	}
	originalKey, title := titleKey(detail.OriginalTitle), titleKey(detail.Title)
	queries := []string{detail.Title}
	if originalKey != "" && originalKey != title {
		queries = append(queries, detail.OriginalTitle)
	}
	imdb := imdbID.FindString(detail.IMDb)
	var candidates []mteam.Torrent
	var searchErr error
	for _, query := range queries {
		rows, err := s.search(ctx, query, categories)
		if err != nil {
			searchErr = err
			continue
		}
		matches := make([]mteam.Torrent, 0, len(rows))
		for _, row := range rows {
			rowIMDb := imdbID.FindString(row.IMDb)
			if rowIMDb != "" {
				if rowIMDb == imdb {
					matches = append(matches, row)
				} else if imdb == "" {
					matchesIMDb, err := s.tmdb.FindByIMDb(ctx, rowIMDb)
					if err == nil && slices.Contains(matchesIMDb, ref) {
						matches = append(matches, row)
					}
				}
				continue
			}
			release := parseRelease(row.Name)
			year := detailYear(detail.Date)
			if (release.key == originalKey || release.key == title) &&
				(ref.Type == "tv" || release.year == 0 || year == nil || release.year == *year) {
				matches = append(matches, row)
			}
		}
		candidates = mergeCandidates(candidates, matches)
	}
	if len(candidates) == 0 && searchErr != nil {
		return resolvedGroup{}, searchErr
	}
	return resolvedGroup{detail, candidates}, nil
}

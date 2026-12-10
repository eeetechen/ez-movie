package server

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"ezmovie/internal/mteam"
	"ezmovie/internal/tmdb"
)

type tmdbCard struct {
	CardID     string  `json:"cardId"`
	TMDBType   string  `json:"tmdbType"`
	TMDBID     int     `json:"tmdbId"`
	Title      string  `json:"title"`
	Year       *int    `json:"year"`
	PosterPath *string `json:"posterPath"`
}

type candidateSummary struct {
	ID         string              `json:"id"`
	Name       string              `json:"name"`
	SmallDescr string              `json:"smallDescr"`
	Size       string              `json:"size"`
	Category   string              `json:"category"`
	LabelsNew  []string            `json:"labelsNew"`
	Status     mteam.TorrentStatus `json:"status"`
}

type searchResult struct {
	Card       tmdbCard           `json:"tmdbCard"`
	Candidates []candidateSummary `json:"candidates"`
}

func cardReference(mediaType, id string) (tmdb.Reference, bool) {
	if (mediaType != "movie" && mediaType != "tv") || !numericID.MatchString(id) {
		return tmdb.Reference{}, false
	}
	number, err := strconv.Atoi(id)
	return tmdb.Reference{Type: mediaType, ID: number}, err == nil && number > 0
}

func cardID(ref tmdb.Reference) string {
	return ref.Type + ":" + strconv.Itoa(ref.ID)
}

func detailYear(date string) *int {
	parsed, err := time.Parse(time.DateOnly, date)
	if err != nil || parsed.Year() == 0 {
		return nil
	}
	year := parsed.Year()
	return &year
}

func makeCard(detail tmdb.Detail) tmdbCard {
	card := tmdbCard{
		CardID: cardID(detail.Reference), TMDBType: detail.Type, TMDBID: detail.ID,
		Title: detail.Title, Year: detailYear(detail.Date),
	}
	if detail.PosterPath != "" {
		card.PosterPath = &detail.PosterPath
	}
	return card
}

func makeSearchResult(result resolvedGroup) searchResult {
	candidates := make([]candidateSummary, 0, len(result.candidates))
	for _, torrent := range result.candidates {
		labels := torrent.LabelsNew
		if labels == nil {
			labels = []string{}
		}
		candidates = append(candidates, candidateSummary{
			ID: torrent.ID, Name: torrent.Name, SmallDescr: torrent.SmallDescr,
			Size: strconv.FormatUint(torrent.Size, 10), Category: torrent.Category,
			LabelsNew: labels, Status: torrent.Status,
		})
	}
	return searchResult{Card: makeCard(result.detail), Candidates: candidates}
}

func (s *server) search(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Query string `json:"q"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	query := strings.TrimSpace(input.Query)
	if query == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "Enter a search query.")
		return
	}
	media := s.currentMedia()
	groups, err := media.findCards(r.Context(), query, 0)
	if err != nil {
		upstreamUnavailable(w)
		return
	}
	results := make([]searchResult, 0, len(groups))
	for _, group := range groups {
		results = append(results, makeSearchResult(group))
	}
	writeJSON(w, http.StatusOK, results)
}

func (s *server) discover(w http.ResponseWriter, r *http.Request) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	limit, valid := discoverLimit(query["max"])
	if err != nil || !valid {
		writeError(w, http.StatusBadRequest, "invalid_request", "Enter a positive maximum.")
		return
	}
	groups, err := s.currentMedia().findCards(r.Context(), "", limit)
	if err != nil {
		upstreamUnavailable(w)
		return
	}
	cards := make([]tmdbCard, 0, len(groups))
	for _, group := range groups {
		cards = append(cards, makeCard(group.detail))
	}
	writeJSON(w, http.StatusOK, cards)
}

func discoverLimit(values []string) (int, bool) {
	if len(values) == 0 {
		return 12, true
	}
	if len(values) != 1 || !numericID.MatchString(values[0]) {
		return 0, false
	}
	digits := strings.TrimLeft(values[0], "0")
	if len(digits) > 2 {
		return 20, true
	}
	n, err := strconv.Atoi(digits)
	return min(max(n, 6), 20), err == nil
}

func (s *server) card(w http.ResponseWriter, r *http.Request) {
	ref, ok := cardReference(r.PathValue("tmdbType"), r.PathValue("tmdbId"))
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request", "Enter a valid card reference.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), mediaRequestTimeout)
	defer cancel()
	detail, err := s.currentMedia().cardDetail(ctx, ref)
	if err != nil {
		cardError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		searchResult
		Synopsis          string `json:"synopsis"`
		DownloadAvailable bool   `json:"downloadAvailable"`
	}{makeSearchResult(detail), detail.detail.Synopsis, SelectTorrent(detail.candidates) != nil})
}

func cardError(w http.ResponseWriter, err error) {
	if errors.Is(err, errMissingCard) {
		writeError(w, http.StatusNotFound, "not_found", "Media card not found.")
		return
	}
	upstreamUnavailable(w)
}

package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"ezmovie/internal/downloader"
	"ezmovie/internal/library"
	"ezmovie/internal/mteam"
)

const confirmationTTL = 10 * time.Minute

var releaseResolution = regexp.MustCompile(`(?i)\b[0-9]{3,4}[pi]\b`)

type confirmation struct {
	torrent mteam.Torrent
	media   *mediaStore
	expires time.Time
}

type quotaDetails struct {
	Uploaded       string   `json:"uploaded"`
	Downloaded     string   `json:"downloaded"`
	ExpectedSize   string   `json:"expectedSize"`
	ProjectedRatio *float64 `json:"projectedRatio"`
}

func quoteQuota(ctx context.Context, torrent mteam.Torrent, profile func(context.Context) (mteam.Profile, error)) (*quotaDetails, error) {
	if isFree(torrent.Status.Discount) {
		return nil, nil
	}
	counts, err := profile(ctx)
	if err != nil {
		return nil, err
	}
	if counts.Downloaded < counts.Uploaded && torrent.Size < counts.Uploaded-counts.Downloaded {
		return nil, nil
	}
	quota := &quotaDetails{
		Uploaded:     strconv.FormatUint(counts.Uploaded, 10),
		Downloaded:   strconv.FormatUint(counts.Downloaded, 10),
		ExpectedSize: strconv.FormatUint(torrent.Size, 10),
	}
	if counts.Uploaded != 0 {
		ratio := (float64(counts.Downloaded) + float64(torrent.Size)) / float64(counts.Uploaded)
		quota.ProjectedRatio = &ratio
	}
	return quota, nil
}

func writeConfirmation(w http.ResponseWriter, cardID string, quota *quotaDetails) {
	writeJSON(w, http.StatusConflict, map[string]any{
		"error": map[string]any{
			"code": "confirm_required", "message": "This download needs your confirmation.",
			"details": map[string]any{"cardId": cardID, "quota": quota},
		},
	})
}

func confirmationExpired(w http.ResponseWriter) {
	writeError(w, http.StatusConflict, "confirmation_expired", "Request a new download confirmation.")
}

func (s *server) quote(id string, media *mediaStore, now time.Time) (confirmation, bool) {
	s.quotesMu.Lock()
	defer s.quotesMu.Unlock()
	for key, quote := range s.quotes {
		if !now.Before(quote.expires) {
			delete(s.quotes, key)
		}
	}
	quote, ok := s.quotes[id]
	return quote, ok && quote.media == media
}

func (s *server) updateQuote(id string, quote confirmation) {
	s.quotesMu.Lock()
	defer s.quotesMu.Unlock()
	if quote.media == nil {
		delete(s.quotes, id)
		return
	}
	if s.quotes == nil {
		s.quotes = make(map[string]confirmation)
	}
	s.quotes[id] = quote
}

func (s *server) download(w http.ResponseWriter, r *http.Request) {
	var input struct {
		CardID string `json:"cardId"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	mediaType, id, _ := strings.Cut(input.CardID, ":")
	ref, valid := cardReference(mediaType, id)
	if !valid {
		writeError(w, http.StatusBadRequest, "invalid_request", "Enter a valid card ID.")
		return
	}
	key := cardID(ref)
	// Serialize duplicate submissions without holding a global lock across network calls.
	lock := &s.submissions[ref.ID%len(s.submissions)]
	lock.Lock()
	defer lock.Unlock()

	s.mu.RLock()
	setup, media, settings := s.setupRequired, s.media, s.settings
	s.mu.RUnlock()
	if setup {
		writeError(w, http.StatusConflict, "setup_required", "Complete setup to download.")
		return
	}
	if existing, ok := s.jobs.get(key); ok {
		writeJSON(w, http.StatusOK, existing)
		return
	}

	ctx, cancelMedia := context.WithTimeout(r.Context(), mediaRequestTimeout)
	defer cancelMedia()
	confirm := r.URL.Path == "/api/download/confirm"
	quote, hasQuote := s.quote(key, media, time.Now())
	if confirm && !hasQuote {
		confirmationExpired(w)
		return
	}
	detail, err := media.cardDetail(ctx, ref)
	if err != nil {
		if confirm && errors.Is(err, errMissingCard) {
			s.updateQuote(key, confirmation{})
			confirmationExpired(w)
		} else {
			cardError(w, err)
		}
		return
	}
	var candidate *mteam.Torrent
	if confirm {
		for i := range detail.candidates {
			current := &detail.candidates[i]
			if current.ID == quote.torrent.ID && current.Size == quote.torrent.Size && eligible(current) {
				candidate = current
				break
			}
		}
		if candidate == nil || !time.Now().Before(quote.expires) {
			s.updateQuote(key, confirmation{})
			confirmationExpired(w)
			return
		}
	} else {
		candidate = SelectTorrent(detail.candidates)
		if candidate == nil {
			writeError(w, http.StatusConflict, "no_candidates", "No download is available for this title.")
			return
		}
		quota, err := quoteQuota(ctx, *candidate, media.profile)
		if err != nil {
			log.Printf("Read download quota: %v", err)
			upstreamUnavailable(w)
			return
		}
		if quota != nil {
			s.updateQuote(key, confirmation{torrent: *candidate, media: media, expires: time.Now().Add(confirmationTTL)})
			writeConfirmation(w, key, quota)
			return
		}
	}

	// Refresh the chosen torrent's live status right before submission: the
	// candidate list comes from search results that may be several minutes
	// old, and M-Team's detail endpoint now serves the authoritative
	// seeders/discount state.
	if refreshed, err := media.torrent(ctx, candidate.ID); err == nil {
		if refreshed.ID == candidate.ID && refreshed.Size != 0 {
			candidate = &refreshed
		}
	}
	client, err := downloader.New(settings.Downloader)
	if err != nil {
		writeError(w, http.StatusBadGateway, "downloader_unavailable", "The downloader is unavailable.")
		return
	}
	// Try candidates in preference order: M-Team caps same-torrent downloads
	// (e.g. "相同種子當天最多下載10次"), so a quota error on the best torrent
	// should fall through to the next-best candidate instead of failing.
	metainfo, fetchErr := media.metainfo(ctx, candidate.ID)
	if fetchErr != nil {
		log.Printf("Fetch torrent %s: %v", candidate.ID, fetchErr)
		for _, alternate := range SelectTorrentOrder(detail.candidates) {
			if alternate.ID == candidate.ID {
				continue
			}
			body, err := media.metainfo(ctx, alternate.ID)
			if err != nil {
				log.Printf("Fetch torrent %s: %v", alternate.ID, err)
				continue
			}
			metainfo, candidate, fetchErr = body, &alternate, nil
			break
		}
		if fetchErr != nil {
			upstreamUnavailable(w)
			return
		}
	}
	// Finish tracking an accepted add even when the browser leaves while it is being submitted.
	addCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	remoteID, err := client.Add(addCtx, metainfo)
	if err != nil {
		log.Printf("Submit torrent %s: %v", candidate.ID, err)
		writeError(w, http.StatusBadGateway, "downloader_unavailable", "The downloader could not accept the download.")
		return
	}

	card := makeCard(detail.detail)
	archive := library.Archive{
		Type: ref.Type, Title: card.Title, Torrent: candidate.Name, Resolution: archiveResolution(candidate),
		LibraryDir: settings.LibraryDir, Method: settings.LinkMethod,
	}
	if card.Year != nil {
		archive.Year = *card.Year
	}
	job := s.jobs.add(card, archive, settings.Downloader, remoteID)
	s.updateQuote(key, confirmation{})
	go s.jobs.poll(job, client, jobPollInterval)
	writeJSON(w, http.StatusAccepted, job.Download)
}

func archiveResolution(torrent *mteam.Torrent) string {
	switch resolutionTier(torrent) {
	case 2:
		return "2160p"
	case 1:
		return "1080p"
	}
	if resolution := releaseResolution.FindString(torrent.Name + " " + strings.Join(torrent.LabelsNew, " ")); resolution != "" {
		return strings.ToLower(resolution)
	}
	if len(torrent.LabelsNew) != 0 {
		return torrent.LabelsNew[0]
	}
	return ""
}

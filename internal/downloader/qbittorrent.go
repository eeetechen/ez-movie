package downloader

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"

	"ezmovie/internal/config"
)

type qbittorrent struct {
	client   *http.Client
	base     string
	settings config.Downloader
	loggedIn bool
}

func (q *qbittorrent) request(ctx context.Context, method, path, mediaType string, body []byte) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, method, q.base+"/api/v2/"+path, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Referer", q.base+"/")
	req.Header.Set("Origin", req.URL.Scheme+"://"+req.URL.Host)
	if mediaType != "" {
		req.Header.Set("Content-Type", mediaType)
	}
	resp, err := q.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	reply, err := readBody(resp)
	return reply, resp.StatusCode, err
}

func (q *qbittorrent) login(ctx context.Context) error {
	form := url.Values{"username": {q.settings.Username}, "password": {q.settings.Password}}
	reply, status, err := q.request(ctx, http.MethodPost, "auth/login", "application/x-www-form-urlencoded", []byte(form.Encode()))
	if err != nil {
		return err
	}
	// qBittorrent <5 replies 200 with "Ok."; qBittorrent >=5 replies 204 with an empty body.
	q.loggedIn = status == http.StatusNoContent ||
		(status == http.StatusOK && strings.TrimSpace(string(reply)) == "Ok.")
	if !q.loggedIn {
		return errors.New("qBittorrent login rejected")
	}
	return nil
}

func (q *qbittorrent) call(ctx context.Context, method, path, mediaType string, body []byte) ([]byte, error) {
	if !q.loggedIn {
		if err := q.login(ctx); err != nil {
			return nil, err
		}
	}
	for attempt := 0; ; attempt++ {
		reply, status, err := q.request(ctx, method, path, mediaType, body)
		if err != nil {
			return nil, err
		}
		switch status {
		// qBittorrent >= 5 signals success on mutating endpoints with 204 and an empty body.
		case http.StatusOK, http.StatusNoContent:
			return reply, nil
		// qBittorrent >= 5 replies 409 Conflict when the torrent is already added.
		case http.StatusConflict:
			if path == "torrents/add" {
				return reply, nil
			}
		case http.StatusUnauthorized, http.StatusForbidden:
			q.loggedIn = false
			if attempt == 0 {
				if err := q.login(ctx); err != nil {
					return nil, err
				}
				continue
			}
		}
		return nil, fmt.Errorf("qBittorrent returned HTTP %d", status)
	}
}

func (q *qbittorrent) Test(ctx context.Context) error {
	reply, err := q.call(ctx, http.MethodGet, "app/version", "", nil)
	if err == nil && len(bytes.TrimSpace(reply)) == 0 {
		return errors.New("qBittorrent version response is empty")
	}
	return err
}

func (q *qbittorrent) Add(ctx context.Context, metainfo []byte) (string, error) {
	hashes, err := torrentHashes(metainfo)
	if err != nil {
		return "", err
	}

	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	file, err := form.CreateFormFile("torrents", "media.torrent")
	if err != nil {
		return "", err
	}
	if _, err := file.Write(metainfo); err != nil {
		return "", err
	}
	if err := form.Close(); err != nil {
		return "", err
	}
	reply, err := q.call(ctx, http.MethodPost, "torrents/add", form.FormDataContentType(), body.Bytes())
	if err != nil {
		return "", err
	}
	// qBittorrent <5: 200 "Ok." (or "Fails."); qBittorrent >=5.0: 204 empty;
	// >=5.3: 409 "Conflict" (already added) or 200 with a JSON result object
	// like {"added_torrent_ids":[...],"failure_count":0,...} — a nonzero
	// failure_count means the torrent was rejected.
	if result := strings.TrimSpace(string(reply)); result != "" && result != "Ok." && result != "Conflict" {
		var counts struct {
			FailureCount int `json:"failure_count"`
		}
		if json.Unmarshal(reply, &counts) != nil || counts.FailureCount != 0 {
			return "", errors.New("qBittorrent rejected the torrent file")
		}
	}
	return hashes, nil
}

func (q *qbittorrent) Poll(ctx context.Context, hashes string) (Status, error) {
	reply, err := q.call(ctx, http.MethodGet, "torrents/info?hashes="+url.QueryEscape(hashes), "", nil)
	if err != nil {
		return Status{}, err
	}
	var torrents []struct {
		Hash     string  `json:"hash"`
		Progress float64 `json:"progress"`
		State    string  `json:"state"`
		SavePath string  `json:"save_path"`
	}
	if err := json.Unmarshal(reply, &torrents); err != nil {
		return Status{}, err
	}
	if len(torrents) != 1 {
		return Status{}, errors.New("qBittorrent did not return exactly one matching torrent")
	}
	torrent := torrents[0]
	result := Status{Progress: torrent.Progress * 100}
	switch torrent.State {
	case "error", "missingFiles":
		return Status{}, errors.New("qBittorrent reported a torrent error")
	case "pausedUP", "stoppedUP", "stalledUP", "uploading", "forcedUP", "queuedUP":
		result.Complete = torrent.Progress >= 1
	}
	if !result.Complete {
		return result, nil
	}
	hash := torrent.Hash
	if hash == "" {
		hash, _, _ = strings.Cut(hashes, "|")
	} else if !strings.Contains("|"+hashes+"|", "|"+strings.ToLower(hash)+"|") {
		return Status{}, errors.New("qBittorrent returned an unexpected torrent")
	}
	reply, err = q.call(ctx, http.MethodGet, "torrents/files?hash="+url.QueryEscape(hash), "", nil)
	if err != nil {
		return Status{}, err
	}
	var files []struct {
		Name     string   `json:"name"`
		Progress *float64 `json:"progress"`
	}
	if err := json.Unmarshal(reply, &files); err != nil {
		return Status{}, err
	}
	names := make([]string, 0, len(files))
	for _, file := range files {
		if file.Progress == nil || *file.Progress >= 1 {
			names = append(names, file.Name)
		}
	}
	result.Directory = torrent.SavePath
	result.Files, err = localFiles(torrent.SavePath, names)
	return result, err
}

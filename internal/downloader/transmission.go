package downloader

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"ezmovie/internal/config"
)

type transmission struct {
	client    *http.Client
	endpoint  string
	settings  config.Downloader
	sessionID string
}

func (t *transmission) call(ctx context.Context, method string, args, target any) error {
	body, err := json.Marshal(struct {
		Method    string `json:"method"`
		Arguments any    `json:"arguments,omitempty"`
	}{method, args})
	if err != nil {
		return err
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.endpoint, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		if t.settings.Username != "" || t.settings.Password != "" {
			req.SetBasicAuth(t.settings.Username, t.settings.Password)
		}
		if t.sessionID != "" {
			req.Header.Set("X-Transmission-Session-Id", t.sessionID)
		}

		resp, err := t.client.Do(req)
		if err != nil {
			return err
		}
		reply, err := readBody(resp)
		if err != nil {
			return err
		}
		if resp.StatusCode == http.StatusOK {
			var out struct {
				Result    string
				Arguments json.RawMessage
			}
			if err := json.Unmarshal(reply, &out); err != nil {
				return err
			}
			if out.Result != "success" {
				return fmt.Errorf("Transmission rejected %s", method)
			}
			if target == nil {
				return nil
			}
			return json.Unmarshal(out.Arguments, target)
		}
		nextID := resp.Header.Get("X-Transmission-Session-Id")
		if attempt == 0 && nextID != "" && (resp.StatusCode == http.StatusConflict || resp.StatusCode == http.StatusUnauthorized) {
			t.sessionID = nextID
			continue
		}
		return fmt.Errorf("Transmission returned HTTP %d", resp.StatusCode)
	}
}

func (t *transmission) Test(ctx context.Context) error {
	return t.call(ctx, "session-get", nil, nil)
}

func (t *transmission) Add(ctx context.Context, metainfo []byte) (string, error) {
	args := struct {
		Metainfo string `json:"metainfo"`
		Paused   bool   `json:"paused"`
	}{Metainfo: base64.StdEncoding.EncodeToString(metainfo)}
	type torrent struct {
		Hash string `json:"hashString"`
	}
	var result struct {
		Added     torrent `json:"torrent-added"`
		Duplicate torrent `json:"torrent-duplicate"`
	}
	if err := t.call(ctx, "torrent-add", args, &result); err != nil {
		return "", err
	}
	hash := result.Added.Hash
	if hash == "" {
		hash = result.Duplicate.Hash
	}
	if hash == "" {
		return "", errors.New("Transmission omitted the added torrent's hash")
	}
	return strings.ToLower(hash), nil
}

func (t *transmission) Poll(ctx context.Context, hash string) (Status, error) {
	args := map[string][]string{
		"ids": {hash}, "fields": {"hashString", "percentDone", "status", "name", "downloadDir", "files", "error"},
	}
	var result struct {
		Torrents []struct {
			Hash        string `json:"hashString"`
			PercentDone float64
			Status      int
			DownloadDir string
			Error       int
			Files       []struct {
				Name           string
				BytesCompleted *int64
				Length         int64
			}
		}
	}
	if err := t.call(ctx, "torrent-get", args, &result); err != nil {
		return Status{}, err
	}
	if len(result.Torrents) != 1 {
		return Status{}, errors.New("Transmission did not return exactly one matching torrent")
	}
	torrent := result.Torrents[0]
	if torrent.Hash != "" && !strings.EqualFold(torrent.Hash, hash) {
		return Status{}, errors.New("Transmission returned an unexpected torrent")
	}
	if torrent.Error == 3 {
		return Status{}, errors.New("Transmission reported a local torrent error")
	}
	status := Status{
		Progress: torrent.PercentDone * 100,
		Complete: torrent.PercentDone >= 1 && (torrent.Status == 0 || torrent.Status == 5 || torrent.Status == 6),
	}
	if !status.Complete {
		return status, nil
	}
	names := make([]string, 0, len(torrent.Files))
	for _, file := range torrent.Files {
		if file.BytesCompleted == nil || *file.BytesCompleted >= file.Length {
			names = append(names, file.Name)
		}
	}
	var err error
	status.Directory = torrent.DownloadDir
	status.Files, err = localFiles(torrent.DownloadDir, names)
	return status, err
}

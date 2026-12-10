package downloader

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"path/filepath"
	"strings"
	"time"

	"ezmovie/internal/config"
)

type Client interface {
	Add(context.Context, []byte) (string, error)
	Poll(context.Context, string) (Status, error)
	Test(context.Context) error
}

type Status struct {
	Progress  float64
	Complete  bool
	Files     []string
	Directory string
}

func New(settings config.Downloader) (Client, error) {
	base := strings.TrimRight(settings.Host, "/")
	if base == "" {
		return nil, errors.New("missing downloader host")
	}
	jar, _ := cookiejar.New(nil)
	client := &http.Client{
		Jar: jar, Timeout: 8 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	switch settings.Type {
	case "qbittorrent":
		return &qbittorrent{client: client, base: base, settings: settings}, nil
	case "transmission":
		if !strings.HasSuffix(base, "/rpc") {
			if !strings.HasSuffix(base, "/transmission") {
				base += "/transmission"
			}
			base += "/rpc"
		}
		return &transmission{client: client, endpoint: base, settings: settings}, nil
	default:
		return nil, errors.New("unknown downloader type")
	}
}

func TestConnection(ctx context.Context, settings config.Downloader) error {
	client, err := New(settings)
	if err != nil {
		return err
	}
	return client.Test(ctx)
}

func localFiles(base string, names []string) ([]string, error) {
	if !filepath.IsAbs(base) {
		return nil, errors.New("downloader did not report an absolute download path")
	}
	files := make([]string, 0, len(names))
	for _, name := range names {
		path := filepath.FromSlash(name)
		if !filepath.IsLocal(path) || filepath.Clean(path) == "." {
			return nil, errors.New("downloader reported an invalid relative file path")
		}
		files = append(files, filepath.Join(base, path))
	}
	return files, nil
}

func readBody(response *http.Response) ([]byte, error) {
	defer response.Body.Close()
	const limit = 16 << 20
	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if len(body) > limit {
		return nil, errors.New("downloader response is too large")
	}
	return body, err
}

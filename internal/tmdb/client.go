package tmdb

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"
)

var (
	ErrNotFound = errors.New("TMDB resource not found")
	posterPath  = regexp.MustCompile(`^/[A-Za-z0-9_-]{1,120}\.(jpg|jpeg|png|webp|gif)$`)
	imdbPattern = regexp.MustCompile(`^tt[0-9]+$`)
)

type Client struct {
	key    string
	base   string
	images string
	http   *http.Client
}

func NewClient(key string) *Client {
	return &Client{
		key: key, base: "https://api.themoviedb.org/3", images: "https://image.tmdb.org/t/p/w500",
		http: &http.Client{Timeout: 8 * time.Second},
	}
}

type Reference struct {
	Type string
	ID   int
}

type Detail struct {
	Reference
	Title         string
	OriginalTitle string
	IMDb          string
	Date          string
	PosterPath    string
	Synopsis      string
}

type media struct {
	ID           int    `json:"id"`
	Title        string `json:"title"`
	Name         string `json:"name"`
	Original     string `json:"original_title"`
	OriginalName string `json:"original_name"`
	Date         string `json:"release_date"`
	AirDate      string `json:"first_air_date"`
	PosterPath   string `json:"poster_path"`
	Synopsis     string `json:"overview"`
	IMDb         string `json:"imdb_id"`
	ExternalIDs  struct {
		IMDb string `json:"imdb_id"`
	} `json:"external_ids"`
}

func (m media) detail(ref Reference) Detail {
	result := Detail{
		Reference: ref, Title: m.Title, OriginalTitle: m.Original, Date: m.Date,
		PosterPath: m.PosterPath, Synopsis: m.Synopsis, IMDb: m.IMDb,
	}
	if ref.Type == "tv" {
		result.Title, result.OriginalTitle, result.Date = m.Name, m.OriginalName, m.AirDate
	}
	if result.IMDb == "" {
		result.IMDb = m.ExternalIDs.IMDb
	}
	return result
}

func (c *Client) FindByIMDb(ctx context.Context, imdbID string) ([]Reference, error) {
	if !imdbPattern.MatchString(imdbID) {
		return nil, ErrNotFound
	}
	var result struct {
		Movies []media `json:"movie_results"`
		TV     []media `json:"tv_results"`
	}
	err := c.get(ctx, "/find/"+imdbID, url.Values{"external_source": {"imdb_id"}}, &result)
	if err != nil {
		return nil, err
	}
	matches := make([]Reference, 0, len(result.Movies)+len(result.TV))
	for _, movie := range result.Movies {
		if movie.ID > 0 {
			matches = append(matches, Reference{Type: "movie", ID: movie.ID})
		}
	}
	for _, show := range result.TV {
		if show.ID > 0 {
			matches = append(matches, Reference{Type: "tv", ID: show.ID})
		}
	}
	if len(matches) == 0 {
		return nil, ErrNotFound
	}
	return matches, nil
}

func (c *Client) MovieDetail(ctx context.Context, id int) (Detail, error) {
	return c.detail(ctx, Reference{Type: "movie", ID: id})
}

func (c *Client) TVDetail(ctx context.Context, id int) (Detail, error) {
	return c.detail(ctx, Reference{Type: "tv", ID: id})
}

func (c *Client) detail(ctx context.Context, ref Reference) (Detail, error) {
	var detail Detail
	for _, language := range []string{"zh-CN", "zh", "en-US"} {
		query := url.Values{"language": {language}, "append_to_response": {"external_ids"}}
		var result media
		if err := c.get(ctx, "/"+ref.Type+"/"+strconv.Itoa(ref.ID), query, &result); err != nil {
			return Detail{}, err
		}
		next := result.detail(ref)
		next.OriginalTitle = cmp.Or(next.OriginalTitle, detail.OriginalTitle)
		next.PosterPath = cmp.Or(next.PosterPath, detail.PosterPath)
		next.Synopsis = cmp.Or(next.Synopsis, detail.Synopsis)
		next.Date = cmp.Or(next.Date, detail.Date)
		next.IMDb = cmp.Or(next.IMDb, detail.IMDb)
		detail = next
		if detail.Title != "" {
			return detail, nil
		}
	}
	if detail.OriginalTitle == "" {
		return Detail{}, ErrNotFound
	}
	detail.Title = detail.OriginalTitle
	return detail, nil
}

func (c *Client) SearchTitle(ctx context.Context, mediaType, title string, year int) ([]Detail, error) {
	query := url.Values{"query": {title}, "language": {"zh-CN"}}
	if year > 0 && mediaType == "movie" {
		query.Set("year", strconv.Itoa(year))
	}
	// Torrent releases for later TV seasons may carry that season's year.
	var result struct {
		Results []media `json:"results"`
	}
	if err := c.get(ctx, "/search/"+mediaType, query, &result); err != nil {
		return nil, err
	}
	matches := make([]Detail, 0, len(result.Results))
	for _, row := range result.Results {
		if row.ID > 0 {
			matches = append(matches, row.detail(Reference{Type: mediaType, ID: row.ID}))
		}
	}
	return matches, nil
}

func ValidImagePath(path string) bool {
	return posterPath.MatchString(path)
}

func (c *Client) GetImage(ctx context.Context, path string) ([]byte, error) {
	if !ValidImagePath(path) {
		return nil, errors.New("invalid TMDB image path")
	}
	return c.read(ctx, c.images+path, 16<<20)
}

func (c *Client) get(ctx context.Context, path string, query url.Values, target any) error {
	query.Set("api_key", c.key)
	body, err := c.read(ctx, c.base+path+"?"+query.Encode(), 4<<20)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, target)
}

func (c *Client) read(ctx context.Context, endpoint string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, errors.New("invalid TMDB request")
	}
	response, err := c.http.Do(req)
	if err != nil {
		// The request URL can include the API key.
		return nil, errors.New("TMDB request failed")
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusNotFound:
		return nil, ErrNotFound
	case http.StatusOK:
	default:
		return nil, fmt.Errorf("TMDB returned HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if len(body) > int(limit) {
		return nil, errors.New("TMDB response is too large")
	}
	return body, err
}

package mteam

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	browserUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	maxResponseBytes = 16 << 20
)

type Client struct {
	key      string
	primary  string
	fallback string
	http     *http.Client
	context  context.Context
}

func NewClient(key string) *Client {
	return &Client{
		key: key, primary: "https://api.m-team.cc/api/", fallback: "https://api.m-team.io/api/",
		http: &http.Client{
			Timeout: 8 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		context: context.Background(),
	}
}

// WithContext returns a copy that shares the client's HTTP transport.
func (c Client) WithContext(ctx context.Context) *Client {
	c.context = ctx
	return &c
}

type APIError struct {
	Code string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("M-Team returned API code %q", e.Code)
}

type Profile struct {
	Uploaded   uint64
	Downloaded uint64
}

func (c *Client) Search(keyword string, categories []string, page int) ([]Torrent, error) {
	req := struct {
		Mode       string   `json:"mode"`
		PageNumber int      `json:"pageNumber"`
		PageSize   int      `json:"pageSize"`
		Keyword    string   `json:"keyword"`
		Categories []string `json:"categories,omitempty"`
	}{"normal", page, 50, keyword, categories}
	body, status, err := c.post("torrent/search", req)
	if err != nil {
		return nil, err
	}
	rows, err := ParseSearchResponse(body)
	return rows, responseError(status, err)
}

func (c *Client) Detail(id string) (Torrent, error) {
	var row searchTorrent
	// The live API switched this endpoint to form encoding (JSON bodies are
	// rejected with "參數錯誤"); keep the JSON call as a fallback so older or
	// regional gateway behavior still works.
	form := url.Values{"id": {id}}
	body, status, err := c.postBody("torrent/detail", "application/x-www-form-urlencoded", []byte(form.Encode()))
	if err == nil {
		err = responseError(status, decodeResponse(body, &row))
	}
	if err != nil {
		if jsonErr := c.postJSON("torrent/detail", map[string]string{"id": id}, &row); jsonErr != nil {
			return Torrent{}, errors.Join(err, jsonErr)
		}
	}
	return row.parse()
}

func (c *Client) MemberProfile() (Profile, error) {
	type quota struct {
		Uploaded   string `json:"uploaded"`
		Downloaded string `json:"downloaded"`
	}
	var result struct {
		Member      *quota `json:"member"`
		MemberCount *quota `json:"memberCount"`
	}
	if err := c.postJSON("member/profile", struct{}{}, &result); err != nil {
		return Profile{}, err
	}
	member := result.MemberCount
	if member == nil || member.Uploaded == "" || member.Downloaded == "" {
		member = result.Member
	}
	if member == nil {
		return Profile{}, errors.New("M-Team profile is missing quota data")
	}
	uploaded, err := strconv.ParseUint(member.Uploaded, 10, 64)
	if err != nil {
		return Profile{}, errors.New("invalid M-Team profile uploaded count")
	}
	downloaded, err := strconv.ParseUint(member.Downloaded, 10, 64)
	if err != nil {
		return Profile{}, errors.New("invalid M-Team profile downloaded count")
	}
	return Profile{Uploaded: uploaded, Downloaded: downloaded}, nil
}

func (c *Client) DownloadTorrent(id string) ([]byte, error) {
	// The signed-token path is the only live download route today; the direct
	// torrent/download endpoint returns "No static resource" on both hosts.
	if body, tokenErr := c.downloadWithToken(id); tokenErr == nil {
		return body, nil
	}
	if c.context.Err() != nil {
		return nil, c.context.Err()
	}
	return c.torrentFile("torrent/download", map[string]string{"id": id})
}

// The live API can return a signed download URL when the direct endpoint is unavailable.
func (c *Client) downloadWithToken(id string) ([]byte, error) {
	form := url.Values{"id": {id}}
	body, status, err := c.postBody("torrent/genDlToken", "application/x-www-form-urlencoded", []byte(form.Encode()))
	if err != nil {
		return nil, err
	}
	var signedURL string
	if err := responseError(status, decodeResponse(body, &signedURL)); err != nil {
		return nil, err
	}
	link, err := url.Parse(signedURL)
	if err != nil || !c.validDownloadURL(link, false) {
		return nil, errors.New("M-Team returned an invalid download link")
	}
	client := *c.http
	client.CheckRedirect = func(request *http.Request, via []*http.Request) error {
		if len(via) > 3 || !c.validDownloadURL(request.URL, true) {
			return errors.New("M-Team download redirect rejected")
		}
		request.Header.Del("Referer")
		return nil
	}
	req, err := http.NewRequestWithContext(c.context, http.MethodGet, link.String(), nil)
	if err != nil {
		return nil, errors.New("M-Team returned an invalid download link")
	}
	req.Header.Set("User-Agent", browserUserAgent)
	response, err := client.Do(req)
	if err != nil {
		return nil, errors.New("M-Team download link request failed")
	}
	body, status, err = readResponse(response)
	if err != nil {
		return nil, err
	}
	return decodeTorrent(body, status)
}

func (c *Client) validDownloadURL(link *url.URL, redirect bool) bool {
	if link.Scheme != "https" || link.User != nil || link.Host == "" {
		return false
	}
	for _, base := range []string{c.primary, c.fallback} {
		origin, err := url.Parse(base)
		if err == nil && origin.Scheme == link.Scheme && strings.EqualFold(origin.Host, link.Host) {
			return true
		}
	}
	host := strings.ToLower(link.Hostname())
	return redirect && strings.HasSuffix(host, ".halomt.com") && (link.Port() == "" || link.Port() == "443")
}

func (c *Client) torrentFile(path string, payload any) ([]byte, error) {
	body, status, err := c.post(path, payload)
	if err != nil {
		return nil, err
	}
	return decodeTorrent(body, status)
}

func decodeTorrent(body []byte, status int) ([]byte, error) {
	if len(body) > 1 && body[0] == 'd' && body[len(body)-1] == 'e' {
		if err := responseError(status, nil); err != nil {
			return nil, err
		}
		return body, nil
	}
	var data json.RawMessage
	if err := responseError(status, decodeResponse(body, &data)); err != nil {
		return nil, err
	}
	return nil, errors.New("M-Team response is missing the torrent file")
}

func (c *Client) postJSON(path string, payload, target any) error {
	body, status, err := c.post(path, payload)
	if err != nil {
		return err
	}
	return responseError(status, decodeResponse(body, target))
}

func (c *Client) post(path string, payload any) ([]byte, int, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, err
	}
	return c.postBody(path, "application/json", body)
}

func (c *Client) postBody(path, contentType string, body []byte) ([]byte, int, error) {
	response, err := c.send(c.primary+path, contentType, body)
	if err != nil && c.context.Err() == nil && c.fallback != "" {
		response, err = c.send(c.fallback+path, contentType, body)
	}
	if err != nil {
		return nil, 0, err
	}
	return readResponse(response)
}

func readResponse(response *http.Response) ([]byte, int, error) {
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if len(data) > maxResponseBytes {
		return nil, 0, errors.New("M-Team response is too large")
	}
	return data, response.StatusCode, err
}

func (c *Client) send(endpoint, contentType string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(c.context, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-api-key", c.key)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("User-Agent", browserUserAgent)
	return c.http.Do(req)
}

func responseError(status int, err error) error {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return err
	}
	if status != http.StatusOK {
		return fmt.Errorf("M-Team returned HTTP %d", status)
	}
	return err
}

func decodeResponse(body []byte, target any) error {
	var envelope struct {
		Code json.RawMessage `json:"code"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("decode M-Team response: %w", err)
	}
	var code string
	if err := json.Unmarshal(envelope.Code, &code); err != nil {
		var numeric json.Number
		if err := json.Unmarshal(envelope.Code, &numeric); err != nil {
			return errors.New("M-Team response has an invalid API code")
		}
		code = numeric.String()
	}
	if code == "" {
		return errors.New("M-Team response is missing the API code")
	}
	if code != "0" {
		return &APIError{Code: code}
	}
	if len(envelope.Data) == 0 || bytes.Equal(envelope.Data, []byte("null")) {
		return errors.New("M-Team response is missing data")
	}
	return json.Unmarshal(envelope.Data, target)
}

package mteam

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientMapsAPIError(t *testing.T) {
	for _, tc := range []struct {
		status int
		code   string
	}{
		{http.StatusOK, `"12"`},
		{http.StatusServiceUnavailable, `12`},
	} {
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/torrent/search" {
				t.Errorf("got %s %s", r.Method, r.URL.Path)
			}
			if r.Header.Get("x-api-key") != "test-key" || r.Header.Get("Content-Type") != "application/json" ||
				r.Header.Get("User-Agent") != browserUserAgent {
				t.Error("request is missing the required headers")
			}
			var body struct {
				Mode       string
				PageNumber int
				PageSize   int
				Keyword    string
				Categories []string
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Mode != "normal" ||
				body.PageNumber != 2 || body.PageSize == 0 || body.Keyword != "Fight Club" ||
				len(body.Categories) != 1 || body.Categories[0] != "419" {
				t.Errorf("unexpected search request: %+v (%v)", body, err)
			}
			w.WriteHeader(tc.status)
			fmt.Fprintf(w, `{"code":%s,"message":"upstream error"}`, tc.code)
		}))
		client := NewClient("test-key")
		client.primary, client.fallback = upstream.URL+"/", ""
		_, err := client.Search("Fight Club", []string{"419"}, 2)
		upstream.Close()
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Code != "12" {
			t.Fatalf("got %v, want APIError with code 12", err)
		}
	}
}

func TestClientRetriesTransportFailure(t *testing.T) {
	primary := httptest.NewServer(http.NotFoundHandler())
	primary.Close()
	fallback := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/member/profile" ||
			r.Header.Get("x-api-key") != "test-key" || r.Header.Get("Content-Type") != "application/json" ||
			r.Header.Get("User-Agent") != browserUserAgent {
			t.Error("invalid fallback request")
		}
		fmt.Fprint(w, `{"code":"0","data":{"memberCount":{"uploaded":"120","downloaded":"34"}}}`)
	}))
	defer fallback.Close()

	client := NewClient("test-key")
	client.primary, client.fallback = primary.URL+"/", fallback.URL+"/"
	profile, err := client.MemberProfile()
	if err != nil || profile.Uploaded != 120 || profile.Downloaded != 34 {
		t.Fatalf("got %+v, %v", profile, err)
	}
}

func TestDownloadTorrentUsesSignedTokenFirst(t *testing.T) {
	const torrent = "d4:infod4:name4:testee"
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/t/download" && r.Header.Get("x-api-key") != "" {
			t.Errorf("signed download must not carry the API key")
		}
		if r.Header.Get("x-api-key") != "" && r.Header.Get("x-api-key") != "test-key" {
			t.Errorf("invalid API key %q", r.Header.Get("x-api-key"))
		}
		switch r.URL.Path {
		case "/torrent/genDlToken":
			if r.Method != http.MethodPost ||
				r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" || r.FormValue("id") != "42" {
				t.Errorf("invalid token request: %s", r.URL.RequestURI())
			}
			fmt.Fprintf(w, `{"code":"0","data":"https://%s/t/download?sig=abc","message":"SUCCESS"}`, r.Host)
		case "/t/download":
			if r.Method != http.MethodGet || r.URL.Query().Get("sig") != "abc" {
				t.Errorf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
				return
			}
			fmt.Fprint(w, torrent)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer upstream.Close()
	client := NewClient("test-key")
	client.primary, client.fallback, client.http = upstream.URL+"/", "", upstream.Client()
	body, err := client.DownloadTorrent("42")
	if err != nil || string(body) != torrent {
		t.Fatalf("got %q, %v", body, err)
	}
}

func TestDownloadTorrentFallsBackToDirectEndpoint(t *testing.T) {
	const torrent = "d4:infod4:name4:testee"
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/torrent/genDlToken" {
			fmt.Fprint(w, `{"code":"1","message":"denied"}`)
			return
		}
		if r.Method != http.MethodPost || r.URL.Path != "/torrent/download" ||
			r.Header.Get("x-api-key") != "test-key" || r.Header.Get("Content-Type") != "application/json" ||
			r.Header.Get("User-Agent") != browserUserAgent {
			t.Error("invalid download request")
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body["id"] != "42" {
			t.Errorf("got body %v", body)
		}
		fmt.Fprint(w, torrent)
	}))
	defer upstream.Close()
	client := NewClient("test-key")
	client.primary, client.fallback, client.http = upstream.URL+"/", "", upstream.Client()
	body, err := client.DownloadTorrent("42")
	if err != nil || string(body) != torrent {
		t.Fatalf("got %q, %v", body, err)
	}
}

func TestDetailSubmitsFormEncodingFirst(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/torrent/detail" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		// The live API rejects JSON bodies on this endpoint ("參數錯誤").
		if r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			t.Errorf("expected form encoding, got %s", r.Header.Get("Content-Type"))
			fmt.Fprint(w, `{"code":1,"message":"參數錯誤"}`)
			return
		}
		if r.FormValue("id") != "42" {
			t.Errorf("got id %q", r.FormValue("id"))
		}
		fmt.Fprint(w, `{"code":"0","data":{"id":"42","name":"Fight Club 1999 2160p","size":"34396767393","smallDescr":"","category":"419","labelsNew":[],"imdb":"tt0137523","douban":"","status":{"seeders":"79","leechers":"0","timesCompleted":"199","discount":"PERCENT_50","discountEndTime":null,"status":"NORMAL"}}}`)
	}))
	defer upstream.Close()
	client := NewClient("test-key")
	client.primary, client.fallback = upstream.URL+"/", ""
	row, err := client.Detail("42")
	if err != nil || row.ID != "42" || row.Status.Seeders != 79 || row.Status.Discount != "PERCENT_50" {
		t.Fatalf("got %+v, %v", row, err)
	}
}

func TestMemberProfileShapes(t *testing.T) {
	for _, data := range []string{
		`{"member":{"uploaded":"120","downloaded":"34"}}`,
		`{"member":{},"memberCount":{"uploaded":"120","downloaded":"34"}}`,
	} {
		t.Run(data, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/member/profile" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				fmt.Fprintf(w, `{"code":"0","data":%s}`, data)
			}))
			defer upstream.Close()
			client := NewClient("test-key")
			client.primary, client.fallback = upstream.URL+"/", ""
			profile, err := client.MemberProfile()
			if err != nil || profile.Uploaded != 120 || profile.Downloaded != 34 {
				t.Fatalf("got %+v, %v", profile, err)
			}
		})
	}
}

func TestDownloadTorrentUsesSignedURL(t *testing.T) {
	const torrent = "d4:infod4:name4:testee"
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/torrent/download":
			fmt.Fprint(w, `{"code":"1"}`)
		case "/torrent/genDlToken":
			if r.Method != http.MethodPost || r.Header.Get("x-api-key") != "test-key" ||
				r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" || r.FormValue("id") != "42" {
				t.Error("invalid signed URL request")
			}
			fmt.Fprintf(w, `{"code":"0","data":"https://%s/rss/dlv2?token=private"}`, r.Host)
		case "/rss/dlv2":
			if r.URL.Query().Get("token") != "private" {
				t.Error("missing download token")
			}
			http.Redirect(w, r, "/relay", http.StatusFound)
		case "/relay":
			if r.Method != http.MethodGet || r.Header.Get("x-api-key") != "" || r.Header.Get("Referer") != "" ||
				r.Header.Get("User-Agent") != browserUserAgent {
				t.Error("incorrect signed download headers")
			}
			fmt.Fprint(w, torrent)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer upstream.Close()
	client := NewClient("test-key")
	client.primary, client.fallback, client.http = upstream.URL+"/", "", upstream.Client()
	data, err := client.DownloadTorrent("42")
	if err != nil || string(data) != torrent {
		t.Fatalf("got %q, %v", data, err)
	}
}

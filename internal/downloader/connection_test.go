package downloader

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"ezmovie/internal/config"
)

func TestTransmissionSessionNegotiation(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusConflict} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			requests := make(chan string, 2)
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/transmission/rpc" {
					t.Errorf("got %s %s", r.Method, r.URL.Path)
				}
				user, password, ok := r.BasicAuth()
				if !ok || user != "test-user" || password != "test-password" {
					t.Error("incorrect authentication")
				}
				var body struct{ Method string }
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Method != "session-get" {
					t.Errorf("got %+v, %v", body, err)
				}
				session := r.Header.Get("X-Transmission-Session-Id")
				requests <- session
				if session != "test-session" {
					w.Header().Set("X-Transmission-Session-Id", "test-session")
					w.WriteHeader(status)
					return
				}
				_, _ = io.WriteString(w, `{"result":"success"}`)
			}))
			defer upstream.Close()

			settings := config.Downloader{Type: "transmission", Host: upstream.URL, Username: "test-user", Password: "test-password"}
			if err := TestConnection(t.Context(), settings); err != nil {
				t.Fatal(err)
			}
			close(requests)
			if len(requests) != 2 || <-requests != "" || <-requests != "test-session" {
				t.Fatal("did not submit an initial request and a session retry")
			}
		})
	}
}

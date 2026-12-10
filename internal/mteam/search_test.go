package mteam

import (
	"os"
	"strings"
	"testing"
)

func TestParseSearchResponse(t *testing.T) {
	body, err := os.ReadFile("testdata/sample-search.json")
	if err != nil {
		t.Fatal(err)
	}

	torrents, err := ParseSearchResponse(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(torrents) != 2 {
		t.Fatalf("got %d torrents, want 2", len(torrents))
	}
	first := torrents[0]
	if first.ID != "10001" || first.Size != 42_949_672_960 {
		t.Errorf("got ID %q and size %d, want 10001 and 42949672960", first.ID, first.Size)
	}
	status := first.Status
	if status.Seeders != 27 || status.Leechers != 5 || status.TimesCompleted != 142 {
		t.Errorf("unexpected counts: %+v", status)
	}
	if status.Discount != "__2X_FREE__" || status.Status != "NORMAL" {
		t.Errorf("unexpected discount or status: %+v", status)
	}
	if len(first.LabelsNew) != 1 || first.LabelsNew[0] != "4k" {
		t.Errorf("got labels %v, want [4k]", first.LabelsNew)
	}
	if second := torrents[1].Status; second.Seeders != 0 || second.Discount != "FREE" {
		t.Errorf("got status %+v, want zero seeders and FREE", second)
	}
}

func TestParseSearchResponseInvalidNumber(t *testing.T) {
	body, err := os.ReadFile("testdata/sample-search.json")
	if err != nil {
		t.Fatal(err)
	}
	badBody := strings.Replace(string(body), `"seeders": "27"`, `"seeders": "unknown"`, 1)
	_, err = ParseSearchResponse([]byte(badBody))
	if err == nil || !strings.Contains(err.Error(), "seeders") {
		t.Fatalf("got %v, want an error identifying seeders", err)
	}
}

func TestParseSearchResponseEnvelopes(t *testing.T) {
	torrents, err := ParseSearchResponse([]byte(`{"code":"0","data":{"data":[]}}`))
	if err != nil || len(torrents) != 0 {
		t.Fatalf("got %v, %v, want an empty result", torrents, err)
	}
	for _, body := range []string{
		`{"code":"1","message":"failed"}`,
		`{"code":"0"}`,
		`{"code":`,
	} {
		if _, err := ParseSearchResponse([]byte(body)); err == nil {
			t.Errorf("expected an error for %s", body)
		}
	}
}

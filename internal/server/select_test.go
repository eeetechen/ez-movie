package server

import (
	"testing"

	"ezmovie/internal/mteam"
)

func testTorrent(name string, size, seeds uint64, discount string) mteam.Torrent {
	return mteam.Torrent{
		ID: name, Name: name, Size: size,
		Status: mteam.TorrentStatus{Status: "NORMAL", Seeders: seeds, Discount: discount},
	}
}

func TestResolutionTier(t *testing.T) {
	for _, tc := range []struct {
		name  string
		label string
		want  int
	}{
		{"release 2160P", "", 2},
		{"release", "4K", 2},
		{"release 1080p", "uhD", 2},
		{"release 1080P", "", 1},
		{"release", "1080I", 1},
		{"release 720p", "", 0},
	} {
		torrent := mteam.Torrent{Name: tc.name, LabelsNew: []string{tc.label}}
		if got := resolutionTier(&torrent); got != tc.want {
			t.Errorf("%q %q: got %d, want %d", tc.name, tc.label, got, tc.want)
		}
	}
}

func TestSelectTorrent(t *testing.T) {
	broken := testTorrent("broken 2160p", 1, 100, "FREE")
	broken.Status.Status = "BANNED"
	unseeded := testTorrent("unseeded 2160p", 1, 0, "FREE")
	small := testTorrent("small 1080p", 10, 10, "__2X__")
	middle := testTorrent("middle 1080p", 20, 90, "")
	large := testTorrent("large 1080p", 50, 110, "")
	free := testTorrent("free 1080p", 1000, 2, "FREE")
	freeMore := testTorrent("2x free 1080p", 2000, 3, "__2X_FREE__")
	low := testTorrent("free 720p", 1, 200, "FREE")
	high := testTorrent("metered 4K", 500, 1, "")
	for _, tc := range []struct {
		name string
		rows []mteam.Torrent
		want string
	}{
		{"4K wins across tiers", []mteam.Torrent{freeMore, high, low}, high.ID},
		{"highest free seeders in tier", []mteam.Torrent{small, free, freeMore, middle}, freeMore.ID},
		{"free beats metered", []mteam.Torrent{small, free}, free.ID},
		{"size and seeder weights", []mteam.Torrent{large, small, middle}, middle.ID},
		{"size outweighs seeders at extremes", []mteam.Torrent{large, small}, small.ID},
		{"equal sizes", []mteam.Torrent{small, testTorrent("more 1080p", 10, 11, "")}, "more 1080p"},
		{"equal seeders", []mteam.Torrent{testTorrent("bigger 1080p", 11, 10, ""), small}, small.ID},
		{"excluded high tier falls back", []mteam.Torrent{broken, unseeded, low, middle}, middle.ID},
		{"fallback to lowest tier", []mteam.Torrent{broken, low}, low.ID},
		{"single metered candidate", []mteam.Torrent{small}, small.ID},
		{"no healthy candidates", []mteam.Torrent{unseeded, broken}, ""},
		{"empty candidates", nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := SelectTorrent(tc.rows)
			if tc.want == "" {
				if got != nil {
					t.Fatalf("got %s, want nil", got.ID)
				}
				return
			}
			if got == nil || got.ID != tc.want {
				t.Errorf("got %v, want %s", got, tc.want)
			}
		})
	}
}

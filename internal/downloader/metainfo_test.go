package downloader

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestTorrentHashes(t *testing.T) {
	for _, tc := range []struct {
		info string
		v1   bool
		v2   bool
	}{
		{"d4:name1:x6:pieces20:01234567890123456789e", true, false},
		{"d12:meta versioni2e4:name1:xe", false, true},
		{"d12:meta versioni2e4:name1:x6:pieces20:01234567890123456789e", true, true},
	} {
		var want string
		if tc.v1 {
			hash := sha1.Sum([]byte(tc.info))
			want = hex.EncodeToString(hash[:])
		}
		if tc.v2 {
			if tc.v1 {
				want += "|"
			}
			hash := sha256.Sum256([]byte(tc.info))
			want += hex.EncodeToString(hash[:20])
		}
		got, err := torrentHashes([]byte("d8:announce3:url4:info" + tc.info + "e"))
		if err != nil || got != want {
			t.Errorf("got %q, %v, want %q", got, err, want)
		}
	}
	for _, invalid := range []string{"", "l4:infoee", "d4:info3:fooe", "d4:infod1:xi0eeeextra", "d4:infod1:xi0ee4:infodee"} {
		if _, err := torrentHashes([]byte(invalid)); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}
}

package downloader

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
)

// The info hash covers the original encoded dictionary, including its original key order.
func torrentHashes(data []byte) (string, error) {
	invalid := errors.New("invalid torrent metainfo")
	if len(data) == 0 || data[0] != 'd' {
		return "", invalid
	}
	var hashes []string
	pos := 1
	for pos < len(data) && data[pos] != 'e' {
		key, start, ok := bencodedString(data, pos)
		if !ok {
			return "", invalid
		}
		end, ok := skipBencoded(data, start, 0)
		if !ok {
			return "", invalid
		}
		if string(key) == "info" {
			if len(hashes) != 0 || data[start] != 'd' {
				return "", invalid
			}
			info := data[start:end]
			v1, v2 := false, false
			for field := start + 1; field < end-1; {
				name, value, _ := bencodedString(data, field)
				field, _ = skipBencoded(data, value, 0)
				switch string(name) {
				case "pieces":
					v1 = true
				case "meta version":
					v2 = string(data[value:field]) == "i2e"
				}
			}
			if v1 || !v2 {
				hash := sha1.Sum(info)
				hashes = append(hashes, hex.EncodeToString(hash[:]))
			}
			if v2 {
				hash := sha256.Sum256(info)
				hashes = append(hashes, hex.EncodeToString(hash[:20]))
			}
		}
		pos = end
	}
	if pos != len(data)-1 || data[pos] != 'e' || len(hashes) == 0 {
		return "", invalid
	}
	return strings.Join(hashes, "|"), nil
}

func bencodedString(data []byte, pos int) ([]byte, int, bool) {
	start := pos
	for pos < len(data) && data[pos] >= '0' && data[pos] <= '9' {
		pos++
	}
	if pos == start || pos >= len(data) || data[pos] != ':' {
		return nil, 0, false
	}
	length, err := strconv.Atoi(string(data[start:pos]))
	pos++
	if err != nil || length > len(data)-pos {
		return nil, 0, false
	}
	return data[pos : pos+length], pos + length, true
}

func skipBencoded(data []byte, pos, depth int) (int, bool) {
	if pos >= len(data) || depth > 64 {
		return 0, false
	}
	switch data[pos] {
	case 'i':
		length := bytes.IndexByte(data[pos+1:], 'e')
		return pos + length + 2, length > 0
	case 'd', 'l':
		dictionary := data[pos] == 'd'
		pos++
		for pos < len(data) && data[pos] != 'e' {
			var ok bool
			if dictionary {
				_, pos, ok = bencodedString(data, pos)
				if !ok {
					return 0, false
				}
			}
			pos, ok = skipBencoded(data, pos, depth+1)
			if !ok {
				return 0, false
			}
		}
		return pos + 1, pos < len(data)
	default:
		_, end, ok := bencodedString(data, pos)
		return end, ok
	}
}

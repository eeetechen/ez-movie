package server

import (
	"sort"
	"strings"

	"ezmovie/internal/mteam"
)

func SelectTorrent(candidates []mteam.Torrent) *mteam.Torrent {
	order := SelectTorrentOrder(candidates)
	if len(order) == 0 {
		return nil
	}
	return &order[0]
}

// SelectTorrentOrder returns every eligible candidate in preference order:
// higher resolution tier first, free releases first inside a tier, then by
// the 0.6×size + 0.4×seeders score. Callers use the tail of the order to
// fall back when the preferred torrent is unavailable upstream.
func SelectTorrentOrder(candidates []mteam.Torrent) []mteam.Torrent {
	var tiers [3][]mteam.Torrent
	for i := range candidates {
		torrent := candidates[i]
		if eligible(&torrent) {
			tier := resolutionTier(&torrent)
			tiers[tier] = append(tiers[tier], torrent)
		}
	}
	var order []mteam.Torrent
	for i := len(tiers) - 1; i >= 0; i-- {
		order = append(order, rankInTier(tiers[i])...)
	}
	return order
}

func eligible(torrent *mteam.Torrent) bool {
	return torrent.Status.Seeders != 0 && torrent.Status.Status == "NORMAL"
}

func isFree(discount string) bool {
	return discount == "FREE" || discount == "__2X_FREE__"
}

func resolutionTier(torrent *mteam.Torrent) int {
	text := strings.ToLower(torrent.Name + " " + strings.Join(torrent.LabelsNew, " "))
	switch {
	case strings.Contains(text, "2160p"), strings.Contains(text, "4k"), strings.Contains(text, "uhd"):
		return 2
	case strings.Contains(text, "1080p"), strings.Contains(text, "1080i"):
		return 1
	default:
		return 0
	}
}

// rankInTier orders a tier's torrents: free releases first by seeders, then
// by the 0.6×size + 0.4×seeders score (bigger and better-seeded first).
func rankInTier(torrents []mteam.Torrent) []mteam.Torrent {
	if len(torrents) == 0 {
		return nil
	}
	first := &torrents[0]
	minSize, maxSize := first.Size, first.Size
	minSeeds, maxSeeds := first.Status.Seeders, first.Status.Seeders
	var free []mteam.Torrent
	for i := range torrents {
		torrent := &torrents[i]
		seeds := torrent.Status.Seeders
		if isFree(torrent.Status.Discount) {
			free = append(free, *torrent)
		}
		minSize, maxSize = min(minSize, torrent.Size), max(maxSize, torrent.Size)
		minSeeds, maxSeeds = min(minSeeds, seeds), max(maxSeeds, seeds)
	}

	score := func(torrent *mteam.Torrent) float64 {
		sizeScore, seedScore := 1.0, 1.0
		if minSize != maxSize {
			sizeScore = float64(maxSize-torrent.Size) / float64(maxSize-minSize)
		}
		if minSeeds != maxSeeds {
			seedScore = float64(torrent.Status.Seeders-minSeeds) / float64(maxSeeds-minSeeds)
		}
		return 0.6*sizeScore + 0.4*seedScore
	}

	ranked := make([]mteam.Torrent, len(torrents))
	copy(ranked, torrents)
	sort.SliceStable(ranked, func(i, j int) bool {
		a, b := &ranked[i], &ranked[j]
		aFree, bFree := isFree(a.Status.Discount), isFree(b.Status.Discount)
		if aFree != bFree {
			return aFree
		}
		if aFree {
			return a.Status.Seeders > b.Status.Seeders
		}
		return score(a) > score(b)
	})
	return ranked
}

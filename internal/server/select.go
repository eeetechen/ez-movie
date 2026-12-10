package server

import (
	"strings"

	"ezmovie/internal/mteam"
)

func SelectTorrent(candidates []mteam.Torrent) *mteam.Torrent {
	var tiers [3][]*mteam.Torrent
	for i := range candidates {
		torrent := &candidates[i]
		if eligible(torrent) {
			tier := resolutionTier(torrent)
			tiers[tier] = append(tiers[tier], torrent)
		}
	}
	for i := len(tiers) - 1; i >= 0; i-- {
		if len(tiers[i]) > 0 {
			return selectInTier(tiers[i])
		}
	}
	return nil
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

func selectInTier(torrents []*mteam.Torrent) *mteam.Torrent {
	first := torrents[0]
	minSize, maxSize := first.Size, first.Size
	minSeeds, maxSeeds := first.Status.Seeders, first.Status.Seeders
	var free *mteam.Torrent
	for _, torrent := range torrents {
		seeds := torrent.Status.Seeders
		if isFree(torrent.Status.Discount) && (free == nil || seeds > free.Status.Seeders) {
			free = torrent
		}
		minSize, maxSize = min(minSize, torrent.Size), max(maxSize, torrent.Size)
		minSeeds, maxSeeds = min(minSeeds, seeds), max(maxSeeds, seeds)
	}
	if free != nil {
		return free
	}

	best, bestScore := first, -1.0
	for _, torrent := range torrents {
		sizeScore, seedScore := 1.0, 1.0
		if minSize != maxSize {
			sizeScore = float64(maxSize-torrent.Size) / float64(maxSize-minSize)
		}
		if minSeeds != maxSeeds {
			seedScore = float64(torrent.Status.Seeders-minSeeds) / float64(maxSeeds-minSeeds)
		}
		score := 0.6*sizeScore + 0.4*seedScore
		if score > bestScore {
			best, bestScore = torrent, score
		}
	}
	return best
}

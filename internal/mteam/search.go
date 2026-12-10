package mteam

import (
	"fmt"
	"strconv"
)

type Torrent struct {
	ID         string
	Name       string
	SmallDescr string
	Size       uint64
	Category   string
	LabelsNew  []string
	IMDb       string
	Douban     string
	Status     TorrentStatus
}

type TorrentStatus struct {
	Seeders         uint64 `json:"seeders"`
	Leechers        uint64 `json:"leechers"`
	TimesCompleted  uint64 `json:"timesCompleted"`
	Discount        string `json:"discount"`
	DiscountEndTime string `json:"discountEndTime"`
	Status          string `json:"status"`
}

type searchTorrent struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	SmallDescr string   `json:"smallDescr"`
	Size       string   `json:"size"`
	Category   string   `json:"category"`
	LabelsNew  []string `json:"labelsNew"`
	IMDb       string   `json:"imdb"`
	Douban     string   `json:"douban"`
	Status     struct {
		Seeders         string `json:"seeders"`
		Leechers        string `json:"leechers"`
		TimesCompleted  string `json:"timesCompleted"`
		Discount        string `json:"discount"`
		DiscountEndTime string `json:"discountEndTime"`
		Status          string `json:"status"`
	} `json:"status"`
}

// ParseSearchResponse decodes a page of M-Team torrents.
func ParseSearchResponse(body []byte) ([]Torrent, error) {
	var page struct {
		Torrents []searchTorrent `json:"data"`
	}
	if err := decodeResponse(body, &page); err != nil {
		return nil, err
	}

	torrents := make([]Torrent, 0, len(page.Torrents))
	for _, row := range page.Torrents {
		torrent, err := row.parse()
		if err != nil {
			return nil, err
		}
		torrents = append(torrents, torrent)
	}
	return torrents, nil
}

func (row searchTorrent) parse() (Torrent, error) {
	size, err := parseNumber(row.ID, "size", row.Size)
	if err != nil {
		return Torrent{}, err
	}
	seeders, err := parseNumber(row.ID, "status.seeders", row.Status.Seeders)
	if err != nil {
		return Torrent{}, err
	}
	leechers, err := parseNumber(row.ID, "status.leechers", row.Status.Leechers)
	if err != nil {
		return Torrent{}, err
	}
	completed, err := parseNumber(row.ID, "status.timesCompleted", row.Status.TimesCompleted)
	if err != nil {
		return Torrent{}, err
	}
	return Torrent{
		ID: row.ID, Name: row.Name, SmallDescr: row.SmallDescr, Size: size,
		Category: row.Category, LabelsNew: row.LabelsNew, IMDb: row.IMDb, Douban: row.Douban,
		Status: TorrentStatus{
			Seeders: seeders, Leechers: leechers, TimesCompleted: completed,
			Discount: row.Status.Discount, DiscountEndTime: row.Status.DiscountEndTime,
			Status: row.Status.Status,
		},
	}, nil
}

func parseNumber(id, field, value string) (uint64, error) {
	number, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("torrent %q field %s: %w", id, field, err)
	}
	return number, nil
}

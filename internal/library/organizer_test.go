package library

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func fixtureFile(t *testing.T, root, name, content string) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func assertArchive(t *testing.T, source, archive string, linked bool) {
	t.Helper()
	original, err := os.Stat(source)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := os.Stat(archive)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(original, saved) != linked {
		t.Errorf("unexpected inode relationship for %s", archive)
	}
	a, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(archive)
	if err != nil || string(a) != string(b) {
		t.Fatalf("archive contents differ: %q, %q, %v", a, b, err)
	}
}

func TestOrganizeMovie(t *testing.T) {
	downloads, library := t.TempDir(), t.TempDir()
	video := fixtureFile(t, downloads, "release/original.mkv", "video")
	subtitle := fixtureFile(t, downloads, "release/original.srt", "subtitle")
	junk := fixtureFile(t, downloads, "release/metadata.nfo", "junk")
	archive := Archive{Type: "movie", Title: "Fight Club", Year: 1999, Resolution: "2160p", LibraryDir: library}
	paths := []string{video, subtitle, junk}
	for range 2 {
		method, err := Organize(archive, downloads, paths)
		if err != nil || method != "hardlink" {
			t.Fatalf("archive: %s, %v", method, err)
		}
	}
	dir := filepath.Join(library, "Movies", "Fight Club (1999)")
	assertArchive(t, video, filepath.Join(dir, "Fight Club (1999) [2160p].mkv"), true)
	assertArchive(t, subtitle, filepath.Join(dir, "Fight Club (1999) [2160p].srt"), true)
	if files, err := os.ReadDir(dir); err != nil || len(files) != 2 {
		t.Errorf("archive directory contains %d files, error %v", len(files), err)
	}
	if _, err := os.Stat(junk); err != nil {
		t.Errorf("original junk file changed: %v", err)
	}
}

func TestOrganizeEpisodesWithCopyFallback(t *testing.T) {
	downloads, library := t.TempDir(), t.TempDir()
	a := fixtureFile(t, downloads, "release/Series.S02E01.mkv", "first")
	b := fixtureFile(t, downloads, "release/Series.S02E02.mkv", "second")
	archive := Archive{Type: "tv", Title: "Series", Year: 2020, Resolution: "1080p", LibraryDir: library}
	paths := []string{a, b}
	method, err := organize(archive, downloads, paths, func(src, dest string) error {
		if src == b || filepath.Base(src) == filepath.Base(b) {
			return &os.LinkError{Op: "link", Old: src, New: dest, Err: syscall.EXDEV}
		}
		return os.Link(src, dest)
	})
	if err != nil || method != "copy" {
		t.Fatalf("archive: %s, %v", method, err)
	}
	dir := filepath.Join(library, "TV", "Series (2020)", "Season 02")
	assertArchive(t, a, filepath.Join(dir, "Series S02E01 [1080p].mkv"), true)
	assertArchive(t, b, filepath.Join(dir, "Series S02E02 [1080p].mkv"), false)
	method, err = Organize(archive, downloads, paths)
	if err != nil || method != "copy" {
		t.Fatalf("archive retry: %s, %v", method, err)
	}
}

func TestOrganizeEpisodeLessPackInCopyMode(t *testing.T) {
	downloads, library := t.TempDir(), t.TempDir()
	video := fixtureFile(t, downloads, "Release/Disc 1/Feature.m2ts", "video")
	subtitle := fixtureFile(t, downloads, "Release/Disc 1/Feature.ass", "subtitle")
	junk := fixtureFile(t, downloads, "Release/Artwork.jpg", "junk")
	archive := Archive{Type: "tv", Title: "Series", Year: 2020, Torrent: "Release S03",
		Resolution: "1080p", LibraryDir: library, Method: "copy"}
	method, err := organize(archive, downloads, []string{video, subtitle, junk}, func(_, _ string) error {
		t.Fatal("copy mode called the link function")
		return nil
	})
	if err != nil || method != "copy" {
		t.Fatalf("archive: %s, %v", method, err)
	}
	dir := filepath.Join(library, "TV", "Series (2020)", "Season 03")
	assertArchive(t, video, filepath.Join(dir, "Disc 1", "Feature.m2ts"), false)
	assertArchive(t, subtitle, filepath.Join(dir, "Disc 1", "Feature.ass"), false)
	if _, err := os.Stat(filepath.Join(dir, "Artwork.jpg")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("junk file unexpectedly archived: %v", err)
	}
}

func TestOrganizeRefusesWritesIntoDownloadDir(t *testing.T) {
	downloads := t.TempDir()
	video := fixtureFile(t, downloads, "movie.mkv", "source")
	library := filepath.Join(downloads, "archive")
	archive := Archive{Type: "movie", Title: "Movie", LibraryDir: library}
	if _, err := Organize(archive, downloads, []string{video}); err == nil {
		t.Fatal("archived inside the download directory")
	}
	if _, err := os.Stat(library); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("created an archive directory under the download path: %v", err)
	}
}

package library

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

type Archive struct {
	Type       string `json:"type"`
	Title      string `json:"title"`
	Year       int    `json:"year"`
	Torrent    string `json:"torrent"`
	Resolution string `json:"resolution"`
	LibraryDir string `json:"libraryDir"`
	Method     string `json:"method"`
}

var (
	episodePattern = regexp.MustCompile(`(?i)S([0-9]{1,3})[ ._-]*E([0-9]{1,3})((?:-?E[0-9]{1,3})*)`)
	seasonPattern  = regexp.MustCompile(`(?i)(?:^|[ ._/-])(?:S|Season[ ._-]+)([0-9]{1,3})(?:$|[ ._/-])`)
	moreEpisodes   = regexp.MustCompile(`[0-9]{1,3}`)
	archiveMu      sync.Mutex
)

func Organize(archive Archive, downloadDir string, files []string) (string, error) {
	return organize(archive, downloadDir, files, os.Link)
}

func organize(archive Archive, downloadDir string, files []string, link func(string, string) error) (string, error) {
	if !filepath.IsAbs(archive.LibraryDir) || !filepath.IsAbs(downloadDir) {
		return "", errors.New("library and download paths must be absolute")
	}
	dir, err := filepath.EvalSymlinks(downloadDir)
	if err != nil {
		return "", err
	}
	base, err := resolvePath(archive.LibraryDir)
	if err != nil {
		return "", err
	}
	title := safeName(archive.Title)
	canonical := title
	if archive.Year > 0 {
		canonical = fmt.Sprintf("%s (%d)", title, archive.Year)
	}
	resolution := ""
	if archive.Resolution != "" {
		resolution = " [" + safeName(archive.Resolution) + "]"
	}

	var root *os.Root
	defer func() {
		if root != nil {
			root.Close()
		}
	}()
	var method string
	sources := slices.Clone(files)
	slices.Sort(sources)
	videoCount := 0
	for _, name := range sources {
		if videoFile(strings.ToLower(filepath.Ext(name))) {
			videoCount++
		}
	}
	for _, name := range sources {
		ext := strings.ToLower(filepath.Ext(name))
		if !videoFile(ext) && !slices.Contains([]string{".srt", ".ass", ".ssa", ".sub", ".vtt"}, ext) {
			continue
		}
		src, err := filepath.EvalSymlinks(name)
		if err != nil {
			return "", err
		}
		if !within(dir, src) {
			return "", errors.New("media file is outside the download directory")
		}
		relative, err := filepath.Rel(downloadDir, name)
		if err != nil || !filepath.IsLocal(relative) {
			return "", errors.New("invalid media file path")
		}
		dest := filepath.Join("Movies", canonical, canonical+resolution+ext)
		if archive.Type == "tv" {
			dest = tvDestination(archive.Torrent, title, canonical, resolution, relative, ext, videoCount == 1)
		}
		parent, err := resolvePath(filepath.Join(base, filepath.Dir(dest)))
		if err != nil {
			return "", err
		}
		if !within(base, parent) || within(dir, parent) {
			return "", errors.New("archive would write outside the library or inside the download directory")
		}
		if root == nil {
			if err := os.MkdirAll(base, 0755); err != nil {
				return "", err
			}
			root, err = os.OpenRoot(base)
			if err != nil {
				return "", err
			}
		}
		if err := root.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return "", err
		}
		used, err := archiveFile(root, src, dest, archive.Method == "copy", link)
		if err != nil {
			return "", err
		}
		if method == "" || used == "copy" {
			method = used
		}
	}
	if method == "" {
		return "", errors.New("no media files to organize")
	}
	return method, nil
}

func videoFile(ext string) bool {
	switch ext {
	case ".mkv", ".mp4", ".avi", ".ts", ".m2ts", ".iso", ".wmv", ".mov", ".flv", ".webm":
		return true
	}
	return false
}

func tvDestination(torrent, title, canonical, resolution, relative, ext string, singleVideo bool) string {
	base := filepath.Join("TV", canonical)
	name := filepath.Base(relative)
	match := episodePattern.FindStringSubmatch(name)
	if match == nil {
		match = episodePattern.FindStringSubmatch(filepath.Dir(relative))
	}
	if match == nil && singleVideo {
		match = episodePattern.FindStringSubmatch(torrent)
	}
	if match != nil {
		season, _ := strconv.Atoi(match[1])
		episode, _ := strconv.Atoi(match[2])
		number := fmt.Sprintf("S%02dE%02d", season, episode)
		for _, additional := range moreEpisodes.FindAllString(match[3], -1) {
			value, _ := strconv.Atoi(additional)
			number += fmt.Sprintf("E%02d", value)
		}
		return filepath.Join(base, fmt.Sprintf("Season %02d", season), title+" "+number+resolution+ext)
	}

	// For episode-less packs, keep the filtered internal layout under a canonical folder.
	parts := strings.Split(filepath.ToSlash(relative), "/")
	season := seasonPattern.FindStringSubmatch(filepath.ToSlash(relative))
	if season == nil {
		season = seasonPattern.FindStringSubmatch(torrent)
	}
	if season != nil {
		number, _ := strconv.Atoi(season[1])
		base = filepath.Join(base, fmt.Sprintf("Season %02d", number))
	} else {
		base = filepath.Join(base, canonical+resolution)
	}
	if len(parts) > 1 {
		parts = parts[1:]
	}
	for i := range parts {
		parts[i] = safeName(parts[i])
	}
	return filepath.Join(base, filepath.Join(parts...))
}

func safeName(name string) string {
	name = strings.Map(func(char rune) rune {
		if unicode.IsControl(char) || strings.ContainsRune(`<>:"/\|?*`, char) {
			return '_'
		}
		return char
	}, name)
	name = strings.Trim(name, " .")
	if name == "" {
		return "_"
	}
	return name
}

func within(root, name string) bool {
	relative, err := filepath.Rel(root, name)
	return err == nil && filepath.IsLocal(relative)
}

// Resolve symlinks in existing ancestors even when the destination is new.
func resolvePath(name string) (string, error) {
	resolved, err := filepath.EvalSymlinks(name)
	if !errors.Is(err, os.ErrNotExist) {
		return resolved, err
	}
	parent := filepath.Dir(name)
	if parent == name {
		return "", err
	}
	resolved, err = resolvePath(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(resolved, filepath.Base(name)), nil
}

func archiveFile(root *os.Root, source, dest string, forceCopy bool, link func(string, string) error) (string, error) {
	archiveMu.Lock()
	defer archiveMu.Unlock()

	sourceInfo, err := os.Lstat(source)
	if err != nil {
		return "", err
	}
	if !sourceInfo.Mode().IsRegular() {
		return "", errors.New("media source is not a regular file")
	}
	input, err := os.Open(source)
	if err != nil {
		return "", err
	}
	defer input.Close()
	info, err := input.Stat()
	if err != nil {
		return "", err
	}
	if !os.SameFile(sourceInfo, info) {
		return "", errors.New("media source changed before opening")
	}

	name := dest
	for suffix := 2; ; suffix++ {
		existing, err := root.Lstat(name)
		if errors.Is(err, os.ErrNotExist) {
			if !forceCopy {
				if err := link(source, filepath.Join(root.Name(), name)); err == nil {
					return "hardlink", nil
				} else if errors.Is(err, os.ErrExist) {
					continue
				} else {
					log.Printf("Hardlink for %q failed, copying: %v", filepath.Base(name), err)
				}
			}
			return "copy", copyFile(root, input, info, name)
		}
		if err != nil {
			return "", err
		}
		if os.SameFile(info, existing) {
			if !forceCopy {
				return "hardlink", nil
			}
		} else if existing.Mode().IsRegular() && existing.Size() == info.Size() {
			same, err := sameContents(root, input, name)
			if err != nil {
				return "", err
			}
			if same {
				return "copy", nil
			}
		}
		ext := filepath.Ext(dest)
		name = fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(dest, ext), suffix, ext)
	}
}

func sameContents(root *os.Root, input *os.File, name string) (bool, error) {
	other, err := root.Open(name)
	if err != nil {
		return false, err
	}
	defer other.Close()
	if _, err := input.Seek(0, io.SeekStart); err != nil {
		return false, err
	}
	a, b := make([]byte, 64<<10), make([]byte, 64<<10)
	for {
		n, err := io.ReadFull(input, a)
		m, otherErr := io.ReadFull(other, b)
		if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
			return false, err
		}
		if otherErr != nil && !errors.Is(otherErr, io.EOF) && !errors.Is(otherErr, io.ErrUnexpectedEOF) {
			return false, otherErr
		}
		if n != m || !bytes.Equal(a[:n], b[:m]) {
			return false, nil
		}
		if err != nil {
			return otherErr != nil, nil
		}
	}
}

func copyFile(root *os.Root, input *os.File, info os.FileInfo, name string) error {
	if _, err := input.Seek(0, io.SeekStart); err != nil {
		return err
	}
	temp := filepath.Join(filepath.Dir(name), ".ezmovie-"+rand.Text()+".part")
	output, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}
	defer root.Remove(temp)
	log.Printf("Copying %q (%d bytes)", filepath.Base(name), info.Size())
	written, err := io.Copy(output, input)
	if closeErr := output.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if written != info.Size() {
		return errors.New("media file changed during copy")
	}
	if err := root.Rename(temp, name); err != nil {
		return err
	}
	log.Printf("Copied %q (%d/%d bytes)", filepath.Base(name), written, info.Size())
	return nil
}

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

type group struct {
	size  int64
	files []string
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func human(n int64) string {
	units := []string{"B", "KB", "MB", "GB", "TB"}
	f := float64(n)
	i := 0
	for f >= 1024 && i < len(units)-1 {
		f /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f %s", f, units[i])
}

func main() {
	dir := flag.String("dir", ".", "folder to scan")
	min := flag.Int64("min", 1, "skip files smaller than this many bytes")
	flag.Parse()

	// step 1: group files by size, only same-size files can be duplicates
	bySize := map[int64][]string{}
	total := 0
	filepath.WalkDir(*dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // can't read it, just move on
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() < *min {
			return nil
		}
		bySize[info.Size()] = append(bySize[info.Size()], p)
		total++
		return nil
	})

	// step 2: hash only the files that share a size with another file
	var groups []group
	for size, paths := range bySize {
		if len(paths) < 2 {
			continue
		}
		byHash := map[string][]string{}
		for _, p := range paths {
			h, err := hashFile(p)
			if err != nil {
				continue
			}
			byHash[h] = append(byHash[h], p)
		}
		for _, files := range byHash {
			if len(files) > 1 {
				sort.Strings(files)
				groups = append(groups, group{size, files})
			}
		}
	}

	if len(groups) == 0 {
		fmt.Printf("scanned %d files, no duplicates found\n", total)
		return
	}

	// biggest wasted space first
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].size*int64(len(groups[i].files)-1) >
			groups[j].size*int64(len(groups[j].files)-1)
	})

	var wasted int64
	for i, g := range groups {
		fmt.Printf("[%d] %s each, %d copies\n", i+1, human(g.size), len(g.files))
		for _, f := range g.files {
			fmt.Println("   ", f)
		}
		fmt.Println()
		wasted += g.size * int64(len(g.files)-1)
	}
	fmt.Printf("scanned %d files, %d duplicate groups, about %s wasted\n",
		total, len(groups), human(wasted))
}

package ingest

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Evidence struct {
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	Modified  string `json:"modified"`
	Extension string `json:"extension"`
	SHA256    string `json:"sha256"`
}

type Catalog struct {
	Version string     `json:"version"`
	Root    string     `json:"root"`
	Files   []Evidence `json:"files"`
}

func Scan(root string) (Catalog, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return Catalog{}, fmt.Errorf("resolve evidence path: %w", err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return Catalog{}, fmt.Errorf("stat evidence path: %w", err)
	}
	if !info.IsDir() {
		return Catalog{}, fmt.Errorf("evidence path must be a directory: %s", root)
	}

	catalog := Catalog{Version: "0.1", Root: filepath.ToSlash(root), Files: []Evidence{}}
	err = filepath.WalkDir(absRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() && entry.Name() == ".damnaudit" {
			return filepath.SkipDir
		}
		if entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		fileInfo, statErr := entry.Info()
		if statErr != nil {
			return statErr
		}
		fingerprint, hashErr := hashFile(path)
		if hashErr != nil {
			return fmt.Errorf("hash %s: %w", path, hashErr)
		}
		rel, relErr := filepath.Rel(absRoot, path)
		if relErr != nil {
			return relErr
		}
		ext := strings.ToLower(filepath.Ext(path))
		catalog.Files = append(catalog.Files, Evidence{
			Path: filepath.ToSlash(rel), Size: fileInfo.Size(),
			Modified:  fileInfo.ModTime().UTC().Format(time.RFC3339),
			Extension: ext, SHA256: fingerprint,
		})
		return nil
	})
	if err != nil {
		return Catalog{}, fmt.Errorf("scan evidence: %w", err)
	}
	sort.Slice(catalog.Files, func(i, j int) bool { return catalog.Files[i].Path < catalog.Files[j].Path })
	return catalog, nil
}

func Read(path string) (Catalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Catalog{}, err
	}
	var catalog Catalog
	if err := json.Unmarshal(data, &catalog); err != nil {
		return Catalog{}, fmt.Errorf("decode catalog: %w", err)
	}
	return catalog, nil
}

func Write(path string, catalog Catalog) error {
	data, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func hashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

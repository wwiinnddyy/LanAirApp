// Command indexbuilder generates market/index.json from official-plugins.json
// and validates every .lmdpkg archive's manifest.json, runtime, entry file, and SHA-256.
package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type registryFile struct {
	SourceID   string          `json:"sourceId"`
	SourceName string          `json:"sourceName"`
	Plugins    []registryEntry `json:"plugins"`
}

type registryEntry struct {
	ID            string   `json:"id"`
	PackageFile   string   `json:"packageFile"`
	DownloadURL   string   `json:"downloadUrl"`
	RepositoryURL string   `json:"repositoryUrl,omitempty"`
	ReadmeURL     string   `json:"readmeUrl,omitempty"`
	Tags          []string `json:"tags,omitempty"`
	ReleaseNotes  string   `json:"releaseNotes,omitempty"`
	PublishedAt   string   `json:"publishedAt,omitempty"`
}

type packageManifest struct {
	ManifestVersion int             `json:"manifestVersion"`
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Version         string          `json:"version"`
	Author          string          `json:"author"`
	Description     string          `json:"description"`
	Runtime         string          `json:"runtime"`
	Entry           string          `json:"entry"`
	Permissions     []string        `json:"permissions"`
	Widgets         []widgetSummary `json:"widgets"`
}

type widgetSummary struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category,omitempty"`
	Summary  string `json:"summary,omitempty"`
}

type marketIndex struct {
	SchemaVersion string        `json:"schemaVersion"`
	SourceID      string        `json:"sourceId"`
	SourceName    string        `json:"sourceName"`
	GeneratedAt   string        `json:"generatedAt"`
	Plugins       []marketEntry `json:"plugins"`
}

type marketEntry struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Description     string          `json:"description,omitempty"`
	Author          string          `json:"author,omitempty"`
	Version         string          `json:"version"`
	ManifestVersion int             `json:"manifestVersion"`
	Runtime         string          `json:"runtime"`
	Entry           string          `json:"entry"`
	Permissions     []string        `json:"permissions,omitempty"`
	Tags            []string        `json:"tags,omitempty"`
	DownloadURL     string          `json:"downloadUrl"`
	SHA256          string          `json:"sha256"`
	SizeBytes       int64           `json:"sizeBytes"`
	RepositoryURL   string          `json:"repositoryUrl,omitempty"`
	ReadmeURL       string          `json:"readmeUrl,omitempty"`
	ReleaseNotes    string          `json:"releaseNotes,omitempty"`
	PublishedAt     string          `json:"publishedAt,omitempty"`
	Widgets         []widgetSummary `json:"widgets"`
}

func main() {
	regPath := flag.String("registry", "market/registry/official-plugins.json", "path to registry json")
	outPath := flag.String("output", "market/index.json", "path to output index json")
	flag.Parse()

	raw, err := os.ReadFile(*regPath)
	if err != nil {
		fatalf("read registry: %v", err)
	}
	var reg registryFile
	if err := json.Unmarshal(raw, &reg); err != nil {
		fatalf("parse registry: %v", err)
	}
	if reg.SourceID == "" || reg.SourceName == "" {
		fatalf("registry missing sourceId or sourceName")
	}

	seen := map[string]bool{}
	entries := make([]marketEntry, 0, len(reg.Plugins))
	for _, r := range reg.Plugins {
		if r.PackageFile == "" {
			fatalf("plugin %q missing packageFile", r.ID)
		}
		if !strings.HasPrefix(r.DownloadURL, "https://") {
			fatalf("plugin %q downloadUrl must use https://", r.ID)
		}
		m, sum, sz, err := inspectPackage(r.PackageFile)
		if err != nil {
			fatalf("inspect %s: %v", r.PackageFile, err)
		}
		if r.ID != "" && r.ID != m.ID {
			fatalf("registry id %q != manifest id %q", r.ID, m.ID)
		}
		if seen[m.ID] {
			fatalf("duplicate plugin id %q", m.ID)
		}
		seen[m.ID] = true
		if m.ManifestVersion == 0 {
			m.ManifestVersion = 1
		}
		pub := r.PublishedAt
		if pub == "" {
			pub = time.Now().UTC().Format(time.RFC3339)
		}
		entries = append(entries, marketEntry{
			ID:              m.ID,
			Name:            m.Name,
			Description:     m.Description,
			Author:          m.Author,
			Version:         m.Version,
			ManifestVersion: m.ManifestVersion,
			Runtime:         m.Runtime,
			Entry:           m.Entry,
			Permissions:     m.Permissions,
			Tags:            r.Tags,
			DownloadURL:     r.DownloadURL,
			SHA256:          sum,
			SizeBytes:       sz,
			RepositoryURL:   r.RepositoryURL,
			ReadmeURL:       r.ReadmeURL,
			ReleaseNotes:    r.ReleaseNotes,
			PublishedAt:     pub,
			Widgets:         m.Widgets,
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].ID < entries[j].ID
	})

	idx := marketIndex{
		SchemaVersion: "1.0.0",
		SourceID:      reg.SourceID,
		SourceName:    reg.SourceName,
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
		Plugins:       entries,
	}
	outBytes, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		fatalf("marshal index: %v", err)
	}
	outBytes = append(outBytes, '\n')
	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		fatalf("mkdir output: %v", err)
	}
	if err := os.WriteFile(*outPath, outBytes, 0o644); err != nil {
		fatalf("write index: %v", err)
	}
	fmt.Printf("Generated %s with %d plugin(s)\n", *outPath, len(entries))
}

func inspectPackage(path string) (packageManifest, string, int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return packageManifest{}, "", 0, err
	}
	f, err := os.Open(path)
	if err != nil {
		return packageManifest{}, "", 0, err
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		_ = f.Close()
		return packageManifest{}, "", 0, err
	}
	_ = f.Close()
	sum := hex.EncodeToString(h.Sum(nil))

	zr, err := zip.OpenReader(path)
	if err != nil {
		return packageManifest{}, "", 0, err
	}
	defer zr.Close()

	files := map[string]*zip.File{}
	for _, zf := range zr.File {
		norm := filepath.ToSlash(filepath.Clean(strings.ReplaceAll(zf.Name, `\`, "/")))
		if norm == "." || strings.HasPrefix(norm, "..") || strings.HasPrefix(norm, "/") {
			return packageManifest{}, "", 0, fmt.Errorf("unsafe zip entry %q", zf.Name)
		}
		files[norm] = zf
	}
	mf, ok := files["manifest.json"]
	if !ok {
		return packageManifest{}, "", 0, fmt.Errorf("missing root manifest.json")
	}
	rc, err := mf.Open()
	if err != nil {
		return packageManifest{}, "", 0, err
	}
	raw, err := io.ReadAll(io.LimitReader(rc, 1<<20))
	_ = rc.Close()
	if err != nil {
		return packageManifest{}, "", 0, err
	}
	var m packageManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return packageManifest{}, "", 0, fmt.Errorf("parse manifest.json: %w", err)
	}
	m.Runtime = strings.ToLower(strings.TrimSpace(m.Runtime))
	if m.ID == "" || m.Name == "" || m.Version == "" {
		return packageManifest{}, "", 0, fmt.Errorf("manifest missing id/name/version")
	}
	if m.Runtime != "js" && m.Runtime != "wasm" {
		return packageManifest{}, "", 0, fmt.Errorf("unsupported runtime %q (expected js or wasm)", m.Runtime)
	}
	entryNorm := filepath.ToSlash(filepath.Clean(strings.ReplaceAll(m.Entry, `\`, "/")))
	if _, ok := files[entryNorm]; !ok {
		return packageManifest{}, "", 0, fmt.Errorf("missing entry file %q inside archive", m.Entry)
	}
	if len(m.Widgets) == 0 {
		return packageManifest{}, "", 0, fmt.Errorf("manifest must declare at least one widget")
	}
	return m, sum, info.Size(), nil
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "indexbuilder: "+format+"\n", args...)
	os.Exit(1)
}

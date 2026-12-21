// Command validator verifies market/index.json integrity, runtime enums,
// SHA-256 digests, HTTPS download URLs, and widget declarations.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	idRe     = regexp.MustCompile(`^[a-z0-9._-]{1,64}$`)
	sha256Re = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

type indexDoc struct {
	SchemaVersion string `json:"schemaVersion"`
	SourceID      string `json:"sourceId"`
	SourceName    string `json:"sourceName"`
	GeneratedAt   string `json:"generatedAt"`
	Plugins       []struct {
		ID              string `json:"id"`
		Name            string `json:"name"`
		Version         string `json:"version"`
		ManifestVersion int    `json:"manifestVersion"`
		Runtime         string `json:"runtime"`
		Entry           string `json:"entry"`
		DownloadURL     string `json:"downloadUrl"`
		SHA256          string `json:"sha256"`
		SizeBytes       int64  `json:"sizeBytes"`
		Widgets         []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"widgets"`
	} `json:"plugins"`
}

func main() {
	path := "market/index.json"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		fatalf("read %s: %v", path, err)
	}
	var doc indexDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		fatalf("parse %s: %v", path, err)
	}
	if doc.SchemaVersion != "1.0.0" {
		fatalf("unexpected schemaVersion %q (expected 1.0.0)", doc.SchemaVersion)
	}
	if doc.SourceID == "" || doc.SourceName == "" || doc.GeneratedAt == "" {
		fatalf("missing sourceId/sourceName/generatedAt")
	}
	seen := map[string]bool{}
	for i, p := range doc.Plugins {
		if !idRe.MatchString(p.ID) {
			fatalf("plugin #%d invalid id %q", i, p.ID)
		}
		if seen[p.ID] {
			fatalf("duplicate plugin id %q", p.ID)
		}
		seen[p.ID] = true
		if strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Version) == "" {
			fatalf("plugin %q missing name or version", p.ID)
		}
		if p.ManifestVersion < 1 {
			fatalf("plugin %q invalid manifestVersion %d", p.ID, p.ManifestVersion)
		}
		if p.Runtime != "js" && p.Runtime != "wasm" {
			fatalf("plugin %q unsupported runtime %q", p.ID, p.Runtime)
		}
		if strings.TrimSpace(p.Entry) == "" {
			fatalf("plugin %q missing entry", p.ID)
		}
		if !strings.HasPrefix(p.DownloadURL, "https://") {
			fatalf("plugin %q downloadUrl must use https://", p.ID)
		}
		if !sha256Re.MatchString(p.SHA256) {
			fatalf("plugin %q invalid sha256 %q", p.ID, p.SHA256)
		}
		if p.SizeBytes <= 0 {
			fatalf("plugin %q sizeBytes must be > 0", p.ID)
		}
		if len(p.Widgets) == 0 {
			fatalf("plugin %q must declare at least one widget", p.ID)
		}
		for j, w := range p.Widgets {
			if strings.TrimSpace(w.ID) == "" || strings.TrimSpace(w.Name) == "" {
				fatalf("plugin %q widget #%d missing id or name", p.ID, j)
			}
		}
	}
	fmt.Printf("Validated %s (%d plugin(s) OK)\n", path, len(doc.Plugins))
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "validator: "+format+"\n", args...)
	os.Exit(1)
}

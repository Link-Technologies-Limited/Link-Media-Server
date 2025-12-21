package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const extensionsDir = "extensions"

type ExtensionManifest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Author      string `json:"author"`
	Website     string `json:"website"`
	Entry       string `json:"entry"`
	PublicDir   string `json:"public_dir"`
	Enabled     bool   `json:"enabled"`
}

type Extension struct {
	Manifest   ExtensionManifest `json:"manifest"`
	BasePath   string            `json:"base_path"`
	PublicPath string            `json:"public_path,omitempty"`
}

var (
	extensionsMu   sync.RWMutex
	extensionsList []Extension
)

func loadExtensions() {
	extensionsMu.Lock()
	defer extensionsMu.Unlock()

	extensionsList = nil

	entries, err := os.ReadDir(extensionsDir)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("[EXTENSIONS] Failed to read %s: %v", extensionsDir, err)
		}
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		basePath := filepath.Join(extensionsDir, entry.Name())
		manifestPath := filepath.Join(basePath, "extension.json")
		data, err := os.ReadFile(manifestPath)
		if err != nil {
			log.Printf("[EXTENSIONS] Skipping %s: %v", manifestPath, err)
			continue
		}

		manifest := ExtensionManifest{Enabled: true}
		if err := json.Unmarshal(data, &manifest); err != nil {
			log.Printf("[EXTENSIONS] Invalid manifest %s: %v", manifestPath, err)
			continue
		}

		if manifest.ID == "" {
			manifest.ID = entry.Name()
		}
		if manifest.Name == "" {
			manifest.Name = manifest.ID
		}
		if manifest.PublicDir == "" {
			manifest.PublicDir = "public"
		}

		publicPath := filepath.Join(basePath, manifest.PublicDir)
		if info, err := os.Stat(publicPath); err != nil || !info.IsDir() {
			publicPath = ""
		}

		extensionsList = append(extensionsList, Extension{
			Manifest:   manifest,
			BasePath:   basePath,
			PublicPath: publicPath,
		})
	}
}

func listExtensions() []Extension {
	extensionsMu.RLock()
	defer extensionsMu.RUnlock()
	result := make([]Extension, len(extensionsList))
	copy(result, extensionsList)
	return result
}

func extensionsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	respondJSON(w, listExtensions())
}

func extensionAssetsHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/extensions/")
	parts := strings.SplitN(path, "/", 2)
	if len(parts) == 0 || parts[0] == "" {
		http.NotFound(w, r)
		return
	}
	extID := parts[0]
	relPath := ""
	if len(parts) == 2 {
		relPath = parts[1]
	}
	relPath = filepath.Clean(relPath)
	if strings.Contains(relPath, "..") {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	var target *Extension
	for _, ext := range listExtensions() {
		if ext.Manifest.ID == extID || ext.Manifest.Name == extID {
			target = &ext
			break
		}
	}
	if target == nil || target.PublicPath == "" {
		http.NotFound(w, r)
		return
	}

	fullPath := filepath.Join(target.PublicPath, relPath)
	if info, err := os.Stat(fullPath); err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}

	http.ServeFile(w, r, fullPath)
}

func extensionSummaryLines() []string {
	extensions := listExtensions()
	if len(extensions) == 0 {
		return []string{colorWarn + "No extensions installed." + colorReset}
	}
	lines := []string{colorInfo + "Extensions:" + colorReset}
	for _, ext := range extensions {
		state := "enabled"
		if !ext.Manifest.Enabled {
			state = "disabled"
		}
		lines = append(lines, fmt.Sprintf("  %s (%s) - %s", ext.Manifest.Name, state, ext.Manifest.Version))
	}
	return lines
}

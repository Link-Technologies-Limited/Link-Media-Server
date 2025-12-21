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
	"time"
)

// ServerIndex stores server initialization and statistics
type ServerIndex struct {
	ServerID         string            `json:"server_id"`
	InitializedAt    time.Time         `json:"initialized_at"`
	LastIndexedAt    time.Time         `json:"last_indexed_at"`
	MusicStats       DirectoryStats    `json:"music_stats"`
	PicturesStats    DirectoryStats    `json:"pictures_stats"`
	VideosStats      DirectoryStats    `json:"videos_stats"`
	TotalFiles       int               `json:"total_files"`
	TotalSize        int64             `json:"total_size"`
	FileTypeCounts   map[string]int    `json:"file_type_counts"`
	IndexVersion     int               `json:"index_version"`
}

type DirectoryStats struct {
	Path         string `json:"path"`
	TotalFiles   int    `json:"total_files"`
	TotalDirs    int    `json:"total_dirs"`
	TotalSize    int64  `json:"total_size"`
	AudioFiles   int    `json:"audio_files"`
	ImageFiles   int    `json:"image_files"`
	VideoFiles   int    `json:"video_files"`
	LastModified time.Time `json:"last_modified"`
}

const indexFilePath = "index.init"
const currentIndexVersion = 1

var (
	serverIndex     *ServerIndex
	serverIndexMu   sync.RWMutex
	indexInitialized bool
)

// InitializeServerIndex creates or loads the server index
func InitializeServerIndex() error {
	serverIndexMu.Lock()
	defer serverIndexMu.Unlock()

	// Try to load existing index
	if data, err := os.ReadFile(indexFilePath); err == nil {
		if err := json.Unmarshal(data, &serverIndex); err == nil {
			// Check if we need to reindex
			if time.Since(serverIndex.LastIndexedAt) > 24*time.Hour || serverIndex.IndexVersion < currentIndexVersion {
				log.Println("Index outdated, reindexing...")
				return reindexDirectories()
			}
			indexInitialized = true
			log.Printf("Loaded existing index: %d files, %s total\n",
				serverIndex.TotalFiles, formatBytes(serverIndex.TotalSize))
			return nil
		}
	}

	// Create new index
	log.Println("Creating new server index...")
	return reindexDirectories()
}

// reindexDirectories scans all media directories and updates the index
func reindexDirectories() error {
	log.Println("Scanning directories...")

	serverIndex = &ServerIndex{
		ServerID:       generateServerID(),
		InitializedAt:  time.Now(),
		LastIndexedAt:  time.Now(),
		FileTypeCounts: make(map[string]int),
		IndexVersion:   currentIndexVersion,
	}

	// Scan each directory
	var wg sync.WaitGroup
	errors := make(chan error, 3)

	wg.Add(1)
	go func() {
		defer wg.Done()
		stats, err := scanDirectory(MUSIC_PATH)
		if err != nil {
			errors <- err
			return
		}
		serverIndexMu.Lock()
		serverIndex.MusicStats = stats
		serverIndexMu.Unlock()
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		stats, err := scanDirectory(PICTURES_PATH)
		if err != nil {
			errors <- err
			return
		}
		serverIndexMu.Lock()
		serverIndex.PicturesStats = stats
		serverIndexMu.Unlock()
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		stats, err := scanDirectory(VIDEOS_PATH)
		if err != nil {
			errors <- err
			return
		}
		serverIndexMu.Lock()
		serverIndex.VideosStats = stats
		serverIndexMu.Unlock()
	}()

	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		if err != nil {
			return err
		}
	}

	// Calculate totals
	serverIndex.TotalFiles = serverIndex.MusicStats.TotalFiles +
		serverIndex.PicturesStats.TotalFiles +
		serverIndex.VideosStats.TotalFiles

	serverIndex.TotalSize = serverIndex.MusicStats.TotalSize +
		serverIndex.PicturesStats.TotalSize +
		serverIndex.VideosStats.TotalSize

	// Save index
	if err := saveServerIndex(); err != nil {
		return err
	}

	indexInitialized = true

	log.Printf("Index created: %d files, %s total storage\n",
		serverIndex.TotalFiles, formatBytes(serverIndex.TotalSize))

	return nil
}

// scanDirectory recursively scans a directory and returns statistics
func scanDirectory(rootPath string) (DirectoryStats, error) {
	stats := DirectoryStats{
		Path: rootPath,
	}

	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			// Skip permission errors
			return nil
		}

		if info.IsDir() {
			stats.TotalDirs++
			return nil
		}

		stats.TotalFiles++
		stats.TotalSize += info.Size()

		// Update last modified
		if info.ModTime().After(stats.LastModified) {
			stats.LastModified = info.ModTime()
		}

		// Count by file type
		ext := filepath.Ext(path)
		fileType := getFileTypeFromExt(ext)

		switch fileType {
		case "audio":
			stats.AudioFiles++
		case "image":
			stats.ImageFiles++
		case "video":
			stats.VideoFiles++
		}

		return nil
	})

	return stats, err
}

// saveServerIndex saves the index to disk
func saveServerIndex() error {
	data, err := json.MarshalIndent(serverIndex, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(indexFilePath, data, 0644)
}

// GetServerIndex returns the current server index
func GetServerIndex() *ServerIndex {
	serverIndexMu.RLock()
	defer serverIndexMu.RUnlock()
	return serverIndex
}

// RefreshServerIndex manually triggers a reindex
func RefreshServerIndex() error {
	serverIndexMu.Lock()
	defer serverIndexMu.Unlock()
	return reindexDirectories()
}

// generateServerID creates a unique server identifier
func generateServerID() string {
	hostname, _ := os.Hostname()
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("%s-%d", hostname, timestamp)
}

// getFileTypeFromExt determines file type from extension
func getFileTypeFromExt(ext string) string {
	ext = strings.ToLower(ext)

	audioExts := map[string]bool{
		".mp3": true, ".wav": true, ".flac": true, ".m4a": true,
		".ogg": true, ".aac": true, ".wma": true, ".opus": true,
	}

	imageExts := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
		".webp": true, ".bmp": true, ".svg": true, ".heic": true,
	}

	videoExts := map[string]bool{
		".mp4": true, ".mkv": true, ".avi": true, ".mov": true,
		".wmv": true, ".flv": true, ".webm": true,
	}

	if audioExts[ext] {
		return "audio"
	}
	if imageExts[ext] {
		return "image"
	}
	if videoExts[ext] {
		return "video"
	}

	return "other"
}

// formatBytes formats bytes into human-readable string
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// serverIndexHandler returns the server index as JSON
func serverIndexHandler(w http.ResponseWriter, r *http.Request) {
	if !indexInitialized {
		http.Error(w, "Server index not initialized", http.StatusServiceUnavailable)
		return
	}

	serverIndexMu.RLock()
	data := serverIndex
	serverIndexMu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// refreshIndexHandler triggers a manual reindex
func refreshIndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Run reindex in background
	go func() {
		if err := RefreshServerIndex(); err != nil {
			log.Printf("Error reindexing: %v\n", err)
		}
	}()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "reindexing",
		"message": "Server index refresh started in background",
	})
}

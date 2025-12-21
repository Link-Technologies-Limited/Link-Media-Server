package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/dhowden/tag"
	"github.com/nfnt/resize"
	"github.com/rwcarlsen/goexif/exif"
)

const maxTreeDepth = 4

var (
	MUSIC_PATH    = "/home/aidanw/Music/"
	PICTURES_PATH = "/home/aidanw/Pictures/"
	VIDEOS_PATH   = "/home/aidanw/Videos/"
)

// Global media directory paths for FTP/WebDAV access
var (
	musicDir  = MUSIC_PATH
	photosDir = PICTURES_PATH
	videosDir = VIDEOS_PATH
)

type Metadata struct {
	Artist      string  `json:"artist,omitempty"`
	Album       string  `json:"album,omitempty"`
	Title       string  `json:"title,omitempty"`
	Year        int     `json:"year,omitempty"`
	Genre       string  `json:"genre,omitempty"`
	Duration    int     `json:"duration,omitempty"`
	Width       int     `json:"width,omitempty"`
	Height      int     `json:"height,omitempty"`
	Camera      string  `json:"camera,omitempty"`
	DateTaken   string  `json:"dateTaken,omitempty"`
	Exposure    string  `json:"exposure,omitempty"`
	FocalLength string  `json:"focalLength,omitempty"`
	ISO         int     `json:"iso,omitempty"`
	VideoCodec  string  `json:"videoCodec,omitempty"`
	AudioCodec  string  `json:"audioCodec,omitempty"`
	Bitrate     int     `json:"bitrate,omitempty"`
	FrameRate   float64 `json:"frameRate,omitempty"`
}

type FileInfo struct {
	Name         string    `json:"name"`
	Path         string    `json:"path"`
	RelativePath string    `json:"relativePath"`
	Location     string    `json:"location"`
	IsDir        bool      `json:"isDir"`
	Size         int64     `json:"size"`
	FileType     string    `json:"fileType"`
	Metadata     *Metadata `json:"metadata,omitempty"`
	Thumbnail    string    `json:"thumbnail,omitempty"`
}

type DirectoryNode struct {
	Name     string           `json:"name"`
	Path     string           `json:"path"`
	Children []*DirectoryNode `json:"children,omitempty"`
}

type renameRequest struct {
	Path    string `json:"path"`
	NewName string `json:"newName"`
}

type mkdirRequest struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

type transferRequest struct {
	Sources     []string `json:"sources"`
	Destination string   `json:"destination"`
}

type metadataUpdateRequest struct {
	Location string   `json:"location"`
	Path     string   `json:"path"`
	Metadata Metadata `json:"metadata"`
	Fields   []string `json:"fields"`
}

var serverInstance *http.Server
var configFilePath string

func main() {
	mode := flag.String("mode", "cli", "Run mode: server or cli")
	configFile := flag.String("config", "data/config.conf", "Path to configuration file")
	split := flag.Bool("split", false, "Use split-screen CLI dashboard")
	flag.Parse()

	// Load configuration
	configFilePath = *configFile
	ensureSetup(configFilePath)
	if *mode == "cli" {
		log.SetOutput(logBuffer)
	} else {
		log.SetOutput(os.Stderr)
	}
	config, err := LoadConfig(configFilePath)
	if err != nil {
		log.Printf("Warning: Failed to load config: %v. Using defaults.", err)
		config = getDefaultConfig()
	}
	SetConfig(config)

	MUSIC_PATH = config.MusicPath
	PICTURES_PATH = config.PicturesPath
	VIDEOS_PATH = config.VideoPath
	musicDir = MUSIC_PATH
	photosDir = PICTURES_PATH
	videosDir = VIDEOS_PATH

	initCachesFromConfig(config)

	if err := LoadMasterConfig(config.MasterConfigPath); err != nil {
		log.Printf("Warning: Failed to load master config: %v", err)
	}
	SetConfig(config)

	if *mode == "cli" {
		scriptPath := filepath.Join("scripts", "media-cli.sh")
		if _, err := os.Stat(scriptPath); err == nil {
			cmd := exec.Command(scriptPath, flag.Args()...)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Stdin = os.Stdin
			if err := cmd.Run(); err != nil {
				log.Printf("CLI script failed: %v", err)
			}
			return
		}

		args := flag.Args()
		if *split {
			args = append([]string{"--split"}, args...)
		}
		runCLI(args)
		return
	}

	if err := startServer(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func startServer() error {
	config := GetConfig()
	log.Printf("Starting Link Media Software File Explorer on :%d", config.ServerPort)

	loadExtensions()

	if err := initAccessLogger(); err != nil {
		log.Printf("Warning: failed to initialize access logger: %v", err)
	}
	defer accessLogger.Close()

	if err := initTagsStore(); err != nil {
		log.Printf("Warning: failed to initialize tags store: %v", err)
	}

	// Initialize server index in background
	log.Printf("Initializing server index in background...")
	go func() {
		if err := InitializeServerIndex(); err != nil {
			log.Printf("Warning: failed to initialize server index: %v", err)
		}
	}()

	// Start FTP server (port 2121)
	if config.EnableFTP {
		if err := StartFTPServer(config.FTPPort); err != nil {
			log.Printf("Warning: Failed to start FTP server: %v", err)
		} else {
			log.Printf("FTP server started on port %d", config.FTPPort)
		}
	}

	// Start SFTP server (port 2222)
	if config.EnableSFTP {
		if err := StartSFTPServer(config.SFTPPort); err != nil {
			log.Printf("Warning: Failed to start SFTP server: %v", err)
			log.Printf("You may need to generate SSH host key: ssh-keygen -t rsa -f ssh_host_key -N ''")
		} else {
			log.Printf("SFTP server started on port %d", config.SFTPPort)
		}
	}

	localIP := getLocalIP()
	mux := buildMux()
	serverInstance = &http.Server{
		Addr:    fmt.Sprintf("0.0.0.0:%d", config.ServerPort),
		Handler: apiErrorMiddleware(mux),
	}

	log.Printf("Media locations: Music=%s Pictures=%s Videos=%s", MUSIC_PATH, PICTURES_PATH, VIDEOS_PATH)

	log.Printf("Access the server at: http://localhost:%d", config.ServerPort)
	if localIP != "" {
		log.Printf("Network access: http://%s:%d", localIP, config.ServerPort)
	}

	if err := serverInstance.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func buildMux() *http.ServeMux {
	mux := http.NewServeMux()
	config := GetConfig()
	requireAuth := config != nil && config.AuthRequired

	mux.HandleFunc("/api/extensions", maybeAuthHandler(requireAuth, extensionsHandler))

	mux.HandleFunc("/api/auth/register", registerHandler)
	mux.HandleFunc("/api/auth/login", loginHandler)
	mux.HandleFunc("/api/auth/logout", logoutHandler)
	mux.HandleFunc("/api/auth/me", meHandler)
	mux.HandleFunc("/api/auth/current", meHandler) // Alias for new frontend

	mux.HandleFunc("/api/user/preferences", userPreferencesHandler)
	mux.HandleFunc("/api/user/libraries", userLibrariesHandler)
	mux.HandleFunc("/api/user/playlists", userPlaylistsHandler)
	mux.HandleFunc("/api/user/playlist/create", createPlaylistHandler)
	mux.HandleFunc("/api/user/playlist/update", updatePlaylistHandler)
	mux.HandleFunc("/api/user/playlist/delete", deletePlaylistHandler)

	mux.HandleFunc("/api/music/list", maybeAuthHandler(requireAuth, listMusicHandler))
	mux.HandleFunc("/api/pictures/list", maybeAuthHandler(requireAuth, listPicturesHandler))
	mux.HandleFunc("/api/videos/list", maybeAuthHandler(requireAuth, listVideosHandler))
	mux.HandleFunc("/api/music/upload", maybeAuthHandler(requireAuth, uploadMusicHandler))
	mux.HandleFunc("/api/pictures/upload", maybeAuthHandler(requireAuth, uploadPicturesHandler))
	mux.HandleFunc("/api/videos/upload", maybeAuthHandler(requireAuth, uploadVideosHandler))
	mux.HandleFunc("/api/music/mkdir", maybeAuthHandler(requireAuth, mkdirMusicHandler))
	mux.HandleFunc("/api/pictures/mkdir", maybeAuthHandler(requireAuth, mkdirPicturesHandler))
	mux.HandleFunc("/api/videos/mkdir", maybeAuthHandler(requireAuth, mkdirVideosHandler))
	mux.HandleFunc("/api/music/delete", maybeAuthHandler(requireAuth, deleteMusicHandler))
	mux.HandleFunc("/api/pictures/delete", maybeAuthHandler(requireAuth, deletePicturesHandler))
	mux.HandleFunc("/api/videos/delete", maybeAuthHandler(requireAuth, deleteVideosHandler))
	mux.HandleFunc("/api/music/rename", maybeAuthHandler(requireAuth, renameMusicHandler))
	mux.HandleFunc("/api/pictures/rename", maybeAuthHandler(requireAuth, renamePicturesHandler))
	mux.HandleFunc("/api/videos/rename", maybeAuthHandler(requireAuth, renameVideosHandler))
	mux.HandleFunc("/api/music/move", maybeAuthHandler(requireAuth, moveMusicHandler))
	mux.HandleFunc("/api/music/copy", maybeAuthHandler(requireAuth, copyMusicHandler))
	mux.HandleFunc("/api/pictures/move", maybeAuthHandler(requireAuth, movePicturesHandler))
	mux.HandleFunc("/api/pictures/copy", maybeAuthHandler(requireAuth, copyPicturesHandler))
	mux.HandleFunc("/api/videos/move", maybeAuthHandler(requireAuth, moveVideosHandler))
	mux.HandleFunc("/api/videos/copy", maybeAuthHandler(requireAuth, copyVideosHandler))
	mux.HandleFunc("/api/metadata/update", maybeAuthHandler(requireAuth, updateMetadataHandler))
	mux.HandleFunc("/api/directory/tree", directoryTreeHandler)
	mux.HandleFunc("/api/thumbnail", thumbnailHandler)
	mux.HandleFunc("/api/albumart", albumArtHandler)
	mux.HandleFunc("/api/docs", apiDocsHandler)

	// New API endpoints for enhanced features
	mux.HandleFunc("/api/file/read", readFileHandler)
	mux.HandleFunc("/api/file/write", writeFileHandler)
	mux.HandleFunc("/api/config/get", getConfigHandler)
	mux.HandleFunc("/api/config/update", updateConfigHandler)
	mux.HandleFunc("/api/search", searchHandler)
	mux.HandleFunc("/api/tags/add", addTagsHandler)
	mux.HandleFunc("/api/tags/get", getTagsHandler)
	mux.HandleFunc("/api/activity/logs", activityLogsHandler)

	// Server index endpoints
	mux.HandleFunc("/api/server/index", serverIndexHandler)
	mux.HandleFunc("/api/server/refresh", refreshIndexHandler)

	// WebDAV endpoint (requires authentication)
	webdavHandler := NewWebDAVHandler()
	mux.Handle("/webdav/", authMiddleware(http.StripPrefix("/webdav", webdavHandler)))

	if requireAuth {
		mux.Handle("/files/music/", authMiddleware(loggingFileHandler("/files/music/", MUSIC_PATH, "music")))
		mux.Handle("/files/pictures/", authMiddleware(loggingFileHandler("/files/pictures/", PICTURES_PATH, "pictures")))
		mux.Handle("/files/videos/", authMiddleware(loggingFileHandler("/files/videos/", VIDEOS_PATH, "videos")))
	} else {
		mux.Handle("/files/music/", loggingFileHandler("/files/music/", MUSIC_PATH, "music"))
		mux.Handle("/files/pictures/", loggingFileHandler("/files/pictures/", PICTURES_PATH, "pictures"))
		mux.Handle("/files/videos/", loggingFileHandler("/files/videos/", VIDEOS_PATH, "videos"))
	}

	webRoot := "web"
	if distAvailable() {
		webRoot = "web/dist"
	}
	webFS, err := fs.Sub(getWebFS(), webRoot)
	if err != nil {
		panic(err)
	}

	// Custom handler for JS modules with correct MIME types
	mux.Handle("/extensions/", http.HandlerFunc(extensionAssetsHandler))

	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}

		// Set correct MIME type for JavaScript modules
		if strings.HasSuffix(path, ".js") {
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		} else if strings.HasSuffix(path, ".css") {
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		} else if strings.HasSuffix(path, ".html") {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		}

		http.FileServer(http.FS(webFS)).ServeHTTP(w, r)
	}))

	return mux
}

func shutdownServer() {
	if serverInstance == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := serverInstance.Shutdown(ctx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}
	serverInstance = nil
}

func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}

	return ""
}

func ensureSetup(configPath string) {
	if _, err := os.Stat(configPath); err == nil {
		return
	} else if !os.IsNotExist(err) {
		log.Printf("Warning: unable to stat config file: %v", err)
		return
	}

	scriptPath := filepath.Join("scripts", "setup.sh")
	if _, err := os.Stat(scriptPath); err != nil {
		log.Printf("Warning: setup script not found at %s", scriptPath)
		return
	}

	fmt.Println("No config found. Launching setup...")
	cmd := exec.Command(scriptPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		log.Printf("Warning: setup script failed: %v", err)
	}
}

func distAvailable() bool {
	webFS := getWebFS()
	if _, err := fs.Stat(webFS, "web/dist/index.html"); err != nil {
		return false
	}
	return true
}

// loggingFileHandler creates a file server handler that logs file accesses
func loggingFileHandler(prefix, basePath, location string) http.Handler {
	fileServer := http.StripPrefix(prefix, http.FileServer(http.Dir(basePath)))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract the relative path from the URL
		relativePath := strings.TrimPrefix(r.URL.Path, prefix)
		relativePath = normalizeRelativePath(relativePath)

		if _, err := authorizeRequest(r, "read", location, relativePath); err != nil {
			writeAuthError(w, err)
			return
		}

		// Check if it's a file (not a directory listing)
		fullPath := filepath.Join(basePath, relativePath)
		info, err := os.Stat(fullPath)

		if err == nil && !info.IsDir() {
			// Log file download/view
			fileType := "unknown"
			ext := strings.ToLower(filepath.Ext(relativePath))
			fileType = getFileType(ext)

			log.Printf("[DOWNLOAD] File accessed: %s/%s (type: %s, size: %d bytes) (from %s)",
				location, relativePath, fileType, info.Size(), r.RemoteAddr)

			// Handle video streaming with range requests
			if fileType == "video" {
				serveVideoWithRanges(w, r, fullPath)
				return
			}
		}

		// Serve the file (for non-video files)
		fileServer.ServeHTTP(w, r)
	})
}

func serveVideoWithRanges(w http.ResponseWriter, r *http.Request, filePath string) {
	file, err := os.Open(filePath)
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		http.Error(w, "Error reading file info", http.StatusInternalServerError)
		return
	}

	fileSize := fileInfo.Size()

	// Set content type based on file extension
	ext := strings.ToLower(filepath.Ext(filePath))
	contentType := "video/mp4"
	switch ext {
	case ".webm":
		contentType = "video/webm"
	case ".mkv":
		contentType = "video/x-matroska"
	case ".avi":
		contentType = "video/x-msvideo"
	case ".mov":
		contentType = "video/quicktime"
	case ".flv":
		contentType = "video/x-flv"
	case ".m4v":
		contentType = "video/x-m4v"
	case ".mpg", ".mpeg":
		contentType = "video/mpeg"
	case ".ogv":
		contentType = "video/ogg"
	}

	// Handle range requests for video seeking
	rangeHeader := r.Header.Get("Range")

	if rangeHeader == "" {
		// No range requested, serve entire file
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Length", fmt.Sprintf("%d", fileSize))
		w.Header().Set("Accept-Ranges", "bytes")
		io.Copy(w, file)
		return
	}

	// Parse range header
	rangeRegex := regexp.MustCompile(`bytes=(\d*)-(\d*)`)
	matches := rangeRegex.FindStringSubmatch(rangeHeader)

	if matches == nil || len(matches) < 3 {
		http.Error(w, "Invalid range", http.StatusRequestedRangeNotSatisfiable)
		return
	}

	var start, end int64

	// Parse start position
	if matches[1] != "" {
		start, _ = strconv.ParseInt(matches[1], 10, 64)
	}

	// Parse end position
	if matches[2] != "" {
		end, _ = strconv.ParseInt(matches[2], 10, 64)
	} else {
		end = fileSize - 1
	}

	// Validate range
	if start > end || start < 0 || end >= fileSize {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", fileSize))
		http.Error(w, "Invalid range", http.StatusRequestedRangeNotSatisfiable)
		return
	}

	// Seek to start position
	file.Seek(start, 0)

	// Calculate content length
	contentLength := end - start + 1

	// Set headers for partial content
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, fileSize))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", contentLength))
	w.Header().Set("Accept-Ranges", "bytes")
	w.WriteHeader(http.StatusPartialContent)

	// Stream the requested range
	io.CopyN(w, file, contentLength)
}

func listMusicHandler(w http.ResponseWriter, r *http.Request) {
	relative := normalizeRelativePath(r.URL.Query().Get("path"))
	log.Printf("[LIST] Music directory accessed: %s (from %s)", relative, r.RemoteAddr)

	if _, err := authorizeRequest(r, "read", "music", relative); err != nil {
		writeAuthError(w, err)
		return
	}

	full, err := resolvePath(MUSIC_PATH, relative)
	if err != nil {
		log.Printf("[ERROR] Failed to resolve music path '%s': %v", relative, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	files, err := listDirectory(full, "/files/music", relative, "music")
	if err != nil {
		log.Printf("[ERROR] Failed to list music directory '%s': %v", relative, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("[LIST] Returned %d items from music/%s", len(files), relative)
	respondJSON(w, files)
}

func listPicturesHandler(w http.ResponseWriter, r *http.Request) {
	relative := normalizeRelativePath(r.URL.Query().Get("path"))
	log.Printf("[LIST] Pictures directory accessed: %s (from %s)", relative, r.RemoteAddr)

	if _, err := authorizeRequest(r, "read", "pictures", relative); err != nil {
		writeAuthError(w, err)
		return
	}

	full, err := resolvePath(PICTURES_PATH, relative)
	if err != nil {
		log.Printf("[ERROR] Failed to resolve pictures path '%s': %v", relative, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	files, err := listDirectory(full, "/files/pictures", relative, "pictures")
	if err != nil {
		log.Printf("[ERROR] Failed to list pictures directory '%s': %v", relative, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("[LIST] Returned %d items from pictures/%s", len(files), relative)
	respondJSON(w, files)
}

func uploadMusicHandler(w http.ResponseWriter, r *http.Request) {
	handleUploadRequest(w, r, MUSIC_PATH, "music")
}

func uploadPicturesHandler(w http.ResponseWriter, r *http.Request) {
	handleUploadRequest(w, r, PICTURES_PATH, "pictures")
}

func listVideosHandler(w http.ResponseWriter, r *http.Request) {
	relative := normalizeRelativePath(r.URL.Query().Get("path"))
	log.Printf("[LIST] Videos directory accessed: %s (from %s)", relative, r.RemoteAddr)

	if _, err := authorizeRequest(r, "read", "videos", relative); err != nil {
		writeAuthError(w, err)
		return
	}

	full, err := resolvePath(VIDEOS_PATH, relative)
	if err != nil {
		log.Printf("[ERROR] Failed to resolve videos path '%s': %v", relative, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	files, err := listDirectory(full, "/files/videos", relative, "videos")
	if err != nil {
		log.Printf("[ERROR] Failed to list videos directory '%s': %v", relative, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("[LIST] Returned %d items from videos/%s", len(files), relative)
	respondJSON(w, files)
}

func uploadVideosHandler(w http.ResponseWriter, r *http.Request) {
	handleUploadRequest(w, r, VIDEOS_PATH, "videos")
}

func handleUploadRequest(w http.ResponseWriter, r *http.Request, basePath, location string) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	relative := normalizeRelativePath(r.URL.Query().Get("path"))
	log.Printf("[UPLOAD] Upload request to %s/%s (from %s)", location, relative, r.RemoteAddr)

	if _, err := authorizeRequest(r, "write", location, relative); err != nil {
		writeAuthError(w, err)
		return
	}

	full, err := resolvePath(basePath, relative)
	if err != nil {
		log.Printf("[ERROR] Failed to resolve upload path '%s' in %s: %v", relative, location, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	handleUpload(w, r, full, location, relative)
}

func mkdirMusicHandler(w http.ResponseWriter, r *http.Request) {
	handleMkdir(w, r, MUSIC_PATH, "music")
}

func mkdirPicturesHandler(w http.ResponseWriter, r *http.Request) {
	handleMkdir(w, r, PICTURES_PATH, "pictures")
}

func handleMkdir(w http.ResponseWriter, r *http.Request, basePath, location string) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req mkdirRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[ERROR] Failed to parse mkdir request: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	rel := normalizeRelativePath(req.Path)
	target := normalizeRelativePath(path.Join(rel, req.Name))
	log.Printf("[MKDIR] Creating directory '%s' in %s/%s (from %s)", req.Name, location, rel, r.RemoteAddr)

	if _, err := authorizeRequest(r, "write", location, target); err != nil {
		writeAuthError(w, err)
		return
	}

	dir, err := resolvePath(basePath, target)
	if err != nil {
		log.Printf("[ERROR] Failed to resolve mkdir path '%s' in %s: %v", target, location, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Printf("[ERROR] Failed to create directory '%s': %v", dir, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("[MKDIR] Successfully created directory %s/%s", location, target)
	invalidateCaches()
	respondJSON(w, map[string]string{"status": "ok"})
}

func deleteMusicHandler(w http.ResponseWriter, r *http.Request) {
	handleDelete(w, r, MUSIC_PATH, "music")
}

func deletePicturesHandler(w http.ResponseWriter, r *http.Request) {
	handleDelete(w, r, PICTURES_PATH, "pictures")
}

func handleDelete(w http.ResponseWriter, r *http.Request, basePath, location string) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rel := normalizeRelativePath(r.URL.Query().Get("path"))
	if rel == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}

	if _, err := authorizeRequest(r, "delete", location, rel); err != nil {
		writeAuthError(w, err)
		return
	}

	log.Printf("[DELETE] Deleting %s/%s (from %s)", location, rel, r.RemoteAddr)

	full, err := resolvePath(basePath, rel)
	if err != nil {
		log.Printf("[ERROR] Failed to resolve delete path '%s' in %s: %v", rel, location, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Check if it's a file or directory for logging
	info, statErr := os.Stat(full)
	itemType := "file"
	if statErr == nil && info.IsDir() {
		itemType = "directory"
	}

	if err := os.RemoveAll(full); err != nil {
		log.Printf("[ERROR] Failed to delete %s '%s': %v", itemType, full, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("[DELETE] Successfully deleted %s %s/%s", itemType, location, rel)

	if err := metadataStore.Delete(location, []string{rel}); err != nil {
		log.Printf("[WARN] Metadata cleanup failed for %s/%s: %v", location, rel, err)
	}
	respondJSON(w, map[string]string{"status": "ok"})
}

func renameMusicHandler(w http.ResponseWriter, r *http.Request) {
	handleRename(w, r, MUSIC_PATH, "music")
}

func renamePicturesHandler(w http.ResponseWriter, r *http.Request) {
	handleRename(w, r, PICTURES_PATH, "pictures")
}

func moveMusicHandler(w http.ResponseWriter, r *http.Request) {
	handleTransfer(w, r, MUSIC_PATH, "music", false)
}

func copyMusicHandler(w http.ResponseWriter, r *http.Request) {
	handleTransfer(w, r, MUSIC_PATH, "music", true)
}

func movePicturesHandler(w http.ResponseWriter, r *http.Request) {
	handleTransfer(w, r, PICTURES_PATH, "pictures", false)
}

func copyPicturesHandler(w http.ResponseWriter, r *http.Request) {
	handleTransfer(w, r, PICTURES_PATH, "pictures", true)
}

func mkdirVideosHandler(w http.ResponseWriter, r *http.Request) {
	handleMkdir(w, r, VIDEOS_PATH, "videos")
}

func deleteVideosHandler(w http.ResponseWriter, r *http.Request) {
	handleDelete(w, r, VIDEOS_PATH, "videos")
}

func renameVideosHandler(w http.ResponseWriter, r *http.Request) {
	handleRename(w, r, VIDEOS_PATH, "videos")
}

func moveVideosHandler(w http.ResponseWriter, r *http.Request) {
	handleTransfer(w, r, VIDEOS_PATH, "videos", false)
}

func copyVideosHandler(w http.ResponseWriter, r *http.Request) {
	handleTransfer(w, r, VIDEOS_PATH, "videos", true)
}

func handleRename(w http.ResponseWriter, r *http.Request, basePath, location string) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req renameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[ERROR] Failed to parse rename request: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Path == "" || req.NewName == "" {
		http.Error(w, "path and newName required", http.StatusBadRequest)
		return
	}

	if req.NewName != filepath.Base(req.NewName) {
		http.Error(w, "invalid new name", http.StatusBadRequest)
		return
	}

	rel := normalizeRelativePath(req.Path)
	log.Printf("[RENAME] Renaming %s/%s to '%s' (from %s)", location, rel, req.NewName, r.RemoteAddr)

	if _, err := authorizeRequest(r, "write", location, rel); err != nil {
		writeAuthError(w, err)
		return
	}

	full, err := resolvePath(basePath, rel)
	if err != nil {
		log.Printf("[ERROR] Failed to resolve rename path '%s' in %s: %v", rel, location, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	dest := filepath.Join(filepath.Dir(full), req.NewName)
	if err := os.Rename(full, dest); err != nil {
		log.Printf("[ERROR] Failed to rename '%s' to '%s': %v", full, dest, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	newRel := normalizeRelativePath(path.Join(path.Dir(rel), req.NewName))
	log.Printf("[RENAME] Successfully renamed %s/%s to %s/%s", location, rel, location, newRel)

	if err := metadataStore.Move(location, rel, newRel); err != nil {
		log.Printf("[WARN] Metadata rename sync failed for %s/%s: %v", location, rel, err)
	}

	invalidateCaches()
	respondJSON(w, map[string]string{"status": "ok"})
}

func handleTransfer(w http.ResponseWriter, r *http.Request, basePath, location string, copyOnly bool) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	operation := "MOVE"
	if copyOnly {
		operation = "COPY"
	}

	var req transferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[ERROR] Failed to parse %s request: %v", operation, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if len(req.Sources) == 0 {
		http.Error(w, "sources required", http.StatusBadRequest)
		return
	}

	destRel := normalizeRelativePath(req.Destination)
	log.Printf("[%s] %sing %d item(s) to %s/%s (from %s)", operation, operation, len(req.Sources), location, destRel, r.RemoteAddr)

	if _, err := authorizeRequest(r, "write", location, destRel); err != nil {
		writeAuthError(w, err)
		return
	}

	destFull, err := resolvePath(basePath, destRel)
	if err != nil {
		log.Printf("[ERROR] Failed to resolve %s destination path '%s' in %s: %v", operation, destRel, location, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if info, err := os.Stat(destFull); err != nil || !info.IsDir() {
		log.Printf("[ERROR] Destination path '%s' is not a directory", destFull)
		http.Error(w, "destination must be a folder", http.StatusBadRequest)
		return
	}

	for _, source := range req.Sources {
		srcRel := normalizeRelativePath(source)
		if _, err := authorizeRequest(r, "write", location, srcRel); err != nil {
			writeAuthError(w, err)
			return
		}

		srcFull, err := resolvePath(basePath, srcRel)
		if err != nil {
			log.Printf("[ERROR] Failed to resolve %s source path '%s' in %s: %v", operation, srcRel, location, err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		baseName := filepath.Base(srcFull)
		targetFull := filepath.Join(destFull, baseName)

		newRel := normalizeRelativePath(path.Join(destRel, baseName))

		if !copyOnly {
			if strings.HasPrefix(targetFull, srcFull+string(os.PathSeparator)) {
				log.Printf("[ERROR] Cannot move folder into itself: %s -> %s", srcFull, targetFull)
				http.Error(w, "cannot move folder into itself", http.StatusBadRequest)
				return
			}
			if err := os.Rename(srcFull, targetFull); err != nil {
				log.Printf("[ERROR] Failed to move '%s' to '%s': %v", srcFull, targetFull, err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			log.Printf("[MOVE] Moved %s/%s to %s/%s", location, srcRel, location, newRel)
			if err := metadataStore.Move(location, srcRel, newRel); err != nil {
				log.Printf("[WARN] Metadata move sync failed for %s/%s: %v", location, srcRel, err)
			}
		} else {
			if err := copyItem(srcFull, targetFull); err != nil {
				log.Printf("[ERROR] Failed to copy '%s' to '%s': %v", srcFull, targetFull, err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			log.Printf("[COPY] Copied %s/%s to %s/%s", location, srcRel, location, newRel)
			if err := metadataStore.Copy(location, srcRel, newRel); err != nil {
				log.Printf("[WARN] Metadata copy sync failed for %s/%s: %v", location, srcRel, err)
			}
		}
	}

	log.Printf("[%s] Successfully %sed %d item(s) to %s/%s", operation, operation, len(req.Sources), location, destRel)
	invalidateCaches()
	respondJSON(w, map[string]string{"status": "ok"})
}

func updateMetadataHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req metadataUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[ERROR] Failed to parse metadata update request: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Location == "" || req.Path == "" {
		http.Error(w, "location and path required", http.StatusBadRequest)
		return
	}

	rel := normalizeRelativePath(req.Path)
	log.Printf("[METADATA] Updating metadata for %s/%s (fields: %v) (from %s)", req.Location, rel, req.Fields, r.RemoteAddr)

	if _, err := authorizeRequest(r, "write", req.Location, rel); err != nil {
		writeAuthError(w, err)
		return
	}

	override := &MetadataOverride{Metadata: req.Metadata, Fields: req.Fields}
	if err := metadataStore.Set(req.Location, rel, override); err != nil {
		log.Printf("[ERROR] Failed to update metadata for %s/%s: %v", req.Location, rel, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("[METADATA] Successfully updated metadata for %s/%s", req.Location, rel)
	invalidateCaches()
	respondJSON(w, map[string]string{"status": "ok"})
}

func directoryTreeHandler(w http.ResponseWriter, r *http.Request) {
	location := r.URL.Query().Get("location")
	basePath, err := determineBasePath(location)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rel := normalizeRelativePath(r.URL.Query().Get("path"))
	if _, err := authorizeRequest(r, "read", location, rel); err != nil {
		writeAuthError(w, err)
		return
	}
	full, err := resolvePath(basePath, rel)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	node, err := buildDirectoryTree(full, rel, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	respondJSON(w, node)
}

func determineBasePath(location string) (string, error) {
	switch location {
	case "music":
		return MUSIC_PATH, nil
	case "pictures":
		return PICTURES_PATH, nil
	case "videos":
		return VIDEOS_PATH, nil
	case "documents":
		return GetConfig().DocumentsPath, nil
	default:
		return "", fmt.Errorf("unknown location")
	}
}

func handleUpload(w http.ResponseWriter, r *http.Request, uploadPath, location, relativePath string) {
	r.ParseMultipartForm(32 << 20)

	file, handler, err := r.FormFile("file")
	if err != nil {
		log.Printf("[ERROR] Failed to parse upload file: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	if err := os.MkdirAll(uploadPath, 0755); err != nil {
		log.Printf("[ERROR] Failed to create upload directory '%s': %v", uploadPath, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	destPath := filepath.Join(uploadPath, handler.Filename)
	dst, err := os.Create(destPath)
	if err != nil {
		log.Printf("[ERROR] Failed to create destination file '%s': %v", destPath, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	bytesWritten, err := io.Copy(dst, file)
	if err != nil {
		log.Printf("[ERROR] Failed to write uploaded file '%s': %v", handler.Filename, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	finalPath := normalizeRelativePath(path.Join(relativePath, handler.Filename))
	log.Printf("[UPLOAD] Successfully uploaded file '%s' to %s/%s (%d bytes)", handler.Filename, location, finalPath, bytesWritten)

	invalidateCaches()
	respondJSON(w, map[string]string{"status": "ok", "filename": handler.Filename})
}

func listDirectory(dirPath, urlPrefix, relativePath, location string) ([]FileInfo, error) {
	config := GetConfig()
	useListCache := config != nil && config.ListCacheEnabled
	useMetadataCache := config != nil && config.MetadataCacheEnabled
	metadataLazy := config != nil && config.MetadataLazy

	var dirMod time.Time
	if useListCache {
		if info, err := os.Stat(dirPath); err == nil {
			dirMod = info.ModTime()
			if cached, ok := directoryCache.Get(cacheKey(location, relativePath), dirMod); ok {
				return cached, nil
			}
		}
	}

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []FileInfo{}, nil
		}
		return nil, err
	}

	if config != nil && config.FastListThreshold > 0 && len(entries) >= config.FastListThreshold {
		metadataLazy = true
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() == entries[j].IsDir() {
			return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name())
		}
		return entries[i].IsDir()
	})

	var files []FileInfo

	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		rel := normalizeRelativePath(path.Join(relativePath, entry.Name()))

		fileType := "folder"
		if !info.IsDir() {
			ext := strings.ToLower(filepath.Ext(entry.Name()))
			fileType = getFileType(ext)
		}

		fileURL := buildFileURL(urlPrefix, rel)
		var metadata *Metadata
		var thumbnail string

		if !info.IsDir() {
			fullPath := filepath.Join(dirPath, entry.Name())
			if useMetadataCache {
				if cached, ok := metadataCache.Get(fullPath, info.Size(), info.ModTime()); ok {
					metadata = cached
				} else if !metadataLazy {
					metadata = extractMetadataForType(fileType, fullPath)
					metadataCache.Set(fullPath, info.Size(), info.ModTime(), metadata)
				}
			} else if !metadataLazy {
				metadata = extractMetadataForType(fileType, fullPath)
			}

			override := metadataStore.Get(location, rel)
			metadata = mergeMetadata(metadata, override)

			switch fileType {
			case "audio":
				thumbnail = fmt.Sprintf("/api/albumart?location=%s&path=%s", location, url.QueryEscape(rel))
			case "image":
				thumbnail = fmt.Sprintf("/api/thumbnail?location=%s&path=%s", location, url.QueryEscape(rel))
			}
		} else {
			override := metadataStore.Get(location, rel)
			if override != nil {
				metadata = mergeMetadata(nil, override)
			}
		}

		files = append(files, FileInfo{
			Name:         entry.Name(),
			Path:         fileURL,
			RelativePath: rel,
			Location:     location,
			IsDir:        info.IsDir(),
			Size:         info.Size(),
			FileType:     fileType,
			Metadata:     metadata,
			Thumbnail:    thumbnail,
		})
	}

	if useListCache {
		directoryCache.Set(cacheKey(location, relativePath), dirMod, files)
	}

	return files, nil
}

func extractMetadataForType(fileType, fullPath string) *Metadata {
	switch fileType {
	case "audio":
		return extractAudioMetadata(fullPath)
	case "image":
		return extractImageMetadata(fullPath)
	case "video":
		return extractVideoMetadata(fullPath)
	default:
		return nil
	}
}

func extractAudioMetadata(filePath string) *Metadata {
	f, err := os.Open(filePath)
	if err != nil {
		return nil
	}
	defer f.Close()

	m, err := tag.ReadFrom(f)
	if err != nil {
		return nil
	}

	data := &Metadata{
		Artist: m.Artist(),
		Album:  m.Album(),
		Title:  m.Title(),
		Genre:  m.Genre(),
	}

	if m.Year() > 0 {
		data.Year = m.Year()
	}

	return data
}

func extractImageMetadata(filePath string) *Metadata {
	f, err := os.Open(filePath)
	if err != nil {
		return nil
	}
	defer f.Close()

	config, _, err := image.DecodeConfig(f)
	data := &Metadata{}

	if err == nil {
		data.Width = config.Width
		data.Height = config.Height
	}

	f.Seek(0, 0)

	x, err := exif.Decode(f)
	if err == nil {
		if camModel, err := x.Get(exif.Model); err == nil {
			if val, err := camModel.StringVal(); err == nil {
				data.Camera = val
			}
		}

		if dt, err := x.DateTime(); err == nil {
			data.DateTaken = dt.Format("2006-01-02 15:04:05")
		}

		if expTime, err := x.Get(exif.ExposureTime); err == nil {
			if val, err := expTime.StringVal(); err == nil {
				data.Exposure = val
			}
		}

		if focal, err := x.Get(exif.FocalLength); err == nil {
			if val, err := focal.StringVal(); err == nil {
				data.FocalLength = val
			}
		}

		if isoSpeed, err := x.Get(exif.ISOSpeedRatings); err == nil {
			if val, err := isoSpeed.Int(0); err == nil {
				data.ISO = val
			}
		}
	}

	return data
}

func extractVideoMetadata(filePath string) *Metadata {
	// Use ffprobe to extract video metadata
	cmd := exec.Command("ffprobe",
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		filePath)

	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	var probeData struct {
		Format struct {
			Duration string            `json:"duration"`
			BitRate  string            `json:"bit_rate"`
			Tags     map[string]string `json:"tags"`
		} `json:"format"`
		Streams []struct {
			CodecType    string `json:"codec_type"`
			CodecName    string `json:"codec_name"`
			Width        int    `json:"width"`
			Height       int    `json:"height"`
			RFrameRate   string `json:"r_frame_rate"`
			AvgFrameRate string `json:"avg_frame_rate"`
		} `json:"streams"`
	}

	if err := json.Unmarshal(output, &probeData); err != nil {
		return nil
	}

	data := &Metadata{}

	// Parse duration
	if duration, err := strconv.ParseFloat(probeData.Format.Duration, 64); err == nil {
		data.Duration = int(duration)
	}

	// Parse bitrate
	if bitrate, err := strconv.Atoi(probeData.Format.BitRate); err == nil {
		data.Bitrate = bitrate / 1000 // Convert to kbps
	}

	// Extract stream information
	for _, stream := range probeData.Streams {
		if stream.CodecType == "video" {
			data.VideoCodec = stream.CodecName
			data.Width = stream.Width
			data.Height = stream.Height

			// Parse frame rate
			if stream.AvgFrameRate != "" {
				parts := strings.Split(stream.AvgFrameRate, "/")
				if len(parts) == 2 {
					num, _ := strconv.ParseFloat(parts[0], 64)
					den, _ := strconv.ParseFloat(parts[1], 64)
					if den > 0 {
						data.FrameRate = num / den
					}
				}
			}
		} else if stream.CodecType == "audio" {
			data.AudioCodec = stream.CodecName
		}
	}

	// Extract tags if available
	if title, ok := probeData.Format.Tags["title"]; ok {
		data.Title = title
	}
	if artist, ok := probeData.Format.Tags["artist"]; ok {
		data.Artist = artist
	}
	if album, ok := probeData.Format.Tags["album"]; ok {
		data.Album = album
	}
	if yearStr, ok := probeData.Format.Tags["date"]; ok {
		if year, err := strconv.Atoi(yearStr); err == nil {
			data.Year = year
		}
	}

	return data
}

func generateVideoThumbnail(videoPath, outputPath string) error {
	// Create thumbnails directory if it doesn't exist
	thumbDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(thumbDir, 0755); err != nil {
		return err
	}

	// Use ffmpeg to extract thumbnail at 10% of video duration
	cmd := exec.Command("ffmpeg",
		"-i", videoPath,
		"-ss", "00:00:03", // 3 seconds in
		"-vframes", "1",
		"-vf", "scale=320:-1", // Width 320, maintain aspect ratio
		"-y", // Overwrite output file
		outputPath)

	return cmd.Run()
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func getFileType(ext string) string {
	if contains([]string{".mp3", ".wav", ".flac", ".m4a", ".ogg", ".aac", ".wma", ".opus", ".ape", ".alac"}, ext) {
		return "audio"
	}

	if contains([]string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".svg", ".ico", ".tiff", ".tif", ".heic", ".heif", ".avif"}, ext) {
		return "image"
	}

	if contains([]string{".mp4", ".mkv", ".avi", ".mov", ".wmv", ".flv", ".webm", ".m4v", ".mpg", ".mpeg", ".3gp", ".ogv"}, ext) {
		return "video"
	}

	if ext == ".pdf" {
		return "pdf"
	}

	if contains([]string{".doc", ".docx", ".odt", ".rtf", ".tex", ".wpd", ".pages"}, ext) {
		return "document"
	}

	if contains([]string{".xls", ".xlsx", ".ods", ".csv"}, ext) {
		return "spreadsheet"
	}

	if contains([]string{".ppt", ".pptx", ".odp", ".key"}, ext) {
		return "presentation"
	}

	if contains([]string{".go", ".js", ".ts", ".py", ".java", ".rb", ".php", ".c", ".cpp", ".cs", ".rs", ".html"}, ext) {
		return "code"
	}

	if contains([]string{".zip", ".rar", ".7z", ".tar", ".gz", ".bz2"}, ext) {
		return "archive"
	}

	if contains([]string{".exe", ".app", ".sh", ".bat", ".msi"}, ext) {
		return "executable"
	}

	if contains([]string{".ttf", ".otf", ".woff", ".woff2"}, ext) {
		return "font"
	}

	if contains([]string{".txt", ".md", ".markdown", ".rst", ".log", ".cfg", ".conf", ".ini", ".yaml", ".yml", ".toml"}, ext) {
		return "text"
	}

	if ext == ".json" {
		return "json"
	}

	if contains([]string{".xml", ".html", ".htm", ".xhtml", ".svg"}, ext) {
		return "xml"
	}

	if contains([]string{".db", ".sqlite", ".sqlite3", ".mdb", ".accdb", ".dbf"}, ext) {
		return "database"
	}

	if contains([]string{".epub", ".mobi", ".azw", ".azw3", ".fb2", ".djvu"}, ext) {
		return "ebook"
	}

	if contains([]string{".obj", ".fbx", ".stl", ".3ds", ".blend", ".dae", ".gltf", ".glb", ".ply"}, ext) {
		return "3d"
	}

	if contains([]string{".ai", ".eps", ".cdr", ".sketch"}, ext) {
		return "vector"
	}

	return "file"
}

func thumbnailHandler(w http.ResponseWriter, r *http.Request) {
	location := r.URL.Query().Get("location")
	pathParam := normalizeRelativePath(r.URL.Query().Get("path"))

	if _, err := authorizeRequest(r, "read", location, pathParam); err != nil {
		writeAuthError(w, err)
		return
	}

	base, err := determineBasePath(location)
	if err != nil {
		log.Printf("[ERROR] Invalid location for thumbnail: %s", location)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	full, err := resolvePath(base, pathParam)
	if err != nil {
		log.Printf("[ERROR] Failed to resolve thumbnail path '%s' in %s: %v", pathParam, location, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Check file type
	ext := strings.ToLower(filepath.Ext(full))
	fileType := getFileType(ext)

	if fileType == "video" {
		// Generate video thumbnail
		handleVideoThumbnail(w, r, full, location, pathParam)
		return
	}

	// Handle image thumbnails (existing code)
	file, err := os.Open(full)
	if err != nil {
		log.Printf("[ERROR] Thumbnail image not found: %s/%s", location, pathParam)
		http.Error(w, "Image not found", http.StatusNotFound)
		return
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		log.Printf("[ERROR] Failed to decode thumbnail image %s/%s: %v", location, pathParam, err)
		http.Error(w, "Failed to decode image", http.StatusInternalServerError)
		return
	}

	thumbnail := resize.Thumbnail(200, 200, img, resize.Lanczos3)

	log.Printf("[THUMBNAIL] Generated thumbnail for %s/%s (from %s)", location, pathParam, r.RemoteAddr)

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	jpeg.Encode(w, thumbnail, &jpeg.Options{Quality: 85})
}

func handleVideoThumbnail(w http.ResponseWriter, r *http.Request, fullPath, location, pathParam string) {
	// Create thumbnails cache directory
	cacheDir := filepath.Join(os.TempDir(), "mediaserver-thumbnails")
	os.MkdirAll(cacheDir, 0755)

	// Generate cache filename based on file path hash
	cacheFile := filepath.Join(cacheDir, fmt.Sprintf("%x.jpg", []byte(fullPath)))

	// Check if thumbnail already exists in cache
	if _, err := os.Stat(cacheFile); os.IsNotExist(err) {
		// Generate new thumbnail
		if err := generateVideoThumbnail(fullPath, cacheFile); err != nil {
			log.Printf("[ERROR] Failed to generate video thumbnail for %s/%s: %v", location, pathParam, err)
			http.Error(w, "Failed to generate video thumbnail", http.StatusInternalServerError)
			return
		}
	}

	// Serve the cached thumbnail
	file, err := os.Open(cacheFile)
	if err != nil {
		log.Printf("[ERROR] Failed to open cached thumbnail: %v", err)
		http.Error(w, "Thumbnail not found", http.StatusNotFound)
		return
	}
	defer file.Close()

	log.Printf("[THUMBNAIL] Generated video thumbnail for %s/%s (from %s)", location, pathParam, r.RemoteAddr)

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	io.Copy(w, file)
}

func albumArtHandler(w http.ResponseWriter, r *http.Request) {
	location := r.URL.Query().Get("location")
	pathParam := normalizeRelativePath(r.URL.Query().Get("path"))

	if _, err := authorizeRequest(r, "read", location, pathParam); err != nil {
		writeAuthError(w, err)
		return
	}

	base, err := determineBasePath(location)
	if err != nil {
		log.Printf("[ERROR] Invalid location for album art: %s", location)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	full, err := resolvePath(base, pathParam)
	if err != nil {
		log.Printf("[ERROR] Failed to resolve album art path '%s' in %s: %v", pathParam, location, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	file, err := os.Open(full)
	if err != nil {
		log.Printf("[ERROR] Album art file not found: %s/%s", location, pathParam)
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}
	defer file.Close()

	m, err := tag.ReadFrom(file)
	if err != nil {
		log.Printf("[ERROR] Failed to read metadata from %s/%s: %v", location, pathParam, err)
		http.Error(w, "Failed to read metadata", http.StatusInternalServerError)
		return
	}

	picture := m.Picture()
	if picture == nil {
		log.Printf("[ALBUMART] No album art found in %s/%s", location, pathParam)
		http.Error(w, "No album art", http.StatusNotFound)
		return
	}

	log.Printf("[ALBUMART] Retrieved album art for %s/%s (%d bytes, %s) (from %s)", location, pathParam, len(picture.Data), picture.MIMEType, r.RemoteAddr)

	w.Header().Set("Content-Type", picture.MIMEType)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Write(picture.Data)
}

func buildDirectoryTree(fullPath, relPath string, depth int) (*DirectoryNode, error) {
	info, err := os.Stat(fullPath)
	if err != nil {
		return nil, err
	}

	name := info.Name()
	if relPath == "" {
		name = "Root"
	}

	node := &DirectoryNode{Name: name, Path: relPath}
	if !info.IsDir() || depth >= maxTreeDepth {
		return node, nil
	}

	entries, err := os.ReadDir(fullPath)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		childRel := normalizeRelativePath(path.Join(relPath, entry.Name()))

		childFull := filepath.Join(fullPath, entry.Name())
		childNode, err := buildDirectoryTree(childFull, childRel, depth+1)
		if err != nil {
			continue
		}

		node.Children = append(node.Children, childNode)
	}

	sort.Slice(node.Children, func(i, j int) bool {
		return strings.ToLower(node.Children[i].Name) < strings.ToLower(node.Children[j].Name)
	})

	return node, nil
}

func normalizeRelativePath(p string) string {
	if p == "" {
		return ""
	}
	clean := filepath.Clean(p)
	clean = strings.TrimPrefix(clean, "./")
	clean = strings.TrimPrefix(clean, "/")
	if clean == "." {
		return ""
	}
	return filepath.ToSlash(clean)
}

func resolvePath(basePath, rel string) (string, error) {
	cleaned := normalizeRelativePath(rel)
	full := filepath.Join(basePath, cleaned)

	baseAbs, err := filepath.Abs(basePath)
	if err != nil {
		return "", err
	}

	fullAbs, err := filepath.Abs(full)
	if err != nil {
		return "", err
	}

	if !strings.HasPrefix(fullAbs, baseAbs) {
		return "", fmt.Errorf("invalid path")
	}

	return fullAbs, nil
}

func buildFileURL(prefix, rel string) string {
	rel = strings.TrimPrefix(rel, "/")
	if rel == "" {
		return prefix
	}

	segments := strings.Split(rel, "/")
	for i, seg := range segments {
		segments[i] = url.PathEscape(seg)
	}

	return prefix + "/" + strings.Join(segments, "/")
}

func copyItem(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return copyDir(src, dst)
	}

	return copyFile(src, dst)
}

func copyDir(src, dst string) error {
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}

	info, err := os.Stat(src)
	if err == nil {
		os.Chmod(dst, info.Mode())
	}

	return nil
}

func respondJSON(w http.ResponseWriter, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payload)
}

type apiErrorPayload struct {
	Error     string `json:"error"`
	Status    int    `json:"status"`
	Path      string `json:"path"`
	RequestID string `json:"request_id,omitempty"`
}

type apiErrorWriter struct {
	w          http.ResponseWriter
	status     int
	wroteHead  bool
	buffer     bytes.Buffer
	requestID  string
	wasErrored bool
}

func (aw *apiErrorWriter) Header() http.Header {
	return aw.w.Header()
}

func (aw *apiErrorWriter) WriteHeader(status int) {
	aw.status = status
	aw.wroteHead = true
	if status >= http.StatusBadRequest {
		aw.wasErrored = true
		return
	}
	aw.w.WriteHeader(status)
}

func (aw *apiErrorWriter) Write(p []byte) (int, error) {
	if aw.wasErrored {
		return aw.buffer.Write(p)
	}
	if !aw.wroteHead {
		aw.WriteHeader(http.StatusOK)
	}
	return aw.w.Write(p)
}

func (aw *apiErrorWriter) finalize(r *http.Request) {
	if !aw.wasErrored {
		return
	}
	contentType := aw.w.Header().Get("Content-Type")
	aw.w.Header().Set("X-Request-Id", aw.requestID)
	if strings.Contains(contentType, "application/json") && aw.buffer.Len() > 0 {
		aw.w.WriteHeader(aw.status)
		_, _ = aw.w.Write(aw.buffer.Bytes())
		return
	}

	message := strings.TrimSpace(aw.buffer.String())
	if message == "" {
		message = http.StatusText(aw.status)
	}
	payload := apiErrorPayload{
		Error:     message,
		Status:    aw.status,
		Path:      r.URL.Path,
		RequestID: aw.requestID,
	}
	aw.w.Header().Set("Content-Type", "application/json")
	aw.w.WriteHeader(aw.status)
	_ = json.NewEncoder(aw.w).Encode(payload)
}

var requestIDSeq uint64

func nextRequestID() string {
	seq := atomic.AddUint64(&requestIDSeq, 1)
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), seq)
}

func apiErrorMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}

		requestID := r.Header.Get("X-Request-Id")
		if requestID == "" {
			requestID = nextRequestID()
		}
		w.Header().Set("X-Request-Id", requestID)

		aw := &apiErrorWriter{w: w, requestID: requestID}
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("[PANIC] %s %s: %v", r.Method, r.URL.Path, rec)
				aw.wasErrored = true
				aw.status = http.StatusInternalServerError
				aw.buffer.Reset()
				aw.buffer.WriteString("internal server error")
			}
			aw.finalize(r)
		}()

		next.ServeHTTP(aw, r)
	})
}

func maybeAuthHandler(require bool, handler http.HandlerFunc) http.HandlerFunc {
	if !require {
		return handler
	}

	return func(w http.ResponseWriter, r *http.Request) {
		authMiddleware(http.HandlerFunc(handler)).ServeHTTP(w, r)
	}
}

func writeAuthError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}
	if err.Error() == "forbidden" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
}

// authMiddleware wraps an http.Handler to require authentication
func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token == "" {
			// Try to get from basic auth for WebDAV clients
			username, password, ok := r.BasicAuth()
			if ok {
				session, err := userStore.Login(username, password, r.RemoteAddr)
				if err != nil {
					w.Header().Set("WWW-Authenticate", `Basic realm="MediaServer"`)
					http.Error(w, "Unauthorized", http.StatusUnauthorized)
					return
				}
				token = session.Token
			} else {
				w.Header().Set("WWW-Authenticate", `Basic realm="MediaServer"`)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
		}

		_, err := userStore.ValidateSession(token)
		if err != nil {
			w.Header().Set("WWW-Authenticate", `Basic realm="MediaServer"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Authentication handlers
type registerRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	user, err := userStore.Register(req.Username, req.Password, req.Email)
	if err != nil {
		log.Printf("[AUTH] Registration failed for username '%s': %v", req.Username, err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("[AUTH] New user registered: %s (ID: %s) (from %s)", user.Username, user.ID, r.RemoteAddr)
	logFileAccess(user.ID, user.Username, r.RemoteAddr, "register", "", true, "")

	respondJSON(w, map[string]interface{}{
		"user": map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
		},
	})
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ip := r.RemoteAddr
	session, err := userStore.Login(req.Username, req.Password, ip)
	if err != nil {
		log.Printf("[AUTH] Login failed for username '%s' (from %s): %v", req.Username, ip, err)
		logUserLogin("", req.Username, ip, false)
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	user, _ := userStore.GetUser(session.UserID)
	log.Printf("[AUTH] User logged in: %s (from %s)", req.Username, ip)
	logUserLogin(user.ID, user.Username, ip, true)

	respondJSON(w, map[string]interface{}{
		"token": session.Token,
		"user": map[string]interface{}{
			"id":          user.ID,
			"username":    user.Username,
			"email":       user.Email,
			"preferences": user.Preferences,
		},
	})
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	token := r.Header.Get("Authorization")
	if token == "" {
		http.Error(w, "No token provided", http.StatusUnauthorized)
		return
	}

	user, err := userStore.ValidateSession(token)
	if err == nil {
		logUserLogout(user.ID, user.Username, r.RemoteAddr)
		log.Printf("[AUTH] User logged out: %s (from %s)", user.Username, r.RemoteAddr)
	}

	userStore.Logout(token)
	respondJSON(w, map[string]string{"status": "ok"})
}

func meHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	if token == "" {
		http.Error(w, "No token provided", http.StatusUnauthorized)
		return
	}

	user, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Invalid session", http.StatusUnauthorized)
		return
	}

	respondJSON(w, map[string]interface{}{
		"id":          user.ID,
		"username":    user.Username,
		"email":       user.Email,
		"preferences": user.Preferences,
		"libraries":   user.Libraries,
		"playlists":   user.Playlists,
	})
}

func userPreferencesHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	if token == "" {
		http.Error(w, "No token provided", http.StatusUnauthorized)
		return
	}

	user, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Invalid session", http.StatusUnauthorized)
		return
	}

	if r.Method == http.MethodGet {
		respondJSON(w, user.Preferences)
		return
	}

	if r.Method == http.MethodPost {
		var prefs UserPrefs
		if err := json.NewDecoder(r.Body).Decode(&prefs); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := userStore.UpdatePreferences(user.ID, prefs); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		log.Printf("[USER] Preferences updated for %s", user.Username)
		respondJSON(w, map[string]string{"status": "ok"})
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func userLibrariesHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	if token == "" {
		http.Error(w, "No token provided", http.StatusUnauthorized)
		return
	}

	user, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Invalid session", http.StatusUnauthorized)
		return
	}

	if r.Method == http.MethodGet {
		respondJSON(w, user.Libraries)
		return
	}

	if r.Method == http.MethodPost {
		var lib Library
		if err := json.NewDecoder(r.Body).Decode(&lib); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := userStore.AddLibrary(user.ID, lib); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		log.Printf("[USER] Library added for %s: %s", user.Username, lib.Name)
		respondJSON(w, map[string]string{"status": "ok"})
		return
	}

	if r.Method == http.MethodDelete {
		libraryID := r.URL.Query().Get("id")
		if err := userStore.RemoveLibrary(user.ID, libraryID); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		log.Printf("[USER] Library removed for %s: %s", user.Username, libraryID)
		respondJSON(w, map[string]string{"status": "ok"})
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func userPlaylistsHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	if token == "" {
		http.Error(w, "No token provided", http.StatusUnauthorized)
		return
	}

	user, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Invalid session", http.StatusUnauthorized)
		return
	}

	respondJSON(w, user.Playlists)
}

type playlistRequest struct {
	Name string `json:"name"`
}

func createPlaylistHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	token := r.Header.Get("Authorization")
	if token == "" {
		http.Error(w, "No token provided", http.StatusUnauthorized)
		return
	}

	user, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Invalid session", http.StatusUnauthorized)
		return
	}

	var req playlistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	playlist, err := userStore.CreatePlaylist(user.ID, req.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("[PLAYLIST] Created playlist '%s' for %s", req.Name, user.Username)
	respondJSON(w, playlist)
}

type playlistUpdateRequest struct {
	ID    string   `json:"id"`
	Items []string `json:"items"`
}

func updatePlaylistHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	token := r.Header.Get("Authorization")
	if token == "" {
		http.Error(w, "No token provided", http.StatusUnauthorized)
		return
	}

	user, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Invalid session", http.StatusUnauthorized)
		return
	}

	var req playlistUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := userStore.UpdatePlaylist(user.ID, req.ID, req.Items); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	log.Printf("[PLAYLIST] Updated playlist %s for %s (%d items)", req.ID, user.Username, len(req.Items))
	respondJSON(w, map[string]string{"status": "ok"})
}

func deletePlaylistHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	token := r.Header.Get("Authorization")
	if token == "" {
		http.Error(w, "No token provided", http.StatusUnauthorized)
		return
	}

	user, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Invalid session", http.StatusUnauthorized)
		return
	}

	playlistID := r.URL.Query().Get("id")
	if err := userStore.DeletePlaylist(user.ID, playlistID); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	log.Printf("[PLAYLIST] Deleted playlist %s for %s", playlistID, user.Username)
	respondJSON(w, map[string]string{"status": "ok"})
}

func apiDocsHandler(w http.ResponseWriter, r *http.Request) {
	docs := map[string]interface{}{
		"version":     "1.0.0",
		"title":       "Link Media Software File Explorer API",
		"description": "RESTful API for managing music and picture files with metadata support",
		"endpoints": map[string]interface{}{
			"GET /api/music/list": map[string]string{
				"description": "List files in music directory",
				"params":      "?path=<relative-path>",
				"example":     "/api/music/list?path=Artists/Beatles",
			},
			"GET /api/pictures/list": map[string]string{
				"description": "List files in pictures directory",
				"params":      "?path=<relative-path>",
				"example":     "/api/pictures/list?path=Vacation",
			},
			"POST /api/music/upload": map[string]string{
				"description": "Upload file to music directory",
				"params":      "?path=<relative-path>",
				"body":        "multipart/form-data with 'file' field",
			},
			"POST /api/pictures/upload": map[string]string{
				"description": "Upload file to pictures directory",
				"params":      "?path=<relative-path>",
				"body":        "multipart/form-data with 'file' field",
			},
			"POST /api/music/mkdir": map[string]string{
				"description": "Create directory in music",
				"body":        `{"path": "<parent-path>", "name": "<folder-name>"}`,
			},
			"POST /api/pictures/mkdir": map[string]string{
				"description": "Create directory in pictures",
				"body":        `{"path": "<parent-path>", "name": "<folder-name>"}`,
			},
			"DELETE /api/music/delete": map[string]string{
				"description": "Delete file or folder from music",
				"params":      "?path=<relative-path>",
			},
			"DELETE /api/pictures/delete": map[string]string{
				"description": "Delete file or folder from pictures",
				"params":      "?path=<relative-path>",
			},
			"POST /api/music/rename": map[string]string{
				"description": "Rename file or folder in music",
				"body":        `{"path": "<current-path>", "newName": "<new-name>"}`,
			},
			"POST /api/pictures/rename": map[string]string{
				"description": "Rename file or folder in pictures",
				"body":        `{"path": "<current-path>", "newName": "<new-name>"}`,
			},
			"POST /api/music/move": map[string]string{
				"description": "Move files/folders in music",
				"body":        `{"sources": ["<path1>", "<path2>"], "destination": "<dest-path>"}`,
			},
			"POST /api/music/copy": map[string]string{
				"description": "Copy files/folders in music",
				"body":        `{"sources": ["<path1>", "<path2>"], "destination": "<dest-path>"}`,
			},
			"POST /api/pictures/move": map[string]string{
				"description": "Move files/folders in pictures",
				"body":        `{"sources": ["<path1>", "<path2>"], "destination": "<dest-path>"}`,
			},
			"POST /api/pictures/copy": map[string]string{
				"description": "Copy files/folders in pictures",
				"body":        `{"sources": ["<path1>", "<path2>"], "destination": "<dest-path>"}`,
			},
			"POST /api/metadata/update": map[string]string{
				"description": "Update custom metadata for a file or folder",
				"body":        `{"location": "music|pictures", "path": "<file-path>", "metadata": {"artist": "...", "album": "..."}, "fields": ["artist", "album"]}`,
			},
			"GET /api/directory/tree": map[string]string{
				"description": "Get directory tree structure",
				"params":      "?location=<music|pictures>&path=<relative-path>",
			},
			"GET /api/thumbnail": map[string]string{
				"description": "Get thumbnail for an image",
				"params":      "?location=<music|pictures>&path=<relative-path>",
			},
			"GET /api/albumart": map[string]string{
				"description": "Get album art from audio file",
				"params":      "?location=<music|pictures>&path=<relative-path>",
			},
			"GET /api/extensions": map[string]string{
				"description": "List installed extensions",
			},
		},
		"fileTypes": map[string]interface{}{
			"audio":        []string{".mp3", ".wav", ".flac", ".m4a", ".ogg", ".aac", ".wma", ".opus", ".ape", ".alac"},
			"image":        []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".svg", ".ico", ".tiff", ".tif", ".heic", ".heif", ".avif"},
			"video":        []string{".mp4", ".mkv", ".avi", ".mov", ".wmv", ".flv", ".webm", ".m4v", ".mpg", ".mpeg", ".3gp", ".ogv"},
			"document":     []string{".doc", ".docx", ".odt", ".rtf", ".tex", ".wpd", ".pages"},
			"spreadsheet":  []string{".xls", ".xlsx", ".ods", ".csv"},
			"presentation": []string{".ppt", ".pptx", ".odp", ".key"},
			"code":         []string{".go", ".js", ".ts", ".py", ".java", ".rb", ".php", ".c", ".cpp", ".cs", ".rs"},
			"archive":      []string{".zip", ".rar", ".7z", ".tar", ".gz", ".bz2"},
			"pdf":          []string{".pdf"},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(docs)
}

// New handlers for enhanced features

func readFileHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	user, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	location := r.URL.Query().Get("location")
	pathParam := normalizeRelativePath(r.URL.Query().Get("path"))

	if _, err := authorizeRequest(r, "read", location, pathParam); err != nil {
		writeAuthError(w, err)
		return
	}

	base, err := determineBasePath(location)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	full, err := resolvePath(base, pathParam)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	content, err := os.ReadFile(full)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	logFileAccess(user.ID, user.Username, r.RemoteAddr, "read", location+"/"+pathParam, true, "")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(content)
}

func writeFileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	token := r.Header.Get("Authorization")
	user, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Location string `json:"location"`
		Path     string `json:"path"`
		Content  string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, err := authorizeRequest(r, "write", req.Location, req.Path); err != nil {
		writeAuthError(w, err)
		return
	}

	base, err := determineBasePath(req.Location)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	full, err := resolvePath(base, normalizeRelativePath(req.Path))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := os.WriteFile(full, []byte(req.Content), 0644); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	logFileAccess(user.ID, user.Username, r.RemoteAddr, "write", req.Location+"/"+req.Path, true, fmt.Sprintf("size: %d bytes", len(req.Content)))
	invalidateCaches()
	respondJSON(w, map[string]string{"status": "ok"})
}

func getConfigHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	_, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	config := GetConfig()
	respondJSON(w, map[string]interface{}{
		"server_port":                config.ServerPort,
		"music_path":                 config.MusicPath,
		"pictures_path":              config.PicturesPath,
		"video_path":                 config.VideoPath,
		"documents_path":             config.DocumentsPath,
		"max_upload_size":            config.MaxUploadSize,
		"thumbnail_size":             config.ThumbnailSize,
		"cache_enabled":              config.CacheEnabled,
		"cache_path":                 config.CachePath,
		"log_level":                  config.LogLevel,
		"allowed_origins":            config.AllowedOrigins,
		"session_timeout":            config.SessionTimeout,
		"max_sessions":               config.MaxSessions,
		"enable_metrics":             config.EnableMetrics,
		"theme_default":              config.ThemeDefault,
		"layout_default":             config.LayoutDefault,
		"enable_ftp":                 config.EnableFTP,
		"ftp_port":                   config.FTPPort,
		"enable_sftp":                config.EnableSFTP,
		"sftp_port":                  config.SFTPPort,
		"enable_smb":                 config.EnableSMB,
		"enable_nfs":                 config.EnableNFS,
		"auth_required":              config.AuthRequired,
		"master_config_path":         config.MasterConfigPath,
		"list_cache_enabled":         config.ListCacheEnabled,
		"list_cache_ttl_seconds":     config.ListCacheTTLSeconds,
		"metadata_cache_enabled":     config.MetadataCacheEnabled,
		"metadata_cache_max_entries": config.MetadataCacheMaxEntries,
		"metadata_lazy":              config.MetadataLazy,
		"fast_list_threshold":        config.FastListThreshold,
		"search_max_results":         config.SearchMaxResults,
	})
}

func updateConfigHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	token := r.Header.Get("Authorization")
	_, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	config := GetConfig()

	getString := func(key string) (string, bool) {
		if val, ok := updates[key]; ok {
			if s, ok := val.(string); ok {
				return s, true
			}
		}
		return "", false
	}
	getBool := func(key string) (bool, bool) {
		if val, ok := updates[key]; ok {
			if b, ok := val.(bool); ok {
				return b, true
			}
			if s, ok := val.(string); ok {
				return s == "true" || s == "1", true
			}
		}
		return false, false
	}
	getInt := func(key string) (int, bool) {
		if val, ok := updates[key]; ok {
			switch v := val.(type) {
			case float64:
				return int(v), true
			case int:
				return v, true
			case string:
				if n, err := strconv.Atoi(v); err == nil {
					return n, true
				}
			}
		}
		return 0, false
	}
	getInt64 := func(key string) (int64, bool) {
		if val, ok := updates[key]; ok {
			switch v := val.(type) {
			case float64:
				return int64(v), true
			case int64:
				return v, true
			case string:
				if n, err := strconv.ParseInt(v, 10, 64); err == nil {
					return n, true
				}
			}
		}
		return 0, false
	}

	if val, ok := getString("music_path"); ok {
		config.MusicPath = val
	}
	if val, ok := getString("pictures_path"); ok {
		config.PicturesPath = val
	}
	if val, ok := getString("video_path"); ok {
		config.VideoPath = val
	}
	if val, ok := getString("documents_path"); ok {
		config.DocumentsPath = val
	}
	if val, ok := getInt("server_port"); ok {
		config.ServerPort = val
	}
	if val, ok := getInt64("max_upload_size"); ok {
		config.MaxUploadSize = val
	}
	if val, ok := getBool("enable_transcode"); ok {
		config.EnableTranscode = val
	}
	if val, ok := getString("transcode_quality"); ok {
		config.TranscodeQuality = val
	}
	if val, ok := getInt("thumbnail_size"); ok {
		config.ThumbnailSize = val
	}
	if val, ok := getBool("cache_enabled"); ok {
		config.CacheEnabled = val
	}
	if val, ok := getString("cache_path"); ok {
		config.CachePath = val
	}
	if val, ok := getString("log_level"); ok {
		config.LogLevel = val
	}
	if val, ok := updates["allowed_origins"]; ok {
		switch v := val.(type) {
		case []interface{}:
			origins := make([]string, 0, len(v))
			for _, item := range v {
				if s, ok := item.(string); ok {
					origins = append(origins, s)
				}
			}
			if len(origins) > 0 {
				config.AllowedOrigins = origins
			}
		case string:
			config.AllowedOrigins = strings.Split(v, ",")
		}
	}
	if val, ok := getInt("session_timeout"); ok {
		config.SessionTimeout = val
	}
	if val, ok := getInt("max_sessions"); ok {
		config.MaxSessions = val
	}
	if val, ok := getBool("enable_metrics"); ok {
		config.EnableMetrics = val
	}
	if val, ok := getString("theme_default"); ok {
		config.ThemeDefault = val
	}
	if val, ok := getString("layout_default"); ok {
		config.LayoutDefault = val
	}
	if val, ok := getBool("enable_ftp"); ok {
		config.EnableFTP = val
	}
	if val, ok := getInt("ftp_port"); ok {
		config.FTPPort = val
	}
	if val, ok := getBool("enable_sftp"); ok {
		config.EnableSFTP = val
	}
	if val, ok := getInt("sftp_port"); ok {
		config.SFTPPort = val
	}
	if val, ok := getBool("enable_smb"); ok {
		config.EnableSMB = val
	}
	if val, ok := getBool("enable_nfs"); ok {
		config.EnableNFS = val
	}
	if val, ok := getBool("auth_required"); ok {
		config.AuthRequired = val
	}
	if val, ok := getString("master_config_path"); ok {
		config.MasterConfigPath = val
	}
	if val, ok := getBool("list_cache_enabled"); ok {
		config.ListCacheEnabled = val
	}
	if val, ok := getInt("list_cache_ttl_seconds"); ok {
		config.ListCacheTTLSeconds = val
	}
	if val, ok := getBool("metadata_cache_enabled"); ok {
		config.MetadataCacheEnabled = val
	}
	if val, ok := getInt("metadata_cache_max_entries"); ok {
		config.MetadataCacheMaxEntries = val
	}
	if val, ok := getBool("metadata_lazy"); ok {
		config.MetadataLazy = val
	}
	if val, ok := getInt("fast_list_threshold"); ok {
		config.FastListThreshold = val
	}
	if val, ok := getInt("search_max_results"); ok {
		config.SearchMaxResults = val
	}

	if err := SaveConfig(configFilePath, config); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	respondJSON(w, map[string]string{"status": "ok"})
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	_, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	query := strings.ToLower(r.URL.Query().Get("q"))
	location := r.URL.Query().Get("location")
	fileType := r.URL.Query().Get("type")
	tag := r.URL.Query().Get("tag")

	if query == "" && tag == "" {
		respondJSON(w, []FileInfo{})
		return
	}

	if location != "" {
		if _, err := authorizeRequest(r, "read", location, ""); err != nil {
			writeAuthError(w, err)
			return
		}
	}

	// Search by tag
	if tag != "" && tagsStore != nil {
		results := tagsStore.SearchByTag(tag)
		respondJSON(w, results)
		return
	}

	// Search files
	base, err := determineBasePath(location)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	results := []FileInfo{}
	config := GetConfig()
	maxResults := 0
	if config != nil {
		maxResults = config.SearchMaxResults
	}
	limitErr := fmt.Errorf("search limit reached")

	_ = filepath.Walk(base, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if maxResults > 0 && len(results) >= maxResults {
			return limitErr
		}

		relPath, _ := filepath.Rel(base, path)
		name := strings.ToLower(info.Name())

		// Match query
		if !strings.Contains(name, query) {
			return nil
		}

		// Match file type
		if fileType != "" && !info.IsDir() {
			ext := strings.ToLower(filepath.Ext(name))
			if getFileType(ext) != fileType {
				return nil
			}
		}

		fileInfo := FileInfo{
			Name:         info.Name(),
			Path:         path,
			RelativePath: normalizeRelativePath(relPath),
			Location:     location,
			IsDir:        info.IsDir(),
			Size:         info.Size(),
			FileType:     getFileType(strings.ToLower(filepath.Ext(name))),
		}

		results = append(results, fileInfo)
		return nil
	})

	if maxResults > 0 && len(results) > maxResults {
		results = results[:maxResults]
	}

	respondJSON(w, results)
}

func addTagsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	token := r.Header.Get("Authorization")
	_, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Location string   `json:"location"`
		Path     string   `json:"path"`
		Tags     []string `json:"tags"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if tagsStore == nil {
		if err := initTagsStore(); err != nil {
			http.Error(w, "Tags system not initialized", http.StatusInternalServerError)
			return
		}
	}

	if err := tagsStore.AddTags(req.Location, req.Path, req.Tags); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	respondJSON(w, map[string]string{"status": "ok"})
}

func getTagsHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	_, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	location := r.URL.Query().Get("location")
	path := r.URL.Query().Get("path")

	if tagsStore == nil {
		respondJSON(w, []string{})
		return
	}

	tags := tagsStore.GetTags(location, path)
	respondJSON(w, tags)
}

func activityLogsHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	_, err := userStore.ValidateSession(token)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	limit := 100
	if limitParam := r.URL.Query().Get("limit"); limitParam != "" {
		fmt.Sscanf(limitParam, "%d", &limit)
	}

	file, err := os.Open(accessLogFile)
	if err != nil {
		respondJSON(w, []AccessLog{})
		return
	}
	defer file.Close()

	var logs []AccessLog
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var log AccessLog
		if err := json.Unmarshal([]byte(scanner.Text()), &log); err == nil {
			logs = append(logs, log)
		}
	}

	// Return last 'limit' entries
	start := len(logs) - limit
	if start < 0 {
		start = 0
	}

	respondJSON(w, logs[start:])
}

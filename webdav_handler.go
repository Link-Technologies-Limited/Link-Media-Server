package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/net/webdav"
)

// WebDAVHandler handles WebDAV requests with authentication
type WebDAVHandler struct {
	handler *webdav.Handler
}

// NewWebDAVHandler creates a new WebDAV handler
func NewWebDAVHandler() *WebDAVHandler {
	// Create a virtual filesystem that maps to our media directories
	fs := &MediaFileSystem{
		musicDir:   musicDir,
		photosDir:  photosDir,
		videosDir:  videosDir,
	}

	handler := &webdav.Handler{
		FileSystem: fs,
		LockSystem: webdav.NewMemLS(),
		Logger: func(r *http.Request, err error) {
			if err != nil {
				log.Printf("[WebDAV] %s %s: %v", r.Method, r.URL.Path, err)
			} else {
				log.Printf("[WebDAV] %s %s", r.Method, r.URL.Path)
			}
		},
	}

	return &WebDAVHandler{handler: handler}
}

// ServeHTTP handles WebDAV requests
func (h *WebDAVHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Authenticate user
	user := r.Context().Value("user").(*User)
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Handle WebDAV request
	h.handler.ServeHTTP(w, r)
}

// MediaFileSystem implements webdav.FileSystem for our media directories
type MediaFileSystem struct {
	musicDir  string
	photosDir string
	videosDir string
}

// Mkdir creates a directory
func (fs *MediaFileSystem) Mkdir(ctx context.Context, name string, perm os.FileMode) error {
	path := fs.resolvePath(name)
	return os.MkdirAll(path, perm)
}

// OpenFile opens a file
func (fs *MediaFileSystem) OpenFile(ctx context.Context, name string, flag int, perm os.FileMode) (webdav.File, error) {
	path := fs.resolvePath(name)

	// Ensure parent directory exists for new files
	if flag&os.O_CREATE != 0 {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, err
		}
	}

	file, err := os.OpenFile(path, flag, perm)
	if err != nil {
		return nil, err
	}

	return file, nil
}

// RemoveAll removes a file or directory
func (fs *MediaFileSystem) RemoveAll(ctx context.Context, name string) error {
	path := fs.resolvePath(name)
	return os.RemoveAll(path)
}

// Rename renames a file or directory
func (fs *MediaFileSystem) Rename(ctx context.Context, oldName, newName string) error {
	oldPath := fs.resolvePath(oldName)
	newPath := fs.resolvePath(newName)
	return os.Rename(oldPath, newPath)
}

// Stat returns file information
func (fs *MediaFileSystem) Stat(ctx context.Context, name string) (os.FileInfo, error) {
	if name == "/" || name == "" {
		// Return virtual root directory
		return &virtualDir{name: "/"}, nil
	}

	path := fs.resolvePath(name)
	return os.Stat(path)
}

// resolvePath converts WebDAV path to actual filesystem path
func (fs *MediaFileSystem) resolvePath(davPath string) string {
	// Clean the path
	davPath = filepath.Clean("/" + davPath)

	// Root directory - return music dir as default
	if davPath == "/" {
		return fs.musicDir
	}

	// Determine which media directory based on path
	parts := strings.Split(davPath, "/")
	if len(parts) < 2 {
		return fs.musicDir
	}

	switch strings.ToLower(parts[1]) {
	case "music":
		return filepath.Join(fs.musicDir, filepath.Join(parts[2:]...))
	case "photos", "pictures":
		return filepath.Join(fs.photosDir, filepath.Join(parts[2:]...))
	case "videos":
		return filepath.Join(fs.videosDir, filepath.Join(parts[2:]...))
	default:
		// Default to music directory
		return filepath.Join(fs.musicDir, strings.TrimPrefix(davPath, "/"))
	}
}

// virtualDir implements os.FileInfo for virtual directories
type virtualDir struct {
	name string
}

func (d *virtualDir) Name() string       { return d.name }
func (d *virtualDir) Size() int64        { return 0 }
func (d *virtualDir) Mode() os.FileMode  { return os.ModeDir | 0755 }
func (d *virtualDir) ModTime() time.Time   { return time.Time{} }
func (d *virtualDir) IsDir() bool        { return true }
func (d *virtualDir) Sys() interface{}   { return nil }

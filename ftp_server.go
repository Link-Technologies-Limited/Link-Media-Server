package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/goftp/server"
)

// FTPDriver implements the FTP server driver interface
type FTPDriver struct {
	rootPath string
}

// FTPDriverFactory creates FTP drivers for authenticated users
type FTPDriverFactory struct{}

// NewDriver creates a new FTP driver
func (factory *FTPDriverFactory) NewDriver() (server.Driver, error) {
	return &FTPDriver{}, nil
}

// Init initializes the driver
func (driver *FTPDriver) Init(*server.Conn) {
	// No initialization needed
}

// Auth authenticates a user for FTP access
func (driver *FTPDriver) Auth(username, password string) error {
	_, err := userStore.Login(username, password, "ftp")
	if err != nil {
		return fmt.Errorf("authentication failed")
	}
	// We don't need to store the user for FTP operations
	driver.rootPath = "/"
	return nil
}

// ChangeDir changes the current directory
func (driver *FTPDriver) ChangeDir(path string) error {
	realPath := driver.getRealPath(path)
	info, err := os.Stat(realPath)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("not a directory")
	}
	driver.rootPath = path
	return nil
}

// Stat returns file/directory information
func (driver *FTPDriver) Stat(path string) (server.FileInfo, error) {
	realPath := driver.getRealPath(path)
	info, err := os.Stat(realPath)
	if err != nil {
		return nil, err
	}
	return &ftpFileInfo{info}, nil
}

// ListDir lists directory contents
func (driver *FTPDriver) ListDir(path string, callback func(server.FileInfo) error) error {
	realPath := driver.getRealPath(path)

	entries, err := os.ReadDir(realPath)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if err := callback(&ftpFileInfo{info}); err != nil {
			return err
		}
	}
	return nil
}

// DeleteDir deletes a directory
func (driver *FTPDriver) DeleteDir(path string) error {
	realPath := driver.getRealPath(path)
	return os.RemoveAll(realPath)
}

// DeleteFile deletes a file
func (driver *FTPDriver) DeleteFile(path string) error {
	realPath := driver.getRealPath(path)
	return os.Remove(realPath)
}

// Rename renames a file or directory
func (driver *FTPDriver) Rename(fromPath, toPath string) error {
	from := driver.getRealPath(fromPath)
	to := driver.getRealPath(toPath)
	return os.Rename(from, to)
}

// MakeDir creates a directory
func (driver *FTPDriver) MakeDir(path string) error {
	realPath := driver.getRealPath(path)
	return os.MkdirAll(realPath, 0755)
}

// GetFile opens a file for reading
func (driver *FTPDriver) GetFile(path string, offset int64) (int64, io.ReadCloser, error) {
	realPath := driver.getRealPath(path)

	file, err := os.Open(realPath)
	if err != nil {
		return 0, nil, err
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return 0, nil, err
	}

	if offset > 0 {
		_, err = file.Seek(offset, io.SeekStart)
		if err != nil {
			file.Close()
			return 0, nil, err
		}
	}

	return info.Size(), file, nil
}

// PutFile opens a file for writing
func (driver *FTPDriver) PutFile(path string, reader io.Reader, appendData bool) (int64, error) {
	realPath := driver.getRealPath(path)

	// Ensure directory exists
	dir := filepath.Dir(realPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return 0, err
	}

	var file *os.File
	var err error

	if appendData {
		file, err = os.OpenFile(realPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	} else {
		file, err = os.Create(realPath)
	}

	if err != nil {
		return 0, err
	}
	defer file.Close()

	bytes, err := io.Copy(file, reader)
	return bytes, err
}

// getRealPath converts FTP path to actual filesystem path
func (driver *FTPDriver) getRealPath(ftpPath string) string {
	// Clean the path
	ftpPath = filepath.Clean("/" + ftpPath)

	// Determine which media directory to use based on path
	parts := strings.Split(ftpPath, "/")
	if len(parts) < 2 {
		return musicDir // Default to music
	}

	switch strings.ToLower(parts[1]) {
	case "music":
		return filepath.Join(musicDir, filepath.Join(parts[2:]...))
	case "photos", "pictures":
		return filepath.Join(photosDir, filepath.Join(parts[2:]...))
	case "videos":
		return filepath.Join(videosDir, filepath.Join(parts[2:]...))
	default:
		// If no specific directory, default to music
		return filepath.Join(musicDir, strings.TrimPrefix(ftpPath, "/"))
	}
}

// ftpFileInfo wraps os.FileInfo for FTP
type ftpFileInfo struct {
	os.FileInfo
}

func (info *ftpFileInfo) Owner() string {
	return "mediaserver"
}

func (info *ftpFileInfo) Group() string {
	return "users"
}

// StartFTPServer starts the FTP server
func StartFTPServer(port int) error {
	factory := &FTPDriverFactory{}

	opts := &server.ServerOpts{
		Factory:  factory,
		Port:     port,
		Hostname: "0.0.0.0",
		Auth:     &FTPAuth{},
		Logger:   &FTPLogger{},
		PassivePorts: "50000-50100",
	}

	ftpServer := server.NewServer(opts)

	log.Printf("FTP server starting on port %d", port)
	log.Printf("FTP passive ports: %s", opts.PassivePorts)

	go func() {
		if err := ftpServer.ListenAndServe(); err != nil {
			log.Printf("FTP server error: %v", err)
		}
	}()

	return nil
}

// FTPAuth implements custom authentication
type FTPAuth struct{}

func (auth *FTPAuth) CheckPasswd(username, password string) (bool, error) {
	_, err := userStore.Login(username, password, "ftp")
	return err == nil, nil
}

// FTPLogger implements FTP logging
type FTPLogger struct{}

func (logger *FTPLogger) Print(sessionID string, message interface{}) {
	log.Printf("[FTP %s] %v", sessionID, message)
}

func (logger *FTPLogger) Printf(sessionID string, format string, v ...interface{}) {
	log.Printf("[FTP %s] "+format, append([]interface{}{sessionID}, v...)...)
}

func (logger *FTPLogger) PrintCommand(sessionID string, command string, params string) {
	log.Printf("[FTP %s] Command: %s %s", sessionID, command, params)
}

func (logger *FTPLogger) PrintResponse(sessionID string, code int, message string) {
	log.Printf("[FTP %s] Response: %d %s", sessionID, code, message)
}

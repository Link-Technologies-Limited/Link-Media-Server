package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// SFTPServer wraps the SFTP server
type SFTPServer struct {
	listener net.Listener
	config   *ssh.ServerConfig
}

// StartSFTPServer starts the SFTP server on the given port
func StartSFTPServer(port int) error {
	// Generate or load SSH host key
	hostKey, err := generateOrLoadHostKey()
	if err != nil {
		return fmt.Errorf("failed to load host key: %v", err)
	}

	config := &ssh.ServerConfig{
		PasswordCallback: func(conn ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			username := conn.User()
			_, err := userStore.Login(username, string(password), conn.RemoteAddr().String())
			if err != nil {
				log.Printf("[SFTP] Login failed for user '%s' from %s", username, conn.RemoteAddr())
				return nil, fmt.Errorf("authentication failed")
			}
			log.Printf("[SFTP] User '%s' authenticated from %s", username, conn.RemoteAddr())
			return nil, nil
		},
	}
	config.AddHostKey(hostKey)

	listener, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", port))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %v", port, err)
	}

	log.Printf("SFTP server starting on port %d", port)
	go acceptSFTPConnections(listener, config)

	return nil
}

func acceptSFTPConnections(listener net.Listener, config *ssh.ServerConfig) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("[SFTP] Failed to accept connection: %v", err)
			continue
		}

		go handleSFTPConnection(conn, config)
	}
}

func handleSFTPConnection(conn net.Conn, config *ssh.ServerConfig) {
	defer conn.Close()

	// Perform SSH handshake
	sshConn, chans, reqs, err := ssh.NewServerConn(conn, config)
	if err != nil {
		log.Printf("[SFTP] SSH handshake failed: %v", err)
		return
	}
	defer sshConn.Close()

	// Discard all global requests
	go ssh.DiscardRequests(reqs)

	// Handle channels
	for newChannel := range chans {
		if newChannel.ChannelType() != "session" {
			newChannel.Reject(ssh.UnknownChannelType, "unknown channel type")
			continue
		}

		channel, requests, err := newChannel.Accept()
		if err != nil {
			log.Printf("[SFTP] Failed to accept channel: %v", err)
			continue
		}

		go func(in <-chan *ssh.Request) {
			for req := range in {
				ok := false
				if req.Type == "subsystem" && string(req.Payload[4:]) == "sftp" {
					ok = true
				}
				req.Reply(ok, nil)
			}
		}(requests)

		// Create SFTP server with handlers
		handlers := sftp.Handlers{
			FileGet:  &SFTPHandler{username: sshConn.User()},
			FilePut:  &SFTPHandler{username: sshConn.User()},
			FileCmd:  &SFTPHandler{username: sshConn.User()},
			FileList: &SFTPHandler{username: sshConn.User()},
		}
		server := sftp.NewRequestServer(channel, handlers)

		if err := server.Serve(); err != nil && err != io.EOF {
			log.Printf("[SFTP] Server error: %v", err)
		}
		server.Close()
	}
}

// SFTPHandler implements the SFTP file system operations
type SFTPHandler struct {
	username string
}

func (h *SFTPHandler) Fileread(r *sftp.Request) (io.ReaderAt, error) {
	realPath := h.getRealPath(r.Filepath)
	log.Printf("[SFTP] %s: Read %s", h.username, r.Filepath)

	file, err := os.Open(realPath)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func (h *SFTPHandler) Filewrite(r *sftp.Request) (io.WriterAt, error) {
	realPath := h.getRealPath(r.Filepath)
	log.Printf("[SFTP] %s: Write %s", h.username, r.Filepath)

	// Ensure directory exists
	dir := filepath.Dir(realPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	file, err := os.Create(realPath)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func (h *SFTPHandler) Filecmd(r *sftp.Request) error {
	realPath := h.getRealPath(r.Filepath)
	log.Printf("[SFTP] %s: Command %s on %s", h.username, r.Method, r.Filepath)

	switch r.Method {
	case "Setstat":
		return nil // Ignore setstat for now
	case "Rename":
		newPath := h.getRealPath(r.Target)
		return os.Rename(realPath, newPath)
	case "Rmdir":
		return os.Remove(realPath)
	case "Remove":
		return os.Remove(realPath)
	case "Mkdir":
		return os.MkdirAll(realPath, 0755)
	case "Link":
		newPath := h.getRealPath(r.Target)
		return os.Link(realPath, newPath)
	case "Symlink":
		newPath := h.getRealPath(r.Target)
		return os.Symlink(realPath, newPath)
	}

	return sftp.ErrSshFxOpUnsupported
}

func (h *SFTPHandler) Filelist(r *sftp.Request) (sftp.ListerAt, error) {
	realPath := h.getRealPath(r.Filepath)
	log.Printf("[SFTP] %s: List %s", h.username, r.Filepath)

	switch r.Method {
	case "List":
		entries, err := os.ReadDir(realPath)
		if err != nil {
			return nil, err
		}

		var infos []os.FileInfo
		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil {
				continue
			}
			infos = append(infos, info)
		}
		return listerat(infos), nil

	case "Stat":
		log.Printf("[SFTP] %s: Stat %s", h.username, r.Filepath)
		info, err := os.Stat(realPath)
		if err != nil {
			return nil, err
		}
		return listerat([]os.FileInfo{info}), nil

	case "Readlink":
		target, err := os.Readlink(realPath)
		if err != nil {
			return nil, err
		}
		info, err := os.Stat(target)
		if err != nil {
			return nil, err
		}
		return listerat([]os.FileInfo{info}), nil
	}

	return nil, sftp.ErrSshFxOpUnsupported
}

// listerat implements sftp.ListerAt
type listerat []os.FileInfo

func (l listerat) ListAt(ls []os.FileInfo, offset int64) (int, error) {
	if offset >= int64(len(l)) {
		return 0, io.EOF
	}
	n := copy(ls, l[offset:])
	if n < len(ls) {
		return n, io.EOF
	}
	return n, nil
}

// getRealPath converts SFTP path to actual filesystem path
func (h *SFTPHandler) getRealPath(sftpPath string) string {
	// Clean the path
	sftpPath = filepath.Clean("/" + sftpPath)

	// Determine which media directory to use based on path
	parts := strings.Split(sftpPath, string(filepath.Separator))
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
		return filepath.Join(musicDir, strings.TrimPrefix(sftpPath, string(filepath.Separator)))
	}
}

// generateOrLoadHostKey generates or loads the SSH host key
func generateOrLoadHostKey() (ssh.Signer, error) {
	keyPath := "ssh_host_key"

	// Try to load existing key
	if keyData, err := os.ReadFile(keyPath); err == nil {
		return ssh.ParsePrivateKey(keyData)
	}

	// Generate new key
	log.Println("[SFTP] Generating new SSH host key...")
	privateKey, err := generateSSHKey()
	if err != nil {
		return nil, err
	}

	// Save key
	if err := os.WriteFile(keyPath, privateKey, 0600); err != nil {
		log.Printf("[SFTP] Warning: failed to save host key: %v", err)
	}

	return ssh.ParsePrivateKey(privateKey)
}

// generateSSHKey generates an RSA SSH key
func generateSSHKey() ([]byte, error) {
	// This is a simplified version - you'd want to use crypto/rsa or crypto/ed25519
	// For now, we'll require an existing key or manual generation
	return nil, fmt.Errorf("please generate SSH host key manually: ssh-keygen -t rsa -f ssh_host_key -N ''")
}

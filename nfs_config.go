package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// NFSConfig handles NFS export configuration
type NFSConfig struct {
	Exports []NFSExport
}

// NFSExport represents an NFS export entry
type NFSExport struct {
	Path      string
	Clients   string // IP range or hostname
	Options   string
	Comment   string
}

// GenerateNFSExports creates /etc/exports configuration
func GenerateNFSExports(configPath string, config *NFSConfig) error {
	file, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("failed to create exports file: %v", err)
	}
	defer file.Close()

	for _, export := range config.Exports {
		if export.Comment != "" {
			fmt.Fprintf(file, "# %s\n", export.Comment)
		}
		fmt.Fprintf(file, "%s %s(%s)\n", export.Path, export.Clients, export.Options)
	}

	return nil
}

// SetupNFSServer configures NFS exports for MediaServer
func SetupNFSServer() error {
	// Check if NFS is installed
	if _, err := exec.LookPath("exportfs"); err != nil {
		return fmt.Errorf("nfs-kernel-server not installed: install with 'sudo apt install nfs-kernel-server' or 'sudo yum install nfs-utils'")
	}

	// Create config directory
	configDir := filepath.Join(".", "nfs")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %v", err)
	}

	// Generate configuration
	config := &NFSConfig{
		Exports: []NFSExport{
			{
				Path:    MUSIC_PATH,
				Clients: "192.168.0.0/16", // Local network - adjust as needed
				Options: "rw,sync,no_subtree_check,no_root_squash,fsid=1",
				Comment: "MediaServer Music Library",
			},
			{
				Path:    PICTURES_PATH,
				Clients: "192.168.0.0/16",
				Options: "rw,sync,no_subtree_check,no_root_squash,fsid=2",
				Comment: "MediaServer Photo Library",
			},
			{
				Path:    VIDEOS_PATH,
				Clients: "192.168.0.0/16",
				Options: "rw,sync,no_subtree_check,no_root_squash,fsid=3",
				Comment: "MediaServer Video Library",
			},
		},
	}

	exportsPath := filepath.Join(configDir, "exports")
	if err := GenerateNFSExports(exportsPath, config); err != nil {
		return err
	}

	fmt.Printf("NFS exports configuration generated at: %s\n", exportsPath)
	fmt.Println("\nTo enable NFS file sharing:")
	fmt.Println("1. Append exports to system NFS config:")
	fmt.Printf("   sudo cat %s | sudo tee -a /etc/exports\n", exportsPath)
	fmt.Println("2. Export the shares:")
	fmt.Println("   sudo exportfs -ra")
	fmt.Println("3. Restart NFS service:")
	fmt.Println("   sudo systemctl restart nfs-kernel-server  # Debian/Ubuntu")
	fmt.Println("   sudo systemctl restart nfs-server         # RHEL/CentOS/Fedora")
	fmt.Println("4. Enable NFS on startup:")
	fmt.Println("   sudo systemctl enable nfs-kernel-server")
	fmt.Println("5. Open firewall ports:")
	fmt.Println("   sudo firewall-cmd --add-service=nfs --permanent")
	fmt.Println("   sudo firewall-cmd --add-service=rpc-bind --permanent")
	fmt.Println("   sudo firewall-cmd --add-service=mountd --permanent")
	fmt.Println("   sudo firewall-cmd --reload")
	fmt.Println("\nMount from Linux/macOS/Unix:")
	fmt.Println("   sudo mount -t nfs SERVER_IP:/path/to/Music /mnt/music")
	fmt.Println("   sudo mount -t nfs SERVER_IP:/path/to/Pictures /mnt/photos")
	fmt.Println("   sudo mount -t nfs SERVER_IP:/path/to/Videos /mnt/videos")

	return nil
}

// CheckNFSStatus checks if NFS server is running
func CheckNFSStatus() (bool, error) {
	// Try both service names (depends on distro)
	for _, service := range []string{"nfs-kernel-server", "nfs-server"} {
		cmd := exec.Command("systemctl", "is-active", service)
		if err := cmd.Run(); err == nil {
			return true, nil
		}
	}
	return false, nil
}

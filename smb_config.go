package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"text/template"
)

// SMBConfig generates Samba configuration
type SMBConfig struct {
	WorkGroup    string
	ServerString string
	NetBIOSName  string
	Shares       []SMBShare
}

// SMBShare represents a Samba share
type SMBShare struct {
	Name      string
	Path      string
	Comment   string
	ReadOnly  bool
	Browsable bool
	GuestOK   bool
}

const smbConfigTemplate = `[global]
   workgroup = {{.WorkGroup}}
   server string = {{.ServerString}}
   netbios name = {{.NetBIOSName}}
   security = user
   map to guest = bad user
   dns proxy = no

   # Logging
   log file = /var/log/samba/log.%m
   max log size = 1000

   # Performance
   socket options = TCP_NODELAY IPTOS_LOWDELAY SO_RCVBUF=131072 SO_SNDBUF=131072
   read raw = yes
   write raw = yes

   # SMB Protocol versions
   server min protocol = SMB2
   server max protocol = SMB3

   # Disable printing
   load printers = no
   printing = bsd
   printcap name = /dev/null
   disable spoolss = yes

{{range .Shares}}
[{{.Name}}]
   comment = {{.Comment}}
   path = {{.Path}}
   browsable = {{if .Browsable}}yes{{else}}no{{end}}
   read only = {{if .ReadOnly}}yes{{else}}no{{end}}
   guest ok = {{if .GuestOK}}yes{{else}}no{{end}}
   create mask = 0644
   directory mask = 0755
   force user = %U
   valid users = @users

{{end}}
`

// GenerateSMBConfig creates a Samba configuration file
func GenerateSMBConfig(configPath string, config *SMBConfig) error {
	tmpl, err := template.New("smb").Parse(smbConfigTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse template: %v", err)
	}

	file, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("failed to create config file: %v", err)
	}
	defer file.Close()

	if err := tmpl.Execute(file, config); err != nil {
		return fmt.Errorf("failed to execute template: %v", err)
	}

	return nil
}

// SetupSMBServer configures Samba for MediaServer
func SetupSMBServer() error {
	// Check if Samba is installed
	if _, err := exec.LookPath("smbd"); err != nil {
		return fmt.Errorf("samba not installed: install with 'sudo apt install samba' or 'sudo yum install samba'")
	}

	// Create config directory
	configDir := filepath.Join(".", "samba")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %v", err)
	}

	// Generate configuration
	config := &SMBConfig{
		WorkGroup:    "WORKGROUP",
		ServerString: "MediaServer - %h",
		NetBIOSName:  "MEDIASERVER",
		Shares: []SMBShare{
			{
				Name:      "Music",
				Path:      MUSIC_PATH,
				Comment:   "MediaServer Music Library",
				ReadOnly:  false,
				Browsable: true,
				GuestOK:   false,
			},
			{
				Name:      "Photos",
				Path:      PICTURES_PATH,
				Comment:   "MediaServer Photo Library",
				ReadOnly:  false,
				Browsable: true,
				GuestOK:   false,
			},
			{
				Name:      "Videos",
				Path:      VIDEOS_PATH,
				Comment:   "MediaServer Video Library",
				ReadOnly:  false,
				Browsable: true,
				GuestOK:   false,
			},
		},
	}

	configPath := filepath.Join(configDir, "smb.conf")
	if err := GenerateSMBConfig(configPath, config); err != nil {
		return err
	}

	fmt.Printf("SMB configuration generated at: %s\n", configPath)
	fmt.Println("\nTo enable SMB/CIFS file sharing:")
	fmt.Println("1. Copy the config to Samba:")
	fmt.Printf("   sudo cp %s /etc/samba/smb.conf\n", configPath)
	fmt.Println("2. Create Samba users (same as MediaServer users):")
	fmt.Println("   sudo smbpasswd -a YOUR_USERNAME")
	fmt.Println("3. Restart Samba service:")
	fmt.Println("   sudo systemctl restart smbd nmbd")
	fmt.Println("4. Enable Samba on startup:")
	fmt.Println("   sudo systemctl enable smbd nmbd")
	fmt.Println("5. Open firewall ports:")
	fmt.Println("   sudo firewall-cmd --add-service=samba --permanent")
	fmt.Println("   sudo firewall-cmd --reload")
	fmt.Println("\nAccess from Windows:")
	fmt.Println("   \\\\MEDIASERVER\\Music")
	fmt.Println("   \\\\MEDIASERVER\\Photos")
	fmt.Println("   \\\\MEDIASERVER\\Videos")

	return nil
}

// CheckSMBStatus checks if Samba is running
func CheckSMBStatus() (bool, error) {
	cmd := exec.Command("systemctl", "is-active", "smbd")
	err := cmd.Run()
	return err == nil, nil
}

// SyncSMBUsers syncs MediaServer users to Samba
func SyncSMBUsers() error {
	// This would integrate with the user store to automatically
	// create/update Samba users when MediaServer users are created
	// For now, this is manual via smbpasswd
	return nil
}

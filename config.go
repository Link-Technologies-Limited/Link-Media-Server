package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all server configuration
type Config struct {
	ServerPort              int      `json:"server_port"`
	MusicPath               string   `json:"music_path"`
	PicturesPath            string   `json:"pictures_path"`
	VideoPath               string   `json:"video_path"`
	DocumentsPath           string   `json:"documents_path"`
	MaxUploadSize           int64    `json:"max_upload_size"`
	EnableTranscode         bool     `json:"enable_transcode"`
	TranscodeQuality        string   `json:"transcode_quality"`
	ThumbnailSize           int      `json:"thumbnail_size"`
	CacheEnabled            bool     `json:"cache_enabled"`
	CachePath               string   `json:"cache_path"`
	LogLevel                string   `json:"log_level"`
	AllowedOrigins          []string `json:"allowed_origins"`
	SessionTimeout          int      `json:"session_timeout"` // in hours
	MaxSessions             int      `json:"max_sessions"`
	EnableMetrics           bool     `json:"enable_metrics"`
	ThemeDefault            string   `json:"theme_default"`
	LayoutDefault           string   `json:"layout_default"`
	EnableFTP               bool     `json:"enable_ftp"`
	FTPPort                 int      `json:"ftp_port"`
	EnableSFTP              bool     `json:"enable_sftp"`
	SFTPPort                int      `json:"sftp_port"`
	EnableSMB               bool     `json:"enable_smb"`
	EnableNFS               bool     `json:"enable_nfs"`
	AuthRequired            bool     `json:"auth_required"`
	MasterConfigPath        string   `json:"master_config_path"`
	ListCacheEnabled        bool     `json:"list_cache_enabled"`
	ListCacheTTLSeconds     int      `json:"list_cache_ttl_seconds"`
	MetadataCacheEnabled    bool     `json:"metadata_cache_enabled"`
	MetadataCacheMaxEntries int      `json:"metadata_cache_max_entries"`
	MetadataLazy            bool     `json:"metadata_lazy"`
	FastListThreshold       int      `json:"fast_list_threshold"`
	SearchMaxResults        int      `json:"search_max_results"`
}

var serverConfig *Config

// Default configuration
func getDefaultConfig() *Config {
	return &Config{
		ServerPort:              8080,
		MusicPath:               "/home/aidanw/Music/",
		PicturesPath:            "/home/aidanw/Pictures",
		VideoPath:               "/home/aidanw/Videos",
		DocumentsPath:           "/home/aidanw/Documents",
		MaxUploadSize:           500 * 1024 * 1024, // 500MB
		EnableTranscode:         false,
		TranscodeQuality:        "medium",
		ThumbnailSize:           200,
		CacheEnabled:            true,
		CachePath:               "./cache",
		LogLevel:                "info",
		AllowedOrigins:          []string{"*"},
		SessionTimeout:          168, // 7 days in hours
		MaxSessions:             100,
		EnableMetrics:           true,
		ThemeDefault:            "light",
		LayoutDefault:           "grid",
		EnableFTP:               true,
		FTPPort:                 2121,
		EnableSFTP:              true,
		SFTPPort:                2222,
		EnableSMB:               false,
		EnableNFS:               false,
		AuthRequired:            false,
		MasterConfigPath:        "data/master_config.json",
		ListCacheEnabled:        true,
		ListCacheTTLSeconds:     30,
		MetadataCacheEnabled:    true,
		MetadataCacheMaxEntries: 20000,
		MetadataLazy:            true,
		FastListThreshold:       1000,
		SearchMaxResults:        500,
	}
}

// LoadConfig loads configuration from file or creates default
func LoadConfig(filename string) (*Config, error) {
	config := getDefaultConfig()
	if strings.HasSuffix(strings.ToLower(filename), ".json") {
		return loadConfigJSON(filename, config)
	}

	// If config file doesn't exist, create it with defaults
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		if err := SaveConfig(filename, config); err != nil {
			return nil, fmt.Errorf("failed to create default config: %v", err)
		}
		fmt.Printf("Created default configuration file: %s\n", filename)
		return config, nil
	}

	// Read existing config file
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse key=value
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			fmt.Printf("Warning: Invalid config line %d: %s\n", lineNum, line)
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Remove quotes if present
		value = strings.Trim(value, "\"'")

		// Set config values
		switch key {
		case "server_port":
			if port, err := strconv.Atoi(value); err == nil {
				config.ServerPort = port
			}
		case "music_path":
			config.MusicPath = value
		case "pictures_path":
			config.PicturesPath = value
		case "video_path":
			config.VideoPath = value
		case "documents_path":
			config.DocumentsPath = value
		case "max_upload_size":
			if size, err := strconv.ParseInt(value, 10, 64); err == nil {
				config.MaxUploadSize = size
			}
		case "enable_transcode":
			config.EnableTranscode = value == "true" || value == "1"
		case "transcode_quality":
			config.TranscodeQuality = value
		case "thumbnail_size":
			if size, err := strconv.Atoi(value); err == nil {
				config.ThumbnailSize = size
			}
		case "cache_enabled":
			config.CacheEnabled = value == "true" || value == "1"
		case "cache_path":
			config.CachePath = value
		case "log_level":
			config.LogLevel = value
		case "allowed_origins":
			config.AllowedOrigins = strings.Split(value, ",")
		case "session_timeout":
			if timeout, err := strconv.Atoi(value); err == nil {
				config.SessionTimeout = timeout
			}
		case "max_sessions":
			if max, err := strconv.Atoi(value); err == nil {
				config.MaxSessions = max
			}
		case "enable_metrics":
			config.EnableMetrics = value == "true" || value == "1"
		case "theme_default":
			config.ThemeDefault = value
		case "layout_default":
			config.LayoutDefault = value
		case "enable_ftp":
			config.EnableFTP = value == "true" || value == "1"
		case "ftp_port":
			if port, err := strconv.Atoi(value); err == nil {
				config.FTPPort = port
			}
		case "enable_sftp":
			config.EnableSFTP = value == "true" || value == "1"
		case "sftp_port":
			if port, err := strconv.Atoi(value); err == nil {
				config.SFTPPort = port
			}
		case "enable_smb":
			config.EnableSMB = value == "true" || value == "1"
		case "enable_nfs":
			config.EnableNFS = value == "true" || value == "1"
		case "auth_required":
			config.AuthRequired = value == "true" || value == "1"
		case "master_config_path":
			config.MasterConfigPath = value
		case "list_cache_enabled":
			config.ListCacheEnabled = value == "true" || value == "1"
		case "list_cache_ttl_seconds":
			if ttl, err := strconv.Atoi(value); err == nil {
				config.ListCacheTTLSeconds = ttl
			}
		case "metadata_cache_enabled":
			config.MetadataCacheEnabled = value == "true" || value == "1"
		case "metadata_cache_max_entries":
			if count, err := strconv.Atoi(value); err == nil {
				config.MetadataCacheMaxEntries = count
			}
		case "metadata_lazy":
			config.MetadataLazy = value == "true" || value == "1"
		case "fast_list_threshold":
			if count, err := strconv.Atoi(value); err == nil {
				config.FastListThreshold = count
			}
		case "search_max_results":
			if count, err := strconv.Atoi(value); err == nil {
				config.SearchMaxResults = count
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return config, nil
}

// SaveConfig saves configuration to file
func SaveConfig(filename string, config *Config) error {
	if strings.HasSuffix(strings.ToLower(filename), ".json") {
		return saveConfigJSON(filename, config)
	}
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	// Write header
	writer.WriteString("# Link Media Software Configuration File\n")
	writer.WriteString("# Generated automatically - edit with caution\n\n")

	// Server settings
	writer.WriteString("# Server Configuration\n")
	writer.WriteString(fmt.Sprintf("server_port=%d\n", config.ServerPort))
	writer.WriteString("\n")

	// Media paths
	writer.WriteString("# Media Directory Paths\n")
	writer.WriteString(fmt.Sprintf("music_path=%s\n", config.MusicPath))
	writer.WriteString(fmt.Sprintf("pictures_path=%s\n", config.PicturesPath))
	writer.WriteString(fmt.Sprintf("video_path=%s\n", config.VideoPath))
	writer.WriteString(fmt.Sprintf("documents_path=%s\n", config.DocumentsPath))
	writer.WriteString("\n")

	// Upload settings
	writer.WriteString("# Upload Settings\n")
	writer.WriteString(fmt.Sprintf("max_upload_size=%d\n", config.MaxUploadSize))
	writer.WriteString("\n")

	// Transcoding
	writer.WriteString("# Transcoding Settings\n")
	writer.WriteString(fmt.Sprintf("enable_transcode=%t\n", config.EnableTranscode))
	writer.WriteString(fmt.Sprintf("transcode_quality=%s\n", config.TranscodeQuality))
	writer.WriteString("\n")

	// Thumbnails
	writer.WriteString("# Thumbnail Settings\n")
	writer.WriteString(fmt.Sprintf("thumbnail_size=%d\n", config.ThumbnailSize))
	writer.WriteString("\n")

	// Cache
	writer.WriteString("# Cache Settings\n")
	writer.WriteString(fmt.Sprintf("cache_enabled=%t\n", config.CacheEnabled))
	writer.WriteString(fmt.Sprintf("cache_path=%s\n", config.CachePath))
	writer.WriteString("\n")

	// Logging
	writer.WriteString("# Logging Settings\n")
	writer.WriteString(fmt.Sprintf("log_level=%s\n", config.LogLevel))
	writer.WriteString("\n")

	// Security
	writer.WriteString("# Security Settings\n")
	writer.WriteString(fmt.Sprintf("allowed_origins=%s\n", strings.Join(config.AllowedOrigins, ",")))
	writer.WriteString(fmt.Sprintf("session_timeout=%d\n", config.SessionTimeout))
	writer.WriteString(fmt.Sprintf("max_sessions=%d\n", config.MaxSessions))
	writer.WriteString("\n")

	// Metrics
	writer.WriteString("# Metrics Settings\n")
	writer.WriteString(fmt.Sprintf("enable_metrics=%t\n", config.EnableMetrics))
	writer.WriteString("\n")

	// Protocols
	writer.WriteString("# Protocol Settings\n")
	writer.WriteString(fmt.Sprintf("enable_ftp=%t\n", config.EnableFTP))
	writer.WriteString(fmt.Sprintf("ftp_port=%d\n", config.FTPPort))
	writer.WriteString(fmt.Sprintf("enable_sftp=%t\n", config.EnableSFTP))
	writer.WriteString(fmt.Sprintf("sftp_port=%d\n", config.SFTPPort))
	writer.WriteString(fmt.Sprintf("enable_smb=%t\n", config.EnableSMB))
	writer.WriteString(fmt.Sprintf("enable_nfs=%t\n", config.EnableNFS))
	writer.WriteString("\n")

	// Permissions
	writer.WriteString("# Permissions\n")
	writer.WriteString(fmt.Sprintf("auth_required=%t\n", config.AuthRequired))
	writer.WriteString(fmt.Sprintf("master_config_path=%s\n", config.MasterConfigPath))
	writer.WriteString("\n")

	// Performance
	writer.WriteString("# Performance\n")
	writer.WriteString(fmt.Sprintf("list_cache_enabled=%t\n", config.ListCacheEnabled))
	writer.WriteString(fmt.Sprintf("list_cache_ttl_seconds=%d\n", config.ListCacheTTLSeconds))
	writer.WriteString(fmt.Sprintf("metadata_cache_enabled=%t\n", config.MetadataCacheEnabled))
	writer.WriteString(fmt.Sprintf("metadata_cache_max_entries=%d\n", config.MetadataCacheMaxEntries))
	writer.WriteString(fmt.Sprintf("metadata_lazy=%t\n", config.MetadataLazy))
	writer.WriteString(fmt.Sprintf("fast_list_threshold=%d\n", config.FastListThreshold))
	writer.WriteString(fmt.Sprintf("search_max_results=%d\n", config.SearchMaxResults))
	writer.WriteString("\n")

	// UI Defaults
	writer.WriteString("# UI Default Settings\n")
	writer.WriteString(fmt.Sprintf("theme_default=%s\n", config.ThemeDefault))
	writer.WriteString(fmt.Sprintf("layout_default=%s\n", config.LayoutDefault))
	writer.WriteString("\n")

	return nil
}

// GetConfig returns the current configuration
func GetConfig() *Config {
	if serverConfig == nil {
		serverConfig = getDefaultConfig()
	}
	return serverConfig
}

// SetConfig sets the server configuration
func SetConfig(config *Config) {
	serverConfig = config
}

func loadConfigJSON(filename string, config *Config) (*Config, error) {
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		if err := saveConfigJSON(filename, config); err != nil {
			return nil, fmt.Errorf("failed to create default config: %v", err)
		}
		fmt.Printf("Created default configuration file: %s\n", filename)
		return config, nil
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return config, nil
	}

	if err := json.Unmarshal(data, config); err != nil {
		return nil, err
	}

	return config, nil
}

func saveConfigJSON(filename string, config *Config) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

# Configuration

MediaServer supports two configuration formats:
- `.conf` key/value format (default)
- `.json` format

The configuration file is loaded on startup. If it does not exist, a default file is generated.

## config.conf format
Example:

```ini
# Server Configuration
server_port=8080

# Media Directory Paths
music_path=/home/aidanw/Music/
pictures_path=/home/aidanw/Pictures
video_path=/home/aidanw/Videos
documents_path=/home/aidanw/Documents

# Upload Settings
max_upload_size=524288000

# Transcoding Settings
enable_transcode=false
transcode_quality=medium

# Thumbnail Settings
thumbnail_size=200

# Cache Settings
cache_enabled=true
cache_path=./cache

# Logging Settings
log_level=info

# Security Settings
allowed_origins=*
session_timeout=168
max_sessions=100

# Metrics Settings
enable_metrics=true

# Protocol Settings
enable_ftp=true
ftp_port=2121
enable_sftp=true
sftp_port=2222
enable_smb=false
enable_nfs=false

# Permissions
auth_required=false
master_config_path=data/master_config.json

# Performance
list_cache_enabled=true
list_cache_ttl_seconds=30
metadata_cache_enabled=true
metadata_cache_max_entries=20000
metadata_lazy=true
fast_list_threshold=1000
search_max_results=500

# UI Default Settings
theme_default=light
layout_default=grid
```

## config.json format
If the config file ends with `.json`, it uses JSON keys matching the names in the config struct.

Example:

```json
{
  "server_port": 8080,
  "music_path": "/home/aidanw/Music/",
  "pictures_path": "/home/aidanw/Pictures",
  "video_path": "/home/aidanw/Videos",
  "documents_path": "/home/aidanw/Documents",
  "max_upload_size": 524288000,
  "enable_transcode": false,
  "transcode_quality": "medium",
  "thumbnail_size": 200,
  "cache_enabled": true,
  "cache_path": "./cache",
  "log_level": "info",
  "allowed_origins": ["*"],
  "session_timeout": 168,
  "max_sessions": 100,
  "enable_metrics": true,
  "theme_default": "light",
  "layout_default": "grid",
  "enable_ftp": true,
  "ftp_port": 2121,
  "enable_sftp": true,
  "sftp_port": 2222,
  "enable_smb": false,
  "enable_nfs": false,
  "auth_required": false,
  "master_config_path": "data/master_config.json",
  "list_cache_enabled": true,
  "list_cache_ttl_seconds": 30,
  "metadata_cache_enabled": true,
  "metadata_cache_max_entries": 20000,
  "metadata_lazy": true,
  "fast_list_threshold": 1000,
  "search_max_results": 500
}
```

## Key descriptions
- `server_port`: HTTP server port for the web UI and API.
- `music_path`, `pictures_path`, `video_path`, `documents_path`: base directories for each library.
- `max_upload_size`: max upload payload in bytes.
- `enable_transcode`, `transcode_quality`: placeholders for future transcoding behavior.
- `thumbnail_size`: pixel size for generated thumbnails.
- `cache_enabled`: toggles filesystem caches.
- `cache_path`: on-disk cache path for thumbnails.
- `log_level`: log verbosity setting used by the server.
- `allowed_origins`: CORS allow-list; `*` allows all origins.
- `session_timeout`: session expiration in hours.
- `max_sessions`: max concurrent sessions per user.
- `enable_metrics`: toggles metrics collection.
- `theme_default`, `layout_default`: default UI preferences.
- `enable_ftp`, `ftp_port`: toggle and port for FTP server.
- `enable_sftp`, `sftp_port`: toggle and port for SFTP server.
- `enable_smb`, `enable_nfs`: toggle SMB/NFS config generation helpers.
- `auth_required`: require auth for file endpoints and API.
- `master_config_path`: path to master access rules file.
- `list_cache_enabled`, `list_cache_ttl_seconds`: directory listing cache options.
- `metadata_cache_enabled`, `metadata_cache_max_entries`, `metadata_lazy`: metadata cache behavior.
- `fast_list_threshold`: metadata is lazy above this number of items.
- `search_max_results`: max search results returned by the API.

## Master access rules
Permissions are defined in `master_config_path` (default `data/master_config.json`).
The file is created on first run if it does not exist. It supports:
- `roles` with allow/deny patterns and permissions
- per-user overrides

See `docs/architecture.md` for how permissions are enforced.

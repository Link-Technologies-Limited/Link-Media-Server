# Link Media Server (Stable Beta)

<p align="center">
  <img src="https://img.shields.io/badge/status-active-success?style=for-the-badge&labelColor=1e1e1e">
  <img src="https://img.shields.io/badge/language-Go-00ADD8?style=for-the-badge&labelColor=1e1e1e">
  <img src="https://img.shields.io/badge/ui-web%20%2B%20qt-blueviolet?style=for-the-badge&labelColor=1e1e1e">
  <img src="https://img.shields.io/badge/license-CC0--1.0-lightgrey?style=for-the-badge&labelColor=1e1e1e">
</p>

<p align="center">
  <img src="https://img.shields.io/badge/ftp-supported-4caf50?style=flat-square&labelColor=1e1e1e">
  <img src="https://img.shields.io/badge/smb-supported-4caf50?style=flat-square&labelColor=1e1e1e">
  <img src="https://img.shields.io/badge/ssh%2Fsftp-supported-4caf50?style=flat-square&labelColor=1e1e1e">
  <img src="https://img.shields.io/badge/self--hosted-yes-2196f3?style=flat-square&labelColor=1e1e1e">
</p>

---

## Overview

**Link Media Server (LMS)** is an open-source, self-hosted media server that lives between bloated streaming platforms and bare file servers. Built in Go with a modern web interface, LMS gives you complete control over your media library while keeping things simple.

Access your entire media collection from any device on your network through a browser, or use traditional protocols (FTP, SMB, SSH) to integrate with your existing workflow. No account registration. No phone-home telemetry. Just your media, your way.

**Key Philosophy:**
- Local-first, network-optional
- One library, multiple access methods
- Filesystem-based, human-readable structure
- Lightweight and focused

---

## Who Is This For?

- **Plex/Jellyfin refugees** who want something simpler without transcoding overhead
- **Home network users** who need multi-device media access without cloud dependencies
- **Privacy-conscious users** who want complete ownership of their media infrastructure
- **Tinkerers** who appreciate clean, hackable codebases over feature bloat

---

## Features

### 🎵 Smart Audio Library
- Automatic **Artist → Album → Track** organization
- Reads embedded metadata (ID3, FLAC, MP4, Vorbis)
- Album art extraction and display
- Per-user playback queues and sorting
- In-browser audio player with progress tracking
- Folder-based structure—no proprietary databases

### 🎬 Video Streaming
- Direct browser playback with HTML5 video
- Per-user resume points
- Subtitle support when available
- HTTP range request streaming for instant seeking

### 🌐 Web Interface
- Modern, responsive UI served by the server
- Works on phones, tablets, laptops, desktops
- No client installation required
- Fast local network streaming
- Drag-and-drop file uploads

### 📁 Multi-Protocol Access
The same media library is accessible through:
- **Web UI** - Browser-based interface
- **FTP** - Traditional file transfer
- **SMB** - Windows/Mac network shares
- **SSH/SFTP** - Secure shell access

All protocols share the same permissions and filesystem model.

### 👥 Multi-User Support
- User accounts with role-based permissions
- Per-user playback progress and history
- Individual sorting and display preferences
- Permission-based file and folder access

---

## How It Works

### Audio Library Structure

LMS uses a simple folder convention that's both human-readable and machine-parsable:
```
/data/media/audio/
├── The Beatles/
│   ├── Abbey Road/
│   │   ├── 01 - Come Together.mp3
│   │   ├── 02 - Something.mp3
│   │   └── cover.jpg
│   └── Rubber Soul/
│       ├── 01 - Drive My Car.flac
│       └── 02 - Norwegian Wood.flac
└── Pink Floyd/
    └── Dark Side of the Moon/
        ├── 01 - Speak to Me.mp3
        └── cover.jpg
```

**Rules:**
- Each folder inside `/audio` = **Artist**
- Each folder inside an Artist = **Album**  
- Files inside Albums = **Tracks**
- Embedded metadata is preferred; folder names are fallbacks
- Album art is detected automatically (`cover.jpg`, `folder.jpg`, or embedded)

### Recommended Directory Layout
```
/data/
└── media/
    ├── audio/           # Music library (organized by Artist/Album)
    ├── video/           # Video library (flat or organized)
    │   ├── Movies/
    │   └── TV Shows/
    └── uploads/         # User upload areas
        └── username/
            └── inbox/
```

---

## Installation

### Requirements
- **OS:** Linux (primary), macOS (development/testing), or Docker
- **RAM:** 512MB minimum, 1GB recommended
- **CPU:** Any modern CPU (LMS is lightweight)
- **Storage:** Enough for your media library
- **Network:** Local network access

### Quick Start
```bash
# Coming soon - installation will be as simple as:
go install github.com/yourusername/link-media-server@latest

# Or using Docker:
docker run -d \
  -p 8080:8080 \
  -v /path/to/media:/data/media \
  link-media-server
```

Once running, access the web interface at:
```
http://<server-ip>:8080
```

Default credentials and configuration instructions will be provided on first launch.

---

## Configuration

### Basic Setup

1. **Point LMS at your media folders** - Edit the config file or set environment variables
2. **Create user accounts** - Admin interface for user management
3. **Set permissions** - Control what each user can access
4. **Access from any device** - Use the web UI or connect via FTP/SMB/SSH

### Protocol Configuration

Each protocol can be enabled/disabled independently:
```yaml
# config.yaml example (format TBD)
web:
  enabled: true
  port: 8080

ftp:
  enabled: true
  port: 21

smb:
  enabled: true
  port: 445

ssh:
  enabled: true
  port: 22
```

---

## Comparison

| Feature | LMS | Plex | Jellyfin |
|---------|-----|------|----------|
| Self-hosted | ✅ | ✅ | ✅ |
| No external auth required | ✅ | ❌ | ✅ |
| Multi-protocol access | ✅ | ❌ | ❌ |
| Lightweight resource usage | ✅ | ❌ | △ |
| Filesystem-based library | ✅ | ❌ | ❌ |
| Open source | ✅ (CC0) | △ | ✅ (GPL) |
| Transcoding | ⏳ Planned | ✅ | ✅ |
| Mobile apps | ⏳ Planned | ✅ | ✅ |

---

## Security

**LMS is designed for trusted home networks.** 

- All protocols support authentication
- File system permissions are respected
- User-based access control
- No telemetry or phone-home behavior

### Remote Access

For access outside your home network:
- Use a VPN (recommended)
- Use SSH tunneling
- Configure reverse proxy with HTTPS (guide coming soon)

**Do not expose LMS directly to the internet without proper security measures.**

---

## Roadmap

### Version 1.0 Targets
- [x] Web interface with audio/video playback
- [x] Multi-user support
- [x] FTP/SMB/SSH protocol support
- [ ] Complete installation documentation
- [ ] Configuration file system
- [ ] User management UI

### Future Enhancements
- [ ] Qt desktop application (Linux & macOS)
- [ ] Playlist management and smart playlists
- [ ] Transcoding and adaptive streaming
- [ ] Plugin system for extensibility
- [ ] Mobile applications (iOS/Android)
- [ ] Advanced search and filtering
- [ ] Podcast support
- [ ] E-book library management

---

## Development

### Building from Source
```bash
# Clone the repository
git clone https://github.com/yourusername/link-media-server.git
cd link-media-server

# Build
go build -o lms cmd/server/main.go

# Run
./lms --config config.yaml
```

### Project Structure
```
link-media-server/
├── cmd/
│   └── server/          # Main server entry point
├── internal/
│   ├── audio/           # Audio library management
│   ├── video/           # Video streaming
│   ├── web/             # Web interface handlers
│   ├── ftp/             # FTP server
│   ├── smb/             # SMB server
│   └── ssh/             # SSH/SFTP server
├── web/
│   ├── static/          # CSS, JS, images
│   └── templates/       # HTML templates
└── config/              # Configuration files
```

---

## Contributing

Link Media Server is fully open source and community-driven.

**Ways to contribute:**
- Report bugs and request features via GitHub Issues
- Submit pull requests for bug fixes or new features
- Improve documentation
- Share your setup and use cases
- Help others in discussions

**Code contributions:**
- Follow Go best practices and formatting (`gofmt`)
- Write tests for new features
- Update documentation for API changes
- Keep commits focused and well-described

---

## Screenshots

[Coming soon - web interface preview]

---

## FAQ

**Q: Why another media server?**  
A: Existing solutions are either too complex (Plex, Jellyfin) or too bare-bones (file servers). LMS finds the middle ground.

**Q: Does LMS need internet access?**  
A: No. LMS works entirely on your local network. Internet is only needed for initial software installation.

**Q: Can I access my library remotely?**  
A: Yes, but you should use a VPN or SSH tunnel for security. Native remote access features are planned.

**Q: What about transcoding?**  
A: Transcoding is planned for a future release. Currently, LMS streams files as-is.

**Q: How does LMS compare to Subsonic/Navidrome?**  
A: LMS supports both audio and video, offers multiple access protocols, and has a simpler setup process.

---

## License

This project is released under the **Creative Commons CC0 1.0 Universal** license.

You may use, modify, distribute, and build upon this software for any purpose, commercial or non-commercial, without restriction. No attribution required.

See [LICENSE](LICENSE) for full details.

---

## Philosophy

Link Media Server exists in the space between bloated media platforms and bare file servers.

We believe:
- Your media belongs to you, not a subscription service
- Simple tools are better than complex ecosystems
- Local-first doesn't mean local-only
- Open source means truly open—no strings attached

**Local-first. Simple. Yours.**

---

<p align="center">
  Made with ❤️ for people who own their media
</p>
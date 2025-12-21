# Getting Started

## Requirements
- Go 1.20+ (project uses Go modules)
- Local media folders for music, pictures, and videos

## Build and run
From the repository root:

```bash
go build -o mediaserver
./mediaserver -mode server -config data/config.conf
```

Run the interactive CLI (default):

```bash
./mediaserver
```

Run the split-screen dashboard:

```bash
./mediaserver --split
```

## Quick setup script
Use the setup script to generate a config file and master config:

```bash
./scripts/setup.sh
```

The script prompts for ports, media paths, and auth settings. It also offers to generate an SSH host key for SFTP.

## Command line flags
- `-mode`: `server` or `cli` (default `cli`)
- `-config`: path to the configuration file (default `data/config.conf`)
- `-split`: enable the split-screen dashboard in CLI mode

## First run behavior
- If the config file does not exist, it is created with default values.
- A master permissions file is created at `data/master_config.json` if missing.
- User and session data are stored in `users.json` and `sessions.json` in the repo root.

## Accessing the server
When running in server mode the HTTP UI is available at:
- `http://localhost:<port>`

The server prints the local IP address to help access it from other devices on the network.

## Frontend build (React)
The React UI lives under `frontend/` and builds into `web/dist/`:

```bash
cd frontend
npm install
npm run build
```

Rebuild the Go binary after building the frontend so embedded assets include the React output.

## Data locations
Media paths are controlled by the configuration file:
- `music_path`
- `pictures_path`
- `video_path`
- `documents_path`

The CLI `paths` command shows the currently loaded values.

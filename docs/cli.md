# CLI and TUI

MediaServer ships with an interactive CLI that starts the server in the background and lets you inspect state.

## Running
```bash
./mediaserver
```

Split-screen dashboard mode:
```bash
./mediaserver --split
```

## Core commands
- `status`: server status and media roots
- `paths`: show configured media paths
- `stats`: cached library counts and storage size
- `list <location> [path]`: list files for a location
- `tree <location> [path]`: directory tree view
- `users`: active sessions
- `logs [n]`: runtime log buffer
- `accesslogs [n]`: access log entries
- `config [get <key>]`: show config summary or a specific key
- `extensions`: list installed extensions
- `refresh`: refresh caches and stats
- `clear`: clear the screen
- `help [command]`: help
- `exit`: quit

Locations supported by the CLI:
- `music`
- `pictures`
- `videos`
- `documents`

## Examples
```bash
list music "Artist/Album"
list videos Movies

tree pictures
stats
config get server_port
```

## Notes
- The CLI automatically starts the HTTP server in the background.
- The split-screen dashboard shows cached stats and the recent log buffer.

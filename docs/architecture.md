# Architecture

## High-level components
- HTTP server: serves the web UI, API, and file endpoints.
- CLI/TUI: launches the HTTP server and provides operator commands.
- Extensions: discovers UI extensions under `extensions/` and serves their assets.
- User store: manages users and sessions in JSON files.
- Master config: enforces allow/deny rules and permissions per role and user.
- Metadata store: stores per-file metadata overrides.
- Performance caches: directory listing cache and metadata cache.
- Index store: optional server-wide file index for faster queries.

## Request flow (API)
1. Incoming request hits the API handler.
2. Authentication and master rules are checked (if enabled).
3. Paths are resolved relative to the configured base directory.
4. File system operations or metadata updates are performed.
5. JSON response is returned.

## Data files
- `users.json`: registered users
- `sessions.json`: active sessions and expiry timestamps
- `data/master_config.json`: allow/deny rules and permissions
- `data/metadata.json` (via metadata store): overrides for metadata fields
- `access.log`: access log entries (JSON lines)
- `extensions/`: extension manifests and static assets

## Frontend build
- React UI source lives in `frontend/` and builds to `web/dist/`.
- The server serves `web/dist` when present, otherwise it falls back to `web/`.

## Caching
- Directory listings are cached based on directory modification time.
- Metadata is cached per-file based on size and modification time.
- Caches are invalidated after uploads, deletes, moves, copies, and metadata updates.

## Indexing
- `index_store.go` builds a server index in the background on startup.
- `/api/server/index` exposes the current index data.
- `/api/server/refresh` rebuilds the index.

## Authorization
- `auth_required` gates access to file routes and API.
- Master rules define role-based allow/deny patterns and permissions.
- `authorizeRequest` checks both the user and the target path before an action.

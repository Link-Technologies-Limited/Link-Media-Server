# HTTP API

Base URL: `http://<host>:<port>`

All endpoints are under `/api/` unless noted. The web UI uses the same API.

## Authentication
- Login returns a session token.
- Provide the token as the `Authorization` header for protected endpoints.
- When `auth_required` is enabled, file endpoints and API routes require auth.

### Auth endpoints
- `POST /api/auth/register`
  - Body: `{ "username": "...", "password": "...", "email": "..." }`
- `POST /api/auth/login`
  - Body: `{ "username": "...", "password": "..." }`
  - Response: `{ "token": "...", "user": { ... } }`
- `POST /api/auth/logout`
- `GET /api/auth/me` or `GET /api/auth/current`

## Error format
API errors return JSON:

```json
{
  "error": "message",
  "status": 400,
  "path": "/api/...",
  "request_id": "<id>"
}
```

The server also returns an `X-Request-Id` header for correlation.

## Media listing
- `GET /api/music/list?path=<relative>`
- `GET /api/pictures/list?path=<relative>`
- `GET /api/videos/list?path=<relative>`

## Uploads
- `POST /api/music/upload?path=<relative>`
- `POST /api/pictures/upload?path=<relative>`
- `POST /api/videos/upload?path=<relative>`

Use `multipart/form-data` with a `file` field.

## Create directories
- `POST /api/music/mkdir`
- `POST /api/pictures/mkdir`
- `POST /api/videos/mkdir`

Body:
```json
{ "path": "<parent>", "name": "<folder>" }
```

## Delete
- `DELETE /api/music/delete?path=<relative>`
- `DELETE /api/pictures/delete?path=<relative>`
- `DELETE /api/videos/delete?path=<relative>`

## Rename
- `POST /api/music/rename`
- `POST /api/pictures/rename`
- `POST /api/videos/rename`

Body:
```json
{ "path": "<current>", "newName": "<new-name>" }
```

## Move and copy
- `POST /api/music/move`
- `POST /api/music/copy`
- `POST /api/pictures/move`
- `POST /api/pictures/copy`
- `POST /api/videos/move`
- `POST /api/videos/copy`

Body:
```json
{ "sources": ["<path1>", "<path2>"], "destination": "<folder>" }
```

## Metadata overrides
- `POST /api/metadata/update`

Body:
```json
{
  "location": "music|pictures|videos|documents",
  "path": "<file>",
  "metadata": { "artist": "..." },
  "fields": ["artist"]
}
```

## Directory tree
- `GET /api/directory/tree?location=<location>&path=<relative>`

## Thumbnails and album art
- `GET /api/thumbnail?location=<location>&path=<relative>`
- `GET /api/albumart?location=<location>&path=<relative>`

## File read and write
- `GET /api/file/read?location=<location>&path=<relative>`
- `POST /api/file/write`

Body:
```json
{ "location": "music|pictures|videos|documents", "path": "<file>", "content": "..." }
```

## Configuration
- `GET /api/config/get`
- `POST /api/config/update`

Update body is a JSON object with config keys and values.

## Search
- `GET /api/search?q=<query>&location=<location>&type=<fileType>&tag=<tag>`

## Tags
- `POST /api/tags/add`
- `GET /api/tags/get?location=<location>&path=<relative>`

## Activity logs
- `GET /api/activity/logs`

## Server index
- `GET /api/server/index`
- `POST /api/server/refresh`

## Extensions
- `GET /api/extensions`

Static extension assets are served at:
```
/extensions/<id>/...
```

## API docs endpoint
- `GET /api/docs`

This returns an embedded description of the core endpoints and file types.

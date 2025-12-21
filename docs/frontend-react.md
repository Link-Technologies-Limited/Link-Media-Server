# React Frontend

The UI is now powered by React with a Vite build pipeline.

## Folder layout
- `frontend/`: React source, Vite config, and public assets
- `web/dist/`: build output consumed by the Go server (embedded at build time)

## Install dependencies
From the repo root:

```bash
cd frontend
npm install
```

## Development server
```bash
npm run dev
```

By default Vite serves the UI at `http://localhost:5173`.
Use the MediaServer API at `http://localhost:8080`.

## Build
```bash
npm run build
```

This writes the production assets into `web/dist/`.
Rebuild the Go binary after running the frontend build so the embedded assets include the React UI.

## Notes
- Existing CSS and assets are mirrored under `frontend/public`.
- Static assets placed in `frontend/public` are copied to `web/dist` at build time.

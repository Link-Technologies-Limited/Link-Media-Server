# Extensions

MediaServer supports lightweight extensions by scanning the `extensions/` directory.
Each extension lives in its own subfolder with an `extension.json` manifest and an optional `public/` folder for static assets.

## Manifest format
Create `extensions/<id>/extension.json`:

```json
{
  "id": "sample-extension",
  "name": "Sample Extension",
  "version": "0.1.0",
  "description": "Adds a custom dashboard panel",
  "author": "You",
  "website": "https://example.com",
  "entry": "index.html",
  "public_dir": "public",
  "enabled": true
}
```

## Static assets
If `public_dir` is present (default `public`), assets are served at:

```
/extensions/<id>/<asset>
```

Example:
```
http://localhost:8080/extensions/sample-extension/index.html
```

## API
- `GET /api/extensions` returns the list of detected extensions.

## Notes
- Extensions are discovered on server start. Restart to pick up new extensions.
- Server-side hooks are not implemented yet; extensions are currently static UI add-ons.

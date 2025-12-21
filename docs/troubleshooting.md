# Troubleshooting

## Server fails to start
- Check if the `server_port` is already in use.
- Verify config file syntax (invalid lines are skipped with a warning).
- Ensure media paths exist and have read/write permissions.

## API returns unauthorized
- Confirm `Authorization` header contains a valid session token.
- If using Basic Auth for WebDAV, verify username and password.
- Check `auth_required` in the config.

## SFTP fails to start
- Ensure an SSH host key exists at `ssh_host_key`.
- Generate it with:
  `ssh-keygen -t rsa -f ssh_host_key -N ''`

## FTP fails to start
- Confirm the configured port is available.
- Check firewall rules for passive ports if configured.

## No files appear in list responses
- Verify the configured media paths point to the correct directories.
- Check filesystem permissions for the server user.
- Use the CLI `list` command to confirm the path resolution.

## Thumbnails or metadata missing
- Metadata is lazy-loaded on large folders.
- Use `refresh` in the CLI to clear caches.
- Confirm `thumbnail_size` and cache path permissions.

## SMB/NFS not working
- SMB/NFS require system services (Samba or NFS server).
- MediaServer only generates config files; it does not start services.
- Confirm firewall ports for SMB/NFS are open.

## React UI not showing
- Ensure `frontend` has been built (`npm run build`) so `web/dist` exists.
- Rebuild the Go binary after building the frontend so assets are embedded.

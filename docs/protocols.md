# Protocols

MediaServer exposes the same media libraries over multiple protocols.

## Web UI and HTTP
- HTTP server runs on `server_port` (default 8080).
- Web UI is served from `/`.
- Media files are served from `/files/<location>/`.
- API is under `/api/`.

## WebDAV
- WebDAV endpoint: `/webdav/`
- WebDAV always requires authentication.
- Use Basic Auth or a session token in `Authorization`.

Example:
```
http://<host>:<port>/webdav/
```

## FTP
- Controlled by `enable_ftp` and `ftp_port`.
- FTP server starts when enabled and logs to stdout.

## SFTP
- Controlled by `enable_sftp` and `sftp_port`.
- Requires an SSH host key at `ssh_host_key`.
- If the key is missing, generate it:

```bash
ssh-keygen -t rsa -f ssh_host_key -N ''
```

## SMB (Samba)
- Controlled by `enable_smb`.
- MediaServer can generate a Samba config, but it does not start Samba automatically.
- The generated config lives under `./samba/` when `SetupSMBServer` is called.

## NFS
- Controlled by `enable_nfs`.
- MediaServer can generate an exports file, but it does not start NFS automatically.
- The exports file is created under `./nfs/` when `SetupNFSServer` is called.

## Notes
- SMB and NFS require system services and firewall configuration.
- Access rules still apply when the server enforces auth and master rules.

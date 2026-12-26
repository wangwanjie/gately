# File and Ops Tools

## WebDAV

Configure it on the "WebDAV" tab of the sidebar page "File Services → File Sharing".

| Field | Default | Description |
| --- | --- | --- |
| `enable` | Off | Enable the service; at least one user is required when enabled |
| `listenIp` | Empty | Listen address; leave empty to listen on all addresses |
| `port` | 18800 | Listen port |
| `tls` | Off | Enable HTTPS; the certificate is provided per SNI by the [SSL Certificates](/en/docs/modules/ssl) module |
| `mdns` | Off | Announce this service on the local network (`_webdav._tcp`, or `_webdavs._tcp` with HTTPS); see [LAN discovery](#discovery) |
| `mdnsName` | Empty | Name shown in the announcement; empty for "hostname (Gately)". At most 63 bytes, no dots |
| `users` | None | Multiple users. Each has `name`, `password`, `root` (an absolute directory path) and `readOnly`, or uses `mounts` to mount several directories |
| `sharedUsers` | Off | Allow [shared users](#shared-users) to sign in to this service |

Each user can map to one directory, or mount several directories:

- **Single directory**: set `root` and `readOnly`. After login, the root is that directory.
- **Multiple directories**: click "Mount multiple directories" in the UI, or fill in several entries in `mounts`. Each entry has `name` (display name, cannot contain `/`, unique within one user), `path` (an absolute path) and `readOnly`. After login, the root lists the directories by name. The root itself is not writable, and files cannot be moved between different directories.
- Directories (`root` and the `path` of `mounts`) cannot be Gately's configuration directory or a directory inside it: the configuration directory holds the sign-in keys, and a file service user who can read it can become an administrator. Such directories saved before the upgrade no longer serve any content while other directories and users keep working, and the run log asks you to change them. A directory that contains the configuration directory (for example sharing the whole `/vol1` volume with Gately's data directory inside it) works as usual and the configuration directory is hidden automatically: it is not listed, cannot be reached by path, through `..`, symbolic links or a different letter case, files cannot be renamed, moved or copied into or out of it, and the directories above it cannot be renamed or deleted. The same applies to [shared users](#shared-users), local directories of storage mounts and directories of static sites in Web Services. File Browser reads directories directly as an external program and cannot hide the configuration directory, so its shared directories are refused whenever they overlap it, including when they contain it.
- **Remark**: `remark` notes what the account is for (for example "Living room TV" or "Phone backup"), up to 200 characters, shown only in the admin interface; [shared users](#shared-users) have it too.
- **Enable and disable**: every user (including [shared users](#shared-users)) has an enable switch; field `disabled` set to `true` means disabled, and older configurations without the field are enabled. A disabled user keeps all its settings but cannot sign in even with the right password; a disabled local user still holds its username, so a shared user with the same name cannot sign in to that service either. Existing connections are dropped when the service restarts after the change (for shared users WebDAV refuses from the next request). Disabled users still count as added users, so the service stays enabled when all users are disabled.
- **Pick a directory from storage mounts**: the disk button at the right of a directory field lists the local directories among the enabled storage mounts; picking one fills in the path (with multiple directories an empty name is filled with the mount name). File Browser shared directories can be picked the same way. Remote WebDAV and SMB mounts are not local directories and are not listed.

**Login throttling**: WebDAV, FTP and SMB limit wrong passwords per source address. After 10 failures within 15 minutes, every login from that source is refused until the window ends (WebDAV returns `429`, FTP and SMB return a login failure, and SMB also writes "too many failed logins, refused" to the run log), even with the correct password. A successful login does not reset the count, and IPv6 sources are counted per /64. When WebDAV sits behind a local reverse proxy such as the Gately web service, the visitor address passed by the proxy is used. The failure count is kept by the module, so restarting a service after changing its settings or the shared users does not reset it. Each failed sign-in (including refused ones) also publishes a `fileauth.failed` event; in [Intrusion Prevention](/en/docs/modules/guard) the "File service sign-in failures" template can ban sources by count, and the event is listed in the [Notification Center](/en/docs/modules/notify).

**Connection timeouts**: an idle keep-alive connection is closed after 2 minutes and the client reconnects on its next request; an upload is dropped when no request body data arrives for 2 minutes. Steady slow uploads and long transfers are not affected.

**Symbolic links**: the share directory is accessed through os.Root. A symbolic link inside the directory that points outside it cannot be followed, so reading, writing, listing, renaming, copying and moving never leave the share directory and the access is refused; links that point inside the share work as usual.

## FTP

Configure it on the "FTP" tab of "File Services → File Sharing". FTP and FTPS are supported.

| Field | Default | Description |
| --- | --- | --- |
| `enable` | Off | Enable the service; at least one user is required when enabled |
| `listenIp` | Empty | Listen address; leave empty to listen on all addresses |
| `port` | 2121 | Listen port |
| `passiveStart` / `passiveEnd` | 0 | Passive-mode data port range. When both are 0 the system assigns ports randomly; when set, 1 ≤ start ≤ end ≤ 65535 must hold, and the range must be allowed in the firewall and port mappings |
| `publicHost` | Empty | IP advertised externally in passive mode. Behind NAT, enter the public or forwarded IP. Only IP addresses are supported; leave empty to use the connection address automatically |
| `tlsMode` | 0 | 0 allows both plain text and FTPS, 1 requires explicit FTPS (`AUTH TLS`), 2 is implicit FTPS (encrypted from connect). When non-zero, the certificate is provided per SNI by the [SSL Certificates](/en/docs/modules/ssl) module |
| `mdns` | Off | Announce this service on the local network (`_ftp._tcp`); see [LAN discovery](#discovery). Implicit FTPS has no discovery type and is not announced |
| `mdnsName` | Empty | Name shown in the announcement; empty for "hostname (Gately)". At most 63 bytes, no dots |
| `idleTimeout` | 900 | Seconds of idle time before a connection is closed |
| `connectionTimeout` | 30 | Timeout in seconds for establishing a data connection |
| `disableActiveMode` | Off | Use passive mode only, which suits NAT environments better |
| `users` | None | Multiple users, with the same fields as WebDAV: `name`, `password`, `root`, `readOnly` or `mounts`; user names must be unique |
| `sharedUsers` | Off | Allow [shared users](#shared-users) to sign in to this service |

**Symbolic links and ownership**: the user directory is also accessed through os.Root, so a symbolic link pointing outside it cannot be followed (links inside the directory work as usual); `SITE CHOWN` is always refused.

## SMB

Configure it on the "SMB" tab of "File Services → File Sharing" to share local directories with Windows Explorer, the macOS Finder, Linux and SMB clients on phones and TVs. The protocol implementation is built into Gately (based on [gosamba](https://github.com/ahmetozer/gosamba)) and supports SMB 2.0.2 to 3.1.1, NTLMv2 authentication and signing, with optional mandatory SMB 3 encryption; SMB 1 is not supported. Available on Linux and macOS only.

| Field | Default | Description |
| --- | --- | --- |
| `enable` | Off | Enable the service; at least one user is required when enabled |
| `listenIp` | Empty | Listen address; leave empty to listen on all addresses |
| `port` | 445 | Listen port. Windows only connects to 445; when the Samba that ships with a NAS such as fnOS or Synology already uses 445, choose another port, which macOS, Linux and most media players can put in the address |
| `requireEncryption` | Off | Require SMB 3 encryption on every connection; older devices and some TVs that only speak SMB 2 will not be able to connect |
| `mdns` | Off | Announce this service on the local network (`_smb._tcp`) so it shows up under Network in the macOS Finder; see [LAN discovery](#discovery) |
| `mdnsName` | Empty | Name shown in the announcement; empty for "hostname (Gately)". At most 63 bytes, no dots |
| `users` | None | Multiple users with the same fields as WebDAV: `name`, `password`, `root`, `readOnly` or `mounts`; user names are case-insensitive and must be unique |
| `sharedUsers` | Off | Allow [shared users](#shared-users) to sign in to this service |

Shares belong to users, and a signed-in user only sees and connects to their own shares:

- **Single directory**: the share is named after the user, for example `\\192.168.1.2\alice` for the user `alice`.
- **Multiple directories**: each directory is a share whose `name` is the share name (case-insensitive and unique per user), and each can be read-only. Different users can have shares with the same name, each pointing at their own directory.

User and share names cannot contain `" / \ [ ] : ; | = , + * ? < >` and cannot start or end with `.`. NTLM authentication needs the plain password, so users whose password is stored as a bcrypt hash must set it again. Files are read and written as the Gately process.

**Limits before sign-in**: connections that have not signed in are restricted so empty connections and malicious requests cannot hold resources. A connection is closed when no next request arrives within 30 seconds (including a connection that never sends a negotiate request) or when it is still not signed in 60 seconds after connecting. A single request before sign-in may not exceed 128 KiB, otherwise the connection is closed. At most 256 connections in total and 32 per source (IPv6 counted per /64) may be unsigned at once; further new connections are closed immediately, and refusals are logged at most once every 30 seconds in the run log. The limits are lifted once the client has signed in, so large transfers are not affected.

"Connection addresses" at the bottom of the page lists the address of every share from the saved settings:

- Windows: enter `\\host\share` in the Explorer address bar, or run `net use Z: \\host\share /user:username`
- macOS: in the Finder choose Go → Connect to Server and enter `smb://host:port/share` (the port can be left out for 445)
- Linux: `mount -t cifs //host/share /mnt -o username=username,port=port`

To troubleshoot clients that cannot connect or fail to authenticate, set the environment variable `GATELY_SMB_DEBUG=1` and restart Gately; protocol debug logs are written to the runtime log. Remove the variable when done.

## LAN discovery {#discovery}

WebDAV, FTP and SMB can each turn on "LAN discovery", which announces the service on the local network over mDNS (Bonjour / DNS-SD) so supporting clients can see and open it without typing an address:

- **SMB**: Network in the macOS Finder sidebar, Linux file managers (such as Other Locations in Nautilus), and most SMB clients on Android and TVs. Network in Windows Explorer uses a different discovery protocol and does not see mDNS announcements.
- **WebDAV / FTP**: Linux file managers (Other Locations in Nautilus and other GVfs-based file managers) and apps that support Bonjour (such as some Android file managers and players). The macOS Finder and Windows do not show these two service types.

The discovery name defaults to "hostname (Gately)" to tell it apart from the NAS's own services of the same kind, and can be changed to any name under "Discovery name"; services of the same type with the same name get a " (2)" style suffix. With an empty listen address, the announcement carries this machine's IPv4 addresses on the interface the query arrived on (never addresses of Docker bridges or other interfaces); with a specific address it carries that address, and with a loopback address nothing is announced. Links in a [navigation panel](/en/docs/modules/web#nav-panel) can also be announced with "Announce on the local network".

All announcements share one responder, which shares port 5353 with the system's avahi or mDNSResponder and only answers queries from the machine's own subnets. Docker deployments need host networking; announcements from a bridge network do not reach the LAN.

## Shared users {#shared-users}

WebDAV, FTP and SMB share one list of "shared users" with the same fields as each service's local users (name, password, `root` and `readOnly`, or `mounts`), stored in `fileusers.json` in the configuration directory. They are managed on the "Shared users" tab of the sidebar page "File Services → File Sharing", and saving applies to all three services; the local users of each service are unchanged. The top of the page shows whether each service allows shared users and lists shared users that have the same name as a local user or cannot be used by SMB.

- Each service decides on its own whether to accept shared users: turn on "Allow shared users" in the "Shared users" card of each service's tab (field `sharedUsers`) and save, and shared users can sign in to that service; the card also lists the saved shared users with their remark, enabled state, access paths and read-only/read-write permission, and "Manage shared users" opens the "Shared users" tab;
- When a local user has the same name, only the local user is checked (case-insensitive for SMB);
- Shared user names must be unique regardless of case and cannot contain a colon;
- Changes to shared users take effect at once: WebDAV checks the new settings on the next request; when only passwords changed, FTP and SMB keep running and drop only the connections of the users whose password changed (those clients reconnect with the new password, other users are unaffected); adding or removing users or changing directories or read-only settings restarts FTP and SMB, and connected clients need to reconnect;
- With the switch on and at least one shared user, the service can be enabled without any local user;
- A service enabled with shared users only must still have a shared user that can sign in after a change (for SMB, one usable by SMB), otherwise the change is rejected;
- If `fileusers.json` is broken by hand (for example an empty password or a directory that is not an absolute path), no shared user can sign in and the page shows a warning; fix it and save to restore them;
- SMB only accepts plain passwords, and user and share names must follow SMB's character rules; shared users that do not are reported on the "Shared users" tab, the "SMB" tab and in the runtime log and skipped, while WebDAV and FTP can still use them.

The API is `GET` / `PUT /api/fileusers`, which needs the `fileusers:read` / `fileusers:write` permission for API tokens; `services` in the response shows how each service uses them. The former `GET` / `PUT /api/<service>/shared-users` of each service are deprecated but still work and read and write the same list: reading uses the read permission of that service, and a change needs `webdav:write`, `ftp:write` and `smb:write` together.

**Self-service password change**: turn on Self-service password change on the "Shared users" tab of the File Sharing page and save, and shared users can change their own password at `https://site-domain/__gately_auth/password` on any web service site with web authentication by entering the username, current password and new password (8–128 characters). WebDAV, FTP and SMB use the new password right away (FTP and SMB do not restart, they only drop that user's signed-in connections, and the client reconnects with the new password). Plaintext passwords stay plaintext and bcrypt hashes stay hashed; a wrong current password counts toward the same rate limit and automatic ban as web logins. The switch is stored as `selfService` in `fileusers.json`, with the same field name in the API. For web login shared users, see [self-service password change in the web service](/en/docs/modules/web#self-service-password).

## File Browser {#filebrowser}

Configured under "File Browser" in the "File Services" group. Gately hosts [FileBrowser Quantum](https://github.com/gtsteffaniak/filebrowser), a web file manager that previews images, videos and documents, uploads and downloads files, creates share links and has its own users and permissions. The original filebrowser/filebrowser was archived in 2026 and no longer receives security fixes, so Gately hosts the maintained Quantum fork.

The program is not bundled with Gately. The "online install" card at the bottom of the page downloads FileBrowser Quantum from GitHub into `bin/filebrowser` under the config directory and supports updating, installing a specific version, a separate download proxy, rollback and uninstall; enabled instances restart after an update or rollback. See [Online install, update and rollback](/en/docs/modules/tunnels#install). "Restore defaults" in the page header deletes all instances and their data; see [Restore defaults](/en/docs/modules/tunnels#reset). You can also place the program yourself and enter its path. The program is looked up in this order: the path you entered, `bin/` under the config directory, then `PATH`; the page warns when the program found is not Quantum (for example the original one in `PATH`).

Each instance is a separate File Browser process:

| Field | Default | Description |
| --- | --- | --- |
| `listenIp` | empty | Listen address; empty listens on all IPv4 addresses. Use `127.0.0.1` when it is only reached through a Web Service reverse proxy |
| `port` | 8080 | Listen port |
| `baseUrl` | `/` | Base path; when reverse proxying by path in the Web Service (for example `/files`), enter the same path |
| `accessUrls` | Empty | Access URLs, several allowed, such as `https://files.example.com/` reverse proxied by the Web service; shown on the instance card. When empty, the URL is guessed from the listen address and port. The scheme, host and port of the first URL are written to File Browser's `http.externalUrl`, which share links use |
| `sources` | none | Shared directories, each with `path` (absolute), `name` (display name, defaults to the directory name) and `readOnly`; new users can access all of them by default; they cannot overlap Gately's configuration directory (be it, lie inside it or contain it), because File Browser reads the directories directly and cannot hide the configuration directory |
| `authMethod` | `password` | Sign-in method: `password` for username and password, `proxy` to trust the username header from a reverse proxy, `noauth` for no sign-in |
| `proxyHeader` | `Remote-User` | Header that carries the username for `proxy`; missing users are created automatically |
| `adminUser` | `admin` | Admin username |
| `adminPassword` | none | Admin password, at least 8 characters, required for `password` |
| `trustProxyHeaders` | off | Trust `X-Forwarded-*` and `X-Real-IP`; turn on behind a reverse proxy |
| `disableWebDav` | off | Turn off the WebDAV interface built into File Browser |
| `locale` | empty | Default interface language for new users, such as `en` or `zh-cn`; empty means English |
| `tokenHours` | 2 | Session lifetime in hours |

- The admin password is synced to File Browser on every start, so the value in Gately wins; other users, share links and personal settings are managed in File Browser and stored in the instance's own database.
- The config file, database and cache live in `filebrowser/<instance key>/` under the config directory, with the config file at 0600; the admin password reaches the process through an environment variable and is never written to a file. Deleting an instance deletes this directory, and the files in the shared directories stay as they are.
- An instance whose shared directory does not exist does not start, and its card shows why.
- For access from outside, add a reverse proxy site in the [Web Service](/en/docs/modules/web) pointing to `http://127.0.0.1:port`, protect it with HTTPS and access control, and turn on "Trust proxy headers". The `proxy` method needs the Web Service forward auth to put the username into the header, and the File Browser port must stay closed to the outside, otherwise the header can be forged to sign in.
- Files are read and written as the Gately process.
- **Extra config**: **Extra config** in the edit dialog accepts parameters the form lacks, in the YAML format of the FileBrowser Quantum `config.yaml`. On save it is merged layer by layer into the generated config, and a parameter with the same name takes the value from the extra config, for example to change the site name, open registration or turn on OIDC login:

  ```yaml
  frontend:
    name: Home files
  auth:
    methods:
      password:
        signup: true
  ```

  The parameters behind the fields above, the database, cache directory, logs, and the shared directory `server.sources` (Gately checks that the shared directory does not overlap the config directory) cannot be written here; save lists the conflicting parameter names. The available parameters are in the [FileBrowser Quantum configuration docs](https://filebrowserquantum.com/en/docs/configuration/). Extra config may contain secrets (such as the OIDC `clientSecret`); read-only accounts and read-only tokens cannot see its content.

## Storage Mounts

Add mounts under "Storage Mounts" in the "File Services" group, and manage files online on the page.

| Field | Description |
| --- | --- |
| `name`, `remark`, `enable` | Name, remark and enable switch |
| `type` | `local` (local directory), `webdav` (remote WebDAV) or `smb` (SMB share) |
| `path` | Local directory, must be an existing absolute path (used by `local`); it cannot be Gately's configuration directory or a directory inside it; a directory containing it (such as a whole data volume) can be used and the configuration directory is hidden automatically |
| `url`, `username`, `password` | Remote address and account; the password is masked in the UI (used by `webdav` and `smb`). A WebDAV address starts with `http://` or `https://`; an SMB address looks like `smb://host[:port]/share[/subdir]`, SMB2/3 is supported and an empty username connects as guest |
| `skipVerify` | Skip HTTPS certificate verification (used by `webdav`) |
| `domain` | Domain or workgroup for SMB authentication, usually empty (used by `smb`) |
| `readOnly` | Mount read-only; the file manager rejects every write operation |

The online file manager supports browsing directories, downloading files, streaming uploads (the whole file is not loaded into memory), creating directories, renaming and deleting. A mount can serve as the target location of a backup task: backup files are written to the specified directory in the mount, and old files are pruned according to the retention policy.

Before deleting or disabling a mount, the confirmation dialog lists the affected objects: the backup destinations that use it and the "Write to a storage mount" certificate deployments; for the local directory type it also lists the WebDAV, FTP and SMB users and shares, File Browser shared directories, static site roots and certificate local-directory deployments whose directory overlaps it (marked as matched by directory), and explains the impact. Read-only accounts can view this through the API `GET /api/system/refs/storage/<mount key>`.

## rclone Mounts {#rclone}

Configured under "rclone Mounts" in the "File Services" group. Gately hosts [rclone](https://rclone.org) and mounts a remote WebDAV drive as a local disk (a drive letter on Windows) or directory. Once mounted, local programs, Gately's WebDAV, FTP, SMB and File Browser, and [Storage Mounts](#storage-mounts) can use the drive like a local directory. For example, mount OpenList, Nextcloud or another WebDAV service at `/mnt/cloud` and share it over SMB to the LAN.

The program is not bundled with Gately. The "online install" card at the bottom of the page downloads the official rclone release from GitHub into `bin/rclone` under the config directory and verifies its SHA-256. It supports updating, installing a specific version, a separate download proxy, rollback and uninstall; enabled mount points remount automatically after an update or rollback. See [Online install, update and rollback](/en/docs/modules/tunnels#install). "Restore defaults" in the page header unmounts and deletes all mount points and their caches; see [Restore defaults](/en/docs/modules/tunnels#reset). You can also place the program yourself and enter its path. The program is looked up in this order: the path you entered, `bin/` under the config directory, then `PATH`. Official packages exist for Linux (amd64, arm64, armv5 to v7, mips, mipsle), Windows (amd64), macOS (Intel, Apple silicon) and FreeBSD (amd64); there is no official riscv64 package, so install rclone yourself and enter its path.

**System dependencies**: the top of the page checks what the current system is missing and shows installation hints.

| System | Mount method | What to install |
| --- | --- | --- |
| Linux (including fnOS, Synology and other NAS) | FUSE | The `/dev/fuse` device and `fusermount3` (or `fusermount`). Debian, Ubuntu: `apt install fuse3`; usually already present |
| OpenWrt | FUSE | `kmod-fuse` and `fuse3-utils`: `opkg install kmod-fuse fuse3-utils` (from OpenWrt 25.12 use `apk add kmod-fuse fuse3-utils`) |
| Docker | FUSE | The official Gately image already contains `fusermount3`; the container needs `--device /dev/fuse --cap-add SYS_ADMIN --security-opt apparmor:unconfined`, and the mount point directory must be mounted into the container with `:rshared` so the host and other containers can see the mounted content (see the example below); this directory is itself a mount point inside the container, so turn on “Allow non-empty directory” in the advanced options |
| macOS | NFS (default) or FUSE | Uses rclone's NFS method (`nfsmount`) by default and needs no driver; when macFUSE or FUSE-T is installed it switches to FUSE automatically. "Mount mode" can also be set manually |
| Windows | WinFsp | Install [WinFsp](https://winfsp.dev); the mount point can be a drive letter (such as `X:`, or `*` to assign one automatically) or a directory that does not exist; a drive letter is only visible in the logon session that started Gately, so when Gately runs as a Windows service Explorer does not show it; use a directory that does not exist yet as the mount point instead |
| FreeBSD | FUSE | Load the `fuse` kernel module (`kldload fuse`) and install `fusermount` |

Docker Compose example (mounts the drive at `/mnt/cloud` on the host):

```yaml
services:
  gately:
    image: ghcr.io/wangwanjie/gately:latest
    network_mode: host
    stop_grace_period: 40s
    devices:
      - /dev/fuse:/dev/fuse
    cap_add:
      - SYS_ADMIN
    security_opt:
      - apparmor:unconfined
    volumes:
      - ./gately-data:/etc/gately
      - /mnt/cloud:/mnt/cloud:rshared
```

Each mount point is an independent rclone process:

| Field | Default | Description |
| --- | --- | --- |
| `name`, `remark`, `group`, `enable` | none | Name, remark, group and enable switch; the drive is mounted when enabled and unmounted when disabled or deleted; changing only the name, remark or group does not remount |
| `url` | none | WebDAV address starting with `http://` or `https://`; it cannot contain credentials, a query string or an anchor |
| `username`, `password` | empty | Account and password; leave empty for anonymous access. The password is masked in the UI; use "Show" to see the plain text |
| `vendor` | empty | WebDAV server type: `nextcloud`, `owncloud`, `sharepoint`, `sharepoint-ntlm`, `fastmail`, `rclone`; leave empty for generic WebDAV |
| `skipVerify` | off | Skip HTTPS certificate verification, for self-signed certificates |
| `rootPath` | empty | Mount only a subdirectory of the remote; leave empty to mount the root |
| `mountPoint` | none | Mount point. An absolute path on Linux and macOS, created automatically when missing; an existing directory must be empty (unless "Allow non-empty directory" is on). A drive letter or a directory that does not exist on Windows. It cannot be the root directory or overlap Gately's config directory, and enabled mount points cannot be identical or nested in each other; it cannot be inside system directories such as `/etc`, `/usr`, `/boot`, `/proc` or `/var/spool`, or inside any `.ssh` directory, and cannot overlap the cache root; the file system name shown by `df` and `mount` follows the mount point name, with characters that FUSE options do not allow replaced |
| `mountMode` | `auto` | `auto` picks by system, `fuse` uses FUSE / WinFsp, `nfs` uses NFS (not supported on Windows) |
| `readOnly` | off | Mount read-only |
| `preset` | `standard` | Parameter preset, see the table below |
| `options` | empty | Advanced parameters; empty items follow the preset: `vfsCacheMode` (`off`, `minimal`, `writes`, `full`), `vfsCacheMaxSize`, `vfsCacheMaxAge`, `dirCacheTime`, `readAhead`, `bufferSize`, `readChunkSize`, `attrTimeout`, `uid`, `gid`, `umask`, `allowOther`, `allowNonEmpty`, `noModTime`, `volName` (Windows, macOS), `networkMode` (Windows) |
| `extraArgs` | empty | Appended to the rclone command line as is, with quotes and backslash escapes supported; options managed by Gately or unsafe, such as `--rc`, `--config`, `--daemon`, `--password-command` and `--cache-dir`, are rejected; options that open network services, read or write arbitrary files or write credentials to the log, such as `--addr`, `--metrics-addr`, `--cpuprofile`, `--temp-dir`, `--ca-cert` and `--dump`, are rejected as well |

| Preset | Use case | Parameters |
| --- | --- | --- |
| `standard` | Everyday documents and most WebDAV services | `vfsCacheMode=writes`, `dirCacheTime=5m` |
| `media` | Playing video and music | `vfsCacheMode=full`, `vfsCacheMaxSize=10G`, `vfsCacheMaxAge=12h`, `dirCacheTime=30m`, `readAhead=128M`, `bufferSize=32M` |
| `lowmem` | Routers and other devices with little memory and flash | `vfsCacheMode=minimal`, `dirCacheTime=5m`, `bufferSize=4M`, `readChunkSize=8M` |
| `custom` | Fill in everything yourself | No preset values are used; items left empty use rclone defaults |

- The account, password and certificate switch reach rclone through environment variables and do not appear on the command line. The password is passed in rclone's obscured format, and the config file rclone uses is an empty file, so an existing `rclone.conf` on the machine is never read.
- When rclone exits unexpectedly Gately restarts it, first cleaning up any leftover dead mount (`Transport endpoint is not connected` on Linux). Mounts are unmounted when Gately exits and when a mount point is disabled or deleted. Gately only unmounts rclone's own mounts and leaves other file systems alone. The card shows "Mounted", "Disconnected" or the error reason.
- The cache is stored under `rclone/<mount point key>/cache` in the config directory by default. The `media` preset and the `full` cache mode use a lot of space; on devices with very little flash, such as routers, enter an absolute path on an external disk in "Cache root directory" on the page. The rclone category under "Storage usage" in settings counts this space. Deleting a mount point deletes its cache too. The cache root cannot be inside a system directory, the Gately configuration directory or any mount point.
- In the `writes` and `full` cache modes, files written to the drive go to the local cache first and upload after about 5 seconds by default. On disable, restart or exit, rclone unmounts first and then finishes uploading what is pending in the cache; Gately waits at most 30 seconds before forcing it to stop, so do not disable a mount point in the middle of a large upload. Use the `off` cache mode when writes must reach the drive immediately. On Windows rclone is terminated right away when a mount is disabled or Gately exits, without waiting for uploads; Docker kills the process 10 seconds after stopping a container by default, so set `stop_grace_period: 40s` in Compose (`docker stop -t 40`) when using write caching, otherwise content still in the cache is uploaded only after the next mount.
- WebDAV storage with "Mount to system" enabled in Lucky creates a matching rclone mount point when `lucky_storagemanagement.lkcf` is imported (disabled by default, so you can enable it after confirming dependencies; if you choose to keep the enabled state during import, it follows the state in Lucky). See [Migrating from Lucky](/en/docs/guide/migration).
- Before deleting or disabling a mount point, the confirmation dialog lists the objects whose directory overlaps the mount point: WebDAV, FTP and SMB users and shares, File Browser shared directories, static site roots, certificate local-directory deployments and storage mounts of the local directory type, and explains the impact; the API is `GET /api/system/refs/rclone/<mount point key>`.
- An API token with write permission can mount a drive at any directory on the server and run rclone command-line arguments, which equals write access to files and commands. Grant it only to fully trusted scripts.

## Wake-on-LAN

Manage devices under "Wake-on-LAN", and send magic packets to them (6 bytes of `0xFF` followed by the MAC repeated 16 times).

| Field | Default | Description |
| --- | --- | --- |
| `name` | None | Device name, required |
| `macs` | None | MAC addresses, one per line, at least one; you can enter several for one device |
| `broadcastIps` | Empty | IPv4 broadcast addresses. When empty, packets are sent to `255.255.255.255` and the broadcast address of each enabled network interface |
| `port` | 9 | Target UDP port |
| `repeat` | 3 | Number of times each MAC is sent, up to 20 |
| `checkAddr` | Empty | Online check address in the form `host:port`, for example `192.168.1.10:3389`; leave empty to skip the check |
| `shutdownMode` | Empty | Remote shutdown method: `agent` (agent on the device), `ssh` (SSH command) or `http` (HTTP request); leave empty to disable shutdown |
| `shutdownConn` | Empty | [Web Terminal](/en/docs/modules/terminal) SSH connection used by the `ssh` method |
| `shutdownCommand` | None | Shutdown command of the `ssh` method, single line, such as `shutdown -h now` or `shutdown /s /t 0` |
| `agentToken` | Generated automatically | Agent token of the `agent` method, masked in the API |
| `shutdownHttp` | Empty | Request of the `http` method: `method`, `url`, `headers`, `body`, `insecure` |
| `bemfaTopic` | Empty | Bemfa topic; leave empty to skip voice control; must not repeat across devices |
| `remark` | Empty | Remark |

Click Wake in the device list to send the magic packet, and the page shows whether the device is online according to `checkAddr`.

### Remote shutdown

Choose a method under *Remote shutdown* on the device, and the device card gets a shutdown button; the API is `POST /api/wol/devices/{key}/shutdown`. The request body can be omitted, or use `{"action": "reboot"}` or `{"action": "sleep"}` to reboot or put the device to sleep (the agent method only). Only one action runs at a time per device, for at most 30 seconds; after a successful shutdown or sleep, the Bemfa switch state is written as off.

| Method | Suitable for | Supported actions |
| --- | --- | --- |
| Agent | Windows, Linux, macOS and OpenWrt; the device does not need to open a port or enable SSH | Shut down, reboot, sleep |
| SSH command | Hosts with an SSH service enabled and already saved in Web Terminal | Shut down |
| HTTP request | Services that offer an HTTP interface, such as Home Assistant, smart plugs, or a shutdown tool already on the device | Shut down |

#### Agent {#agent}

An agent script runs on the controlled device. It connects to Gately on its own, long-polls for instructions, and on receiving one performs the shutdown, reboot or sleep locally. The agent only accepts these three fixed actions, so Gately cannot make it run any other command; the device does not need to open any port, and Gately does not store the device's login credentials.

1. Set the device's shutdown method to *Agent* and save; Gately generates a token for the device and opens the install instructions (open them again later from *Agent* on the device card);
2. Make sure *Gately address* is an admin address the device can reach (by default the address currently in the browser; when accessing through the fnOS unified gateway, change it to the direct address), and turn on *Skip certificate verification* if Gately uses a self-signed certificate;
3. Select the device's operating system, copy the install command and run it on the device:

| System | Where to run | Installed as | Log |
| --- | --- | --- | --- |
| Windows | PowerShell run as administrator | A boot-time scheduled task "Gately Agent" under the SYSTEM account | `C:\ProgramData\GatelyAgent\agent.log` |
| Linux | Terminal (needs sudo, and curl or wget) | systemd or OpenRC service `gately-agent` | `journalctl -u gately-agent` or `/var/log/gately-agent.log` |
| macOS | Terminal (needs the administrator password) | launchd daemon `cn.gately.agent` | `/var/log/gately-agent.log` |
| OpenWrt | SSH (root), with curl or the system's own wget | procd service `gately-agent`, configuration kept across system upgrades | `logread -e gately-agent` |

The install command downloads the script from Gately (it can also be downloaded directly from the install instructions) and first checks its SHA-256 (`sha256sum` on Linux and OpenWrt, `shasum -a 256` on macOS, `Get-FileHash` on Windows); if it does not match the checksum Gately provides, it prints `gately-agent: checksum mismatch` and stops, otherwise it installs that verified script itself. The token is passed in the request body and an environment variable, never in the URL or on any process's command line: curl and wget read it from a temporary file created with `mktemp`, and sudo passes the environment variables with `--preserve-env`. So even when the script is downloaded over plain HTTP or with *Skip certificate verification*, a tampered script is never run; the token, however, still travels in clear text, so an HTTPS address is recommended. Once the agent connects, the device card shows online, along with the hostname, system and source address the agent reports; devices using the agent method do not need a check address.

- The token is equivalent to the device's power switch. The configuration file is readable only by root (on Windows, SYSTEM and administrators). One token works for one device only: if another machine connects with the same token it is rejected and a message appears in the log;
- An instruction is valid for 10 seconds after it is issued: the agent confirms first, and runs it only after Gately replies. When the agent is offline an error is returned right away, and the instruction is not queued until the next time it comes online;
- After you *Regenerate* the token or switch the shutdown method to another one, the old agent is disconnected immediately and must be reinstalled with the new command;
- The agent polls every 25 seconds, and after a disconnect retries at intervals from 5 seconds up to 60 seconds;
- Install location: `/usr/local/bin/gately-agent` on Linux, `/Library/Gately/gately-agent` on macOS (Homebrew often hands `/usr/local/bin` to a regular user) and `/usr/bin/gately-agent` on OpenWrt; the install directory must be owned by root and not writable by other users, otherwise the installation is refused. On Windows it is `C:\ProgramData\GatelyAgent`, whose permissions are replaced as a whole so that only SYSTEM and administrators can access it; if the directory already exists but is a link (junction or symbolic link) or is not owned by SYSTEM or administrators, the installation is refused and asks you to check it and delete the directory;
- Uninstall: copy the uninstall command from the install instructions. On Windows it is `powershell -ExecutionPolicy Bypass -File "$env:ProgramData\GatelyAgent\gately-agent.ps1" uninstall`, on Linux `sudo sh /usr/local/bin/gately-agent uninstall`, on macOS `sudo sh /Library/Gately/gately-agent uninstall`, and on OpenWrt `sh /usr/bin/gately-agent uninstall`;
- Sleep: Windows suspends to memory (a machine with sleep turned off fails, and the log says so), Linux uses `systemctl suspend`, macOS uses `pmset sleepnow`; to wake a sleeping device with Wake-on-LAN, allow wake-on-LAN in the network adapter or the system.

The agent endpoints live under `/api/wol/public/agent/`. They need no login and only accept the device token; when a security entry is set, requests carrying a valid token can still reach them, and "Local network only" and the ban list still apply. The admin endpoint `GET /api/wol/agent-scripts` returns the SHA-256 of each agent script, keyed by file name.

#### SSH command

Choose an SSH connection from Web Terminal and enter a shutdown command:

- The connection must have been opened once in Web Terminal so its host key is recorded; Gately never trusts unknown hosts unattended;
- Each shutdown opens a new SSH connection and closes it afterwards, so a stale connection from before the device rebooted is never reused;
- Shutting down often drops the SSH connection before an exit code is returned; this counts as the shutdown having started;
- The form offers common commands for Linux (`shutdown -h now`), Windows (`shutdown /s /t 0`) and macOS (`sudo -n shutdown -h now`). Windows needs the OpenSSH server enabled; on Linux, non-root users can use `sudo -n shutdown -h now` with passwordless sudo for that command.

#### HTTP request

Enter the request URL (`http://` or `https://`), method, headers and body; a 2xx response status counts as success, and the response content is shown in the result. With the method set to *Auto*, a request with a body uses `POST` and otherwise `GET`; a body starting with `{` or `[` without a specified `Content-Type` is sent as JSON. Put credentials (such as `Authorization: Bearer …`) in the headers; read-only accounts see the values masked, and the address in logs contains no query parameters. When the target uses a self-signed certificate, turn on *Skip certificate verification*.

API tokens need `webterminal:write` in addition to `wol:write` to create, edit or copy devices or trigger a shutdown (the SSH method can set or run commands over an SSH connection); listing the available SSH connections needs `wol:read` and `webterminal:read`; viewing the agent token (`GET /api/wol/devices/{key}/secrets`) and regenerating it (`POST /api/wol/devices/{key}/agent-token`) need `wol:write`.

### Bemfa voice control {#bemfa}

With [Bemfa](https://cloud.bemfa.com) connected, voice assistants such as Xiao AI, Xiaodu and Google Assistant can turn devices on and off:

1. In the Bemfa console, create a topic under MQTT device cloud whose name ends with `001` (socket) or `006` (switch), for example `pc001`;
2. Enter the same topic on the device, then enter the user private key from the console under *Wake-on-LAN → Bemfa* and enable it;
3. Link your Bemfa account in Mi Home (Xiao AI), Xiaodu or Google Home and sync devices.

"Turn on" then wakes the device and "turn off" shuts it down (remote shutdown must be set up); after a successful action the state is written back to Bemfa. Gately connects to `bemfa.com:9503` with MQTT 3.1.1 over TLS and verifies the certificate; the private key is the client ID, used only on this encrypted connection and masked in the API. After a disconnect it retries from 5 seconds up to every 5 minutes; the previous state the server replays on subscribe (retained messages and anything received within 3 seconds of subscribing) is not executed, and the same command repeated within 10 seconds runs once; waking or shutting down from the UI or API also writes the state back. Only one client can be online per private key: if another program or another Gately connects with the same key, the two keep kicking each other off.

## Scheduled Tasks

Run commands or send HTTP requests on a cron schedule.

- `spec` supports standard 5-field expressions, an optional seconds field (6 fields, such as `*/30 * * * * *`), and descriptors such as `@every 10m` and `@daily`;
- When `type` is `command`, `command` runs through `sh -c` (a temporary `.bat` on Windows), and the environment gets `taskName` plus an uppercase variable of the same name with the `GATELY_` prefix;
- When `type` is `http`, a request is sent according to the `http` config, with the fields `url`, `method` (GET, POST, PUT, PATCH, DELETE), `headers` (each as `Key: Value`), `body`, `successContent` (the response body must contain any one of its entries to count as success; when empty, only a 2xx status is checked), `timeout`, `insecureSkipVerify` and `proxy` (leave empty for no proxy, `update` for the global update proxy, or a `http://`, `https://` or `socks5://` proxy address);
- Tasks can be enabled or disabled, the page shows the next run time, and a task can be run immediately by hand;
- If the previous run of the same task has not finished, the new trigger is skipped;
- Each task keeps its latest 20 run records, including start time, duration, success or failure, whether it was triggered manually, and the output (a summary of up to 4000 characters);
- A task can retry on failure: `retries` (0 to 5) and `retryInterval` (seconds, 1 to 3600; 10 when retries are enabled and no interval is given). The task stays in the running state while retrying, so triggers that fall due in the meantime are skipped as well; each run takes a single history entry that records the number of attempts;
- When a scheduled run still fails after its retries are used up, a `cron.failed` event is published. Add a rule in the notification center that subscribes to it (or `cron.*`) to receive it through the channel you choose; failures of manual runs do not notify. The "Failure notice" switch in the task editor is on by default; turning it off silences only that task (task field `muteFail`) and leaves other tasks unchanged.
- "Log output" in the task editor (task field `logOutput`) controls whether the task's runs write runtime logs: `all` (default); `failure` (failures only: each failed attempt, the final failure, and the result when a retry succeeds; runs that succeed the first time write nothing); `none`. It affects runtime logs only: run history, failure notices and the last run status are unchanged, and a task that cannot be scheduled is always logged. The global log level still applies. Runs that wrote no runtime logs have no "Logs of this run" button in the history, and a line at the top of the history explains why (run field `logged` is `false`). "Failures only" suits tasks that run every minute;
- **Run test** / **Send test** in the edit dialog runs the task once with what is filled in now (no need to save first): commands show the exit code and output, HTTP requests show the variable values, the actual request and the response; tests are not recorded in history, not retried and don't send failure notifications. The endpoint is `POST /api/cron/test` (login sessions only; API tokens get 403);
- The creation form validates and parses the expression.

## Overview and Runtime Logs

- At the top of the "Overview" page, "Needs attention" gathers the warnings and errors of all modules (errors first, click one to open its module; 5 are shown by default and the list can be expanded), and shows a single "All clear" line when there is nothing to do (click "Ignore" on an item you do not plan to act on: it returns if it changes, or if it recovers and happens again; "Show again" restores all ignored items, and the choice is stored in the current browser); next to it, the "Recent events" card lists the 5 most recent warnings and errors of the last 24 hours, taken from the [incident timeline](/en/docs/guide/timeline) and refreshed with the status every minute;
- The "Overview" page shows host information: CPU model, usage and load, memory, disk, network interface addresses and live rates, public IPv4 and IPv6 (click to copy; taken from the addresses your DDNS tasks obtained, and without a DDNS task click "Look up public IP" to query them once on demand; addresses found by the network self-check also appear here), the service status of each module, and for the Gately process its version, commit, build time, start time, PID, CPU, resident memory, Go heap and goroutine count;
- When Gately manages external programs (frp, Tailscale, NetBird, Cloudflare Tunnel, File Browser), the "Overview" page also has a "Managed Processes" card listing each process with its module and instance, program name, PID, uptime, restart count, CPU and resident memory, with the totals in the card header; click a row to open its module. Only the process itself is counted, not the children it starts, and paths and launch arguments are not shown;
- The "Runtime Logs" tab of the "Logs" page collects the logs of the system and all modules, including the runtime records of modules such as Docker, FTP and Scheduled Tasks, and can merge them across modules; see [Runtime Logs](/en/docs/guide/configuration#log-filter).

## Themes

The UI offers 15 palettes in two groups, Gately originals (Emerald, Ocean, Fresh, Sakura, Sunset, Midnight, Punk) and classics (GitHub, Nord, Dracula, Catppuccin, Tokyo Night, Gruvbox, Rosé Pine, Solarized), and every palette has a light and a dark variant. The mode can be light, dark or follow system, which picks the light or dark variant of the current palette. Any palette can take one of 10 preset accent colors or a color from the system picker, and the logo and login page gradient follow it; choosing a palette again clears the custom accent. Corners can be sharp, the palette's own or round. Theme preferences (palette, light/dark mode, accent color and corners) are stored on the server, so the same admin address looks the same on a computer and a phone. When the server has nothing saved yet, the current device's choice is used as the initial value; read-only accounts use the saved theme.

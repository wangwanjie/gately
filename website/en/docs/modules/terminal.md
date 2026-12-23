# Web Terminal

Connect to SSH and Telnet servers or the local shell from your browser. Sessions are persisted on the server and can be reattached after a disconnect. The entry point is "Hosts → Web Terminal" in the sidebar.

## Connection types

| Type | Description |
| --- | --- |
| SSH | Supports password and private key authentication (paste a private key or specify a `keyFile` path on the server; key passphrases are supported). You can set the `workDir` to enter after login, `keepAlive`, the connection timeout (1 to 120 seconds, default 15) and a proxy |
| Telnet | Default port 23. When prompts such as `login:`, `username:` and `password:` are detected, the corresponding field is auto-filled once each. A proxy can be set |
| Local shell | Opens a shell directly on the device running Gately. You can specify the shell path, working directory and extra environment variables |

Each connection can have a remark. The connection list supports drag-and-drop sorting and "Test connection": for SSH it returns the server version and latency, for Telnet it only verifies TCP reachability (including through the proxy), and local shell connections cannot be tested. When you edit a connection, the password, private key, key passphrase and proxy password are shown masked, and the original values are kept if left unchanged; the working directory, timeout, keep-alive, proxy and quick access directories are grouped under "Advanced settings", which opens automatically when any of them has a non-default value.

A search box stays at the top of the connection list. It matches name, group, remark and address word by word, expands matching groups while you type and restores the previous collapsed state once cleared; arrow keys move the highlight, Enter opens, and Esc clears. The first line of each row shows the name and the number of tabs already open on this page, the second line the protocol, user and address, and the third the remark; when names share a prefix, a distinguishing ending is kept (for example `prod-guangzhou…-02`), and hovering shows the full name and address. The connection column can be hidden from the workspace header.

Under "Settings" you can maintain "SSH credential presets" (a password or private key, optionally with a default username). Choose a credential preset when adding or editing an SSH connection to reuse it. Several connections can share one credential, and edits to the preset apply the next time those connections connect. A preset still referenced by a connection cannot be deleted.

### Proxy

SSH and Telnet connections can each use their own outbound proxy of type `socks5` or `http`, with an optional proxy username and password.

### Trust on first use for host keys

When an SSH connection is first established, the server's host fingerprint is recorded and trusted, and it is verified on every later connection. After a server is reinstalled or its keys change, run "Reset host fingerprint" on the connection to trust it again.

- The key type is recorded together with the fingerprint (`hostKeyType`). The connection editor, the first-trust notice and the mismatch error show it as `ECDSA SHA256:...`, written as `ssh-keygen -l` does, so it can be compared with `ssh-keyscan` output;
- With a recorded type, the connection negotiates only that host key type. When the type is missing, unknown or no longer offered by the server, the other types are tried one handshake each, only a key whose fingerprint matches the record is accepted, and the type is then filled in;
- Servers usually have several host keys (ECDSA, RSA, Ed25519 and so on), so a fingerprint of another type taken from `ssh-keyscan` or another tool can be entered directly;
- Host key checking happens before authentication: when all of the server's host keys mismatch the record, the connection reports that the host key changed, shows the recorded and current type and fingerprint, and sends no password or signature;
- "Test connection" shows the server's fingerprint and type on a first connection and records nothing; editing a connection keeps the recorded type, while changing the host or port, rewriting the fingerprint by hand or "Reset host fingerprint" clears it.

## Sessions

- Sessions are persisted on the server. After a browser refresh or disconnect you can reattach from the session list; on attach the output buffer is replayed first, then output is streamed live;
- Multiple clients can attach to the same session at once, with shared input and broadcast output;
- Sessions can have a remark. The session list shows creation time, last activity time, window size and bytes sent and received;
- After a page refresh, sessions that are still alive are restored as tabs, along with the split layout;
- When no tab is open, the workspace lists up to 3 sessions the server kept (target, remark, last activity and any other attached clients); "Continue" attaches to the original session without creating one, and "New session" starts another. The connection row menu also has "Return to open session", while the connect button and double-click still create a new session;
- Before closing a tab, Gately checks the session's other attached clients and `sessionKeepAlive`: when a retention time is set the tab closes immediately and the notice offers "Restore" (valid within the retention time, still subject to the idle timeout, restarts and the remote side exiting); with a retention time of 0 and this page as the last client, or when the setting cannot be read, it asks for confirmation first; when other clients are attached or the session has already ended it closes directly. When several tabs are closed in a row only the newest notice is kept. "End session" disconnects every attached client, and if ending fails the tab stays and the reason is shown. A reconnecting pane offers "Retry now", and the tab menu of an ended session shows "New session";
- Quick commands are labeled "Fill in", "Send + Enter" or "N lines, run one by one"; multi-line quick commands and multi-line pastes state the target tab and the line count before sending. The target tab and connection are recorded before the clipboard is read or the confirmation is shown and checked again afterwards; if you switched tabs, reconnected or disconnected in between, nothing is sent, and nothing is sent later either;
- Session logs record metadata only: session start, client attaches and session end, with the connection target (host and port for SSH and Telnet, `local` for the local shell), the signed-in user who acted and the source address (the real client address behind trusted proxies); the end entry also records the duration and the reason. Entries of one session use the session ID as correlation ID. Commands, input, passwords, clipboard and screen content are never logged. "More → Logs" on the connection list opens the session logs of that connection;
- The terminal has built-in search (type a keyword, press Enter for the next match and Shift+Enter for the previous one), copy, paste, clear screen, font size adjustment, full screen and several terminal color schemes (following the interface theme by default, or fixed to one scheme).

### Settings

Adjust these in "Settings" at the top right of the page:

| Field | Default | Description |
| --- | --- | --- |
| `allowLocalShell` | Off | Whether opening the local shell is allowed |
| `maxSessions` | 20 | Maximum concurrent sessions, up to 1000. Creating a session beyond the limit returns HTTP 429 |
| `idleTimeout` | 0 | A session ends automatically after this many minutes without input or output; 0 means no limit |
| `bufferSize` | 256 | Replay buffer kept per session (KB), up to 16384 |
| `heartbeatInterval` | 30 | WebSocket heartbeat interval (seconds), up to 600 |
| `sessionKeepAlive` | 0 | Minutes a session is kept after the browser disconnects; 0 ends it immediately on disconnect, up to 10080 |

::: tip
To be able to reconnect after a disconnect, set `sessionKeepAlive` to a value greater than 0. With 0, the session ends as soon as the browser disconnects.
:::

## SFTP file manager

The folder icon in the terminal toolbar opens the file manager panel. SSH connections operate on remote files through SFTP, and local shell connections operate directly on the file system of the device running Gately. Telnet connections have no file manager. The local file manager requires "Allow local shell" to be on.

| Capability | Description |
| --- | --- |
| Browse | Breadcrumb and parent-directory navigation, directories first and sorted by name, with switchable sort order; shows permissions, size, modified time and owner |
| Create | New folder, new empty file |
| Upload | Multi-file upload; on desktop, whole folders can be uploaded (subdirectory structure is kept). Files with the same name are overwritten, and the panel shows upload progress |
| Download | Streaming download with resume support (`Range`) |
| Online editing | Preview and save text files; files larger than 1 MB or binary files cannot be previewed; when saving fails the text, cursor and scroll position are kept, and switching routes, closing the panel or opening another file asks first whether to discard the changes |
| Rename, copy, paste | When copying into the same directory, the file is renamed automatically to `name copy.ext`, `name copy 2.ext` |
| Delete | Multi-select batch delete; directories are deleted recursively; the root directory is protected |
| Compress and extract | Compress to `zip` or `tar.gz`; extract `zip`, `tar`, `tar.gz` and `tgz`; archive contents (up to 10000 entries) can be previewed before extracting. Compression and extraction are done by Gately itself, so no commands need to be installed on the remote host |
| Change permissions | Octal permissions (0 to 7777), with a recursive option for directories |
| Quick access | Save frequently used directories for each connection and jump to them in one click |
| Copy path, insert into terminal | "Copy full path" in the file menu; when the active terminal is connected to the same host there is also "Insert into terminal", which previews the path quoted by shell rules and types it into the terminal without pressing Enter; paths containing control characters such as line breaks can only be copied |

When extracting, an archive containing any entry with `..` is rejected as a whole to prevent directory traversal, symbolic link and hard link entries are skipped, and only the rwx bits of file permissions are kept. On mobile, the panel provides a multi-select mode and an action sheet.

Each upload batch fixes its connection, target directory and file list when it is created and uploads files one at a time, showing "Uploading to `<host>` · `<directory>` · 3/8" and the error of each file; a single file or only the failed ones can be retried, queued files can be stopped and the current file can be aborted (a file that did not finish may be left behind, and the directory is read again after aborting so you can check). Closing the panel or opening the files of another host does not affect an upload in progress; while the panel is closed a marker with the target and progress is shown, and clicking it returns to that host. Leaving the page during an upload asks for confirmation first. The file manager panel loads only when it is first opened.

## Shortcuts

The "Shortcuts" dropdown lists the global shortcuts, and clicking one sends it to the current terminal. Each shortcut has a `name`, a `command` and `sendEnter` (whether to press Enter automatically after sending). Add, edit and delete shortcuts through "Manage shortcuts" at the bottom of the dropdown.

## Split view

The "Split" menu in the toolbar offers side-by-side, stacked and grid layouts, with up to 4 panes at a time. Once split view is on, any connection you open joins the split automatically, and you can also click another tab to add it. The title bar of a pane lets you remove a session from the split. The split layout is stored on the server and restored after a page refresh. On narrow screens, split view is turned off automatically, and the saved layout is not deleted.

## Mobile support

- On narrow screens, the connection list and the terminal are separate views, and the back button at the top left of the terminal view returns to the list; the terminal view header holds Back, the current session name and number, Files and "More", clicking the session name opens a searchable session list (switching and closing are separate buttons), and searching the terminal output is the first item in "More". The page header keeps only "Add connection"; sessions, shortcuts and settings are in "More";
- The terminal area follows the visual viewport and shrinks when the soft keyboard appears;
- The virtual key bar is a single row you can swipe sideways. It provides `Esc`, `Tab`, `Ctrl`, `Alt` (sticky), arrow keys (hold to repeat), common symbols and a shortcuts entry, with a keyboard button pinned on the right that shows or hides the keyboard. By default the bar appears and disappears with the on-screen keyboard; while the keyboard is closed, a floating button in the bottom-right corner brings it back. To use arrow keys, paging and other keys without the keyboard, turn on **Always show key bar** in the **More** menu.
- Copy and paste: press and hold on the terminal with one finger to enter selection mode. The word under your finger is selected; adjust the selection with the system handles, scroll through the history, then tap **Copy** at the top, or use **Select all** and **Paste**. Long lines that were soft-wrapped are copied as one line. **Select and copy** in the **More** menu enters selection mode with the current screen selected. A paste key is pinned on the right of the key bar: over HTTPS it reads the system clipboard directly; over HTTP, or when the browser refuses, it opens a paste panel where you can paste by hand or send an item from **Recently copied** with one tap (kept in the current browser tab only, up to 10 items; **Clipboard history** in the **More** menu opens it too). Pasting several lines while the remote program has not enabled bracketed paste asks for confirmation first, so each line is not run as a command by accident. With the soft keyboard open the paste sheet sits above the keyboard and scrolls inside when the content is long. On Android, Gboard and similar keyboards send each character once when typing fast; composition input such as pinyin is unaffected.

## Security

A terminal is equivalent to running arbitrary commands on the target host, so Gately applies these restrictions by default:

- **The local shell is off by default** and must be turned on explicitly in the settings;
- **Local shell inside the container**: with a Docker deployment the local shell runs inside the Gately container, so stopping or recreating that container from there breaks off halfway and leaves it half-done; to upgrade Gately, use the upgrade action in the container list of [Docker management](/en/docs/modules/docker#containers);
- **Agreement confirmation**: the first time you enable the local shell, create a session, attach to a session or use the file manager, a user agreement appears and you must tick it to continue;
- **Two-factor authentication (2FA)**: after you bind a TOTP authenticator by scanning the QR code in the security settings, the actions above require a 6-digit code. After verification, the current login token does not need to verify again for 30 minutes; after 5 consecutive wrong codes, that login token is locked for 1 minute;
- Connection passwords, private keys and proxy passwords are masked in API output.

::: warning
Before enabling the local shell, turn on two-factor authentication for the management UI, and use it together with "LAN-only access" or a VPN.
:::

## API

See the [Web Terminal API](/en/docs/reference/webterminal-api) for the complete API reference.

# Configuration & Runtime Options

## Command-line flags

| Flag | Description |
| --- | --- |
| `-c` | Config directory; can also be set with the `GATELY_CONFIG_DIR` environment variable |
| `-listen` | Override the admin UI listen address, e.g. `:16680` |
| `-safe-path` | Override the admin UI security entry, e.g. `-safe-path /x7k2`. It takes precedence over the value in the config file; saving other settings keeps the file value, and an entry changed in the UI takes effect once the flag is removed. An invalid value is ignored with a warning in the system log. The OpenWrt LuCI plugin uses it to set the security entry |
| `-apply` | Declarative config directory; can also be set with the `GATELY_APPLY_DIR` environment variable. See below |
| `-gateway-socket` | Also serve the admin UI on this Unix socket, for example for the fnOS unified gateway |
| `-gateway-prefix` | Path prefix used when accessed through the gateway, for example `/app/gately` |
| `-api-docs` | Export the API docs (`openapi.json` and `API.md`) to the given directory and exit |
| `-version` | Print version information |

| Environment variable | Description |
| --- | --- |
| `GATELY_INITIAL_PASSWORD` | Initial administrator password on first start (at least 8 characters); defaults to `gately.cn` when unset; has no effect once the account exists. If it is shorter than 10 characters or too weak, the first sign-in asks you to change it |
| `GATELY_LANG` | Language code read first when the server language is "Follow system"; `LC_ALL`, `LC_MESSAGES` and `LANG` follow in that order |
| `GATELY_LOG_LEVEL` | Lowest level of runtime logs that is recorded: `debug`, `info`, `warn` or `error`. Applies when "Log level" under "Log settings" on the Logs page is "Default"; `info` when not set |
| `GOMEMLIMIT` | Soft memory limit of the Go runtime. When it is not set and the container's cgroup limits memory (for example `docker run --memory`), Gately sets it to 90% of that limit at startup so garbage collection tightens before the kernel OOM-kills the process; an explicit setting (including `off`) wins, and hosts without a memory limit keep Go's default behavior |

## Config directory

All configuration lives in the config directory, with one plain-text `<name>.json` file per module, written atomically with file mode 0600. This means you can:

- Inspect it with any text editor;
- Put the directory in git, audit every change with diffs and roll back at any time;
- Back up by simply copying the directory.

::: warning Note
`ssl.json` contains certificate private keys. Before committing it to version control, make sure the repository is private, or add the file to your ignore list.
:::

**Settings → General → Storage usage** shows the capacity of the partition holding the config directory, the total size of the config directory and usage by purpose: run logs, visitor audit, operation audit log, config history, config backups, protection data, notification resend queue (`notify/`), overlay network data, IP lists, certificates, GeoIP database, managed programs (`bin/`), File Browser data (`filebrowser/`), rclone mount data and cache (`rclone/`), config files (including Docker compose projects in `compose/`) and other, so you can tell what is filling the disk. Only sizes are counted and symbolic links are not followed; a **Log directory** outside the config directory is listed separately and not counted in the config directory size. It is counted when you open the tab; click **Refresh** to count again.

## Declarative configuration {#apply}

With `-apply <dir>`, every start copies the `<name>.json` files in that directory over the config directory; files with identical content are not rewritten. This suits distributing configuration from a git repository, a Kubernetes ConfigMap or a deployment script.

- Each file is validated as JSON before writing; if any file is invalid, Gately refuses to start;
- `account.json` and `tokens.json` cannot be overwritten; accounts and tokens can only be managed in the admin UI;
- The overwritten content is saved in the [config history](/en/docs/guide/audit) and can be rolled back at any time.

## External program directory

Tailscale, frp, cloudflared, File Browser and rclone supervise the official external programs. Gately looks for each executable in this order:

1. The path set in the module settings;
2. The `bin/` subdirectory of the config directory;
3. `PATH`.

Each module page can install, update and roll back its program online. Programs are installed in `bin/` and older versions are kept in `bin/.versions/`; see [Online install, update and rollback](/en/docs/modules/tunnels#install). You can also put the binaries into the config directory yourself, for example `./gately-data/bin/frpc` in Docker deployments; Tailscale needs both `tailscale` and `tailscaled`.

## Runtime logs {#runtime-logs}

System and module runtime logs are written to `logs/` in the configuration directory by default, so they are still available on the "Runtime Logs" tab of "Monitoring & Diagnostics → Logs" and on each module page after a restart or upgrade:

- One JSON Lines file per source: `logs/<module ID>.log`, with system logs in `logs/gately.log`. On startup the most recent entries, up to "Log retention lines", are restored from the file;
- New entries are written in batches at most 1 second later. A file is rotated to `.1` once it exceeds the limit (2 MB by default) and only that one previous file is kept, so each source uses at most twice the limit;
- Web Service access logs are large and often reviewed later, so they are archived by day: when the current file crosses into a new day (or exceeds a quarter of the total size, at most 16 MB), it is renamed to `logs/webservice.<start time>.log` and compressed to `.log.gz` in the background; the oldest archives are deleted according to "Access log retention (days)" (7 by default) and "Access log total size (MB)" (the current file plus all compressed archives, 32 MB by default and at most 5% of the partition holding the logs);
- Each module records the log sources it has seen in `logs/<module ID>.sources`, kept across restarts;
- Log-related settings are collected under "Log settings" at the top right of the "Runtime Logs" tab (on phones, under "More" in the log area): you can turn off "Persist logs", change "Log retention lines", "Log file limit", "Access log retention (days)" and "Access log total size (MB)", or move "Log directory" to another absolute path (for example a directory on an external disk; it is created if missing and accessible only to the user Gately runs as), effective immediately. After the log directory changes, new logs go to the new directory and files in the old one are left in place. When persistence is off, logs are kept in memory only and cleared on restart;
- "Forward to syslog" sends system and module logs in real time to a syslog server such as rsyslog, syslog-ng or a NAS log center. It is independent of saving logs to disk, so routers with little storage can turn saving off and only forward. The server address may include a port (default 514); choose UDP or TCP, RFC 5424 or RFC 3164 format, the facility (default `local0`) and the forwarding level, and use "Send test" to send one log with the values currently entered. The application name is `gately` and the text is "[module] [source] message"; RFC 5424 also carries structured fields such as IP, domain and status code, and a message is truncated beyond 8000 bytes. When the server is unavailable Gately retries automatically and buffers up to 1 MB of logs; anything beyond that is dropped and noted once the server is back. UDP has no acknowledgement, so losses go unnoticed. Traffic is not encrypted, so use it on a trusted network. The numbers sent, pending and dropped and the latest failure are shown on the "Storage status" tab;
- "Log level" decides which runtime logs are recorded. The default is "Info and above": debug logs are not recorded and do not reach the log pages, log files or standard error. One line per connection for port forwarding and protocol routing, client disconnects and TLS handshake failures for unrelated domains are debug level; to see them, change "Log level" under "Log settings" to "Debug and above (everything)". It takes effect as soon as it is saved and adds noticeable overhead under many connections. Web Services access logs are info level and are no longer recorded at "Warning and above" or "Errors only". The `GATELY_LOG_LEVEL` environment variable sets the level too; a specific level chosen under "Log settings" takes precedence;
- Runtime logs are also echoed to standard error (what `docker logs` and `journalctl` show), in the server language. The echo is written in batches in the background and is completed before the process exits normally or restarts; when standard error is blocked or too slow and more than 1 MB is pending, new echo lines are dropped and one line reports how many, while the log pages and log files are not affected. Docker's default logging driver does not limit the size of container logs; the deployment example [docker-compose.yml](https://github.com/wangwanjie/gately/blob/main/deploy/docker-compose.yml) sets a limit with `max-size` and `max-file` under `logging.options`;
- Clearing is at the bottom of the "More" menu in the log area, labeled "Clear all `<module>` logs": it deletes every object's in-memory entries, log files, rotated file, compressed archives and source list for that module, and current filters don't limit what gets deleted. The confirmation dialog defaults to Cancel, and system logs, read-only accounts and site log dialogs don't offer it. To simply retest, use "From now" below instead of clearing;
- The "Storage" tab under "Log settings" shows actual on-disk status: free space on the log directory's partition (warns under 5% or 200 MB), each module's in-memory entry count, log file sizes, the oldest and newest record, the level actually in effect, the archive policy, and the reason for the last write failure; it also explains why logs can't be found (not collected, expired, filtered or a query failure);
- To troubleshoot, use "Enable debug logs temporarily" under "More" in the log area: it only applies to the current module, defaults to 30 minutes, and the server automatically reverts to the level in settings when it expires or after a restart; changing log settings during this period doesn't affect this module;
- Configuration backups do not include `logs/` or the audit log `audit.log`.

### Viewing and filtering {#log-filter}

The "Runtime Logs" tab of the Logs page, the log card at the bottom of each module page, and each object's log popup use the same log viewer. The following conditions can be combined; changes apply immediately, and new entries are appended only when they match:

- Level and source (the dropdown lists every source in the module configuration plus sources that have appeared in the logs, such as all Web Service listeners, including ones with no access yet or whose logs are only on disk; you can also type one);
- Keywords: space-separated terms must all match, double quotes group a phrase, a leading `-` excludes a term, for example `GET "timeout" -debug`; matches are highlighted. When the interface is in another language, search with the translated text you see on screen;
- Exclude: entries containing any of its terms are hidden, combined with the keywords; terms are written the same way (space-separated, double quotes for phrases), for example `debug "health check"`. To exclude a term that itself starts with `-`, wrap it in double quotes, such as `"-v"`;
- IP under More filters: a full address, a range (such as `10.0.0.0/8`) or part of an address, comma-separated; when an entry has no separate IP field, addresses are recognised in the log text, so sign-in failures and intrusion protection logs work too; prefix `!` or `-` to exclude, e.g. `!1.2.3.4, !10.0.0.0/8` hides those sources, and it can be combined with included items (`10.0.0.0/8, !10.0.0.5`);
- Time range under More filters: from the last 15 minutes to the last 7 days, or a custom start and end;
- The Web Service toolbar also has two display switches that only affect what is shown (the logs are still kept, and the choice is remembered in the browser): Hide banned sources hides requests rejected because the source is banned (behind a CDN, kernel bans do not apply to the CDN's connections, so banned visitors are still rejected at the Web layer and leave 403 / 444 entries), and also every request from sources that are still banned, including the requests that triggered the ban (they show again once the ban is lifted or expires); Hide console requests hides requests carrying an admin console session of this instance, such as the log page polling when you open the console through a Web Service site, and is on by default. These entries carry a "Blocked by=Banned" or "Console user=…" tag, and the API parameters are `hideBanned=1` and `hideAdmin=1` (only administrator sessions count, read-only accounts do not; blocked requests never carry the console user tag);
- Web Service logs can also be filtered by site name or domain and by status code (`404`, `4xx`, `500-599`, comma-separated); WAF Firewall logs can be filtered by domain, and match entries record the domain and rule ID.

Click a source in the log, or a tag such as "Site=…" or "Domain=…" at the end of a line, to filter by that value; in Web service logs, clicking "Site=…" matches the site name exactly and the toolbar shows a removable "Site: …" tag (API parameter `site`), so sites with similar names stay out of the results. The API also accepts a `listener` parameter (the listener key, matched exactly); when two listeners share a name, their log source names get the listen address, such as `HTTPS (0.0.0.0:443)` and `HTTPS ([::]:443)`, while unique names stay unchanged. When the entries in memory are not enough, Load earlier logs continues into the history kept in the log files (including Web Service compressed archives; archives outside a time range filter are skipped), so with log persistence on, filtering is not limited by the number of retained log lines. `GET /api/logs` and `GET /api/<module>/logs` accept the same filter parameters; see the [API reference](/en/docs/reference/api-reference).

The log area can be resized: drag the bar below it (on touch screens, press and drag), double-click the bar to restore the default height, or use the arrow keys when the bar has focus. Log cards on pages and the site log dialog remember their heights separately, in the current browser. The full-screen button at the right of the toolbar lets the log fill the whole window; click it again or press Esc to exit. While you scroll up through history, new logs are still appended while the view stays where you are; a "Jump to latest" button appears in the lower-right corner of the log area and shows how many new logs have arrived. Scrolling back to the bottom or clicking the button resumes auto scrolling.

### Retesting, live status and reading {#log-reading}

- "From now": sets the boundary at the module's latest log at this moment (ignoring filters), showing only new entries after it; the toolbar shows "Only after hh:mm:ss · Show history". Filtering, paging, copying and exporting all honor this boundary, the logs themselves are unaffected, and clicking "Show history" restores them. When a service restart means the sequence boundary can't be carried over, it switches to filtering by the time the boundary was set and says so. "More → Insert test divider" inserts a nameable, removable divider at the current position that exists only for this viewing session;
- The status indicator at the right of the toolbar shows "Live / Browsing / Paused / History / Update failed": click to pause — the view and selection stay put while new logs are buffered (the count is shown, and past 2000 it warns and, on resume, fetches the latest page and leaves a clickable gap to load what's missing); a fixed historical time range stops polling; on a network outage, existing content is kept along with the last success time and a retry, and entries are de-duplicated and reconnected once it recovers;
- "More" can switch between Comfortable, Compact and Raw text display (Web Service also has "Request table", columned by status code, method, address, duration, backend and visitor), plus Wrap lines, Show milliseconds and Merge adjacent duplicates (only merges when source, level, message and every field match, showing the count and the time span, with single or whole-group expand and copy). Raw text mode shows the server's stored original text, untranslated. Long messages are collapsed by default, messages containing JSON or a stack trace are tagged, and both can be formatted in the details view;
- Clicking the Details button at the end of a row (tap the row directly on phones) opens the details: time (local time zone and UTC), level, source and every field, with copy for the message, the full record, JSON or a single field, plus 20 entries before and after (kept within the object's scope, with keyword and level relaxed, and a toggle to show only entries matching the current filters while paging further). Records with a correlation ID offer "View related records", listing across modules the access log, backend error, WAF hit and intrusion-protection record for the same Web request, or the same scheduled task run, certificate issuance and the notification it triggered;
- Hold Shift or Ctrl/Cmd and click (long-press on phones) to multi-select, then "Copy selected", "Copy with 5 lines of context", or "Copy redacted": the server replaces IPs, domains, users, paths, URL parameters, credentials, cookies and Authorization using the diagnostics-bundle rules, equal values within the batch share one alias, and the preview is exactly what gets copied;
- "Saved queries" are kept per account in this browser; by default only the module, level, time range and status are saved, and keywords, IPs and other full conditions are saved only when checked. "Copy query link" carries only these safe fields;
- The desktop view has quick chips for "System" and recently viewed modules, plus a searchable module picker grouped like the navigation; only available modules are listed and the logs page follows the source in the URL. Switching modules keeps time, keyword, IP and level, removes conditions the new module doesn't support with a notice, and switching back restores the previous results and scroll position. "Multi-module" merges several modules into one timeline (each entry shows its module, and clicking a module tag jumps to that module), and "Overview" summarizes the level distribution, time distribution, top sources and frequent errors of the recent logs matching the current filters, noting the scope and whether it was truncated;
- Each module object (rule, task, instance, certificate, listener and so on) has "More → Logs" to open that object's logs directly: new logs are matched by a stable ID and can still be found after a rename; older logs are matched by name instead, and the UI notes this. A certificate card's "Latest issuance" lists issuance, saving and every deploy target by run ID, with a successful issuance and a failed deploy labeled separately; a scheduled task's run record has "Logs of this run"; a notification delivery record can show the task or request that triggered it, plus its retries, queuing and backfills.

### Export {#log-export}

"More → Export…" in the log area lets you choose a scope: all history matching the current filters (including log files and compressed archives, honoring the view boundary, streamed by the server from oldest to newest), the currently displayed logs, or the selected records (optionally with 5 lines of context before and after); the format is TXT, CSV or JSON Lines, with a "Redacted export" checkbox (same rules as Copy redacted), and the file name includes the module and time:

- CSV (spreadsheet): UTF-8 with BOM, opens directly in Excel; columns are time, level, source, message, and fields such as IP, domain, site and status code; cells starting with `=`, `+`, `-` or `@` get a leading single quote so spreadsheet software never runs paths submitted by visitors as formulas;
- JSON Lines: one entry per line, with the same fields as the logs API;
- Messages are exported in the interface language; read-only accounts and API tokens with only read permission can also export, and passwords and tokens in addresses are hidden just as when viewing;
- TXT: one complete record per line (time with time zone, level, source, message and fields), with newlines in the message escaped;
- When viewing across modules, you can export the merged logs of the selected modules (with an extra module column, up to 200,000 entries);
- The API is `GET /api/logs/export` and `GET /api/<module>/logs/export`, with `format` set to `txt`, `csv` or `jsonl` and `redact=share` for a redacted export, and the other filter parameters the same as for viewing logs; cross-module export is `GET /api/logs/multi/export`; the source list API is `GET /api/logs/sources` and `GET /api/<module>/logs/sources`.

## NIC traffic statistics {#net-traffic}

The Network card on the overview has a Traffic stats button that shows interface traffic by day or by hour:

- Once a minute Gately reads the cumulative received and sent bytes of the interfaces shown on the overview, adds them up by the hour and appends them to `nettraffic.jsonl` in the config directory (written every 10 minutes and on exit). Virtual interfaces such as docker and veth are hidden as on the overview, and all traffic is counted, including traffic that does not pass through the Gately proxy;
- By default the last 30 days are shown, one bar per day (7 to 365 days can be chosen). Click a day, or pick a day in the date box, to see its hourly traffic; with more than one interface you can look at just one;
- Days and hours follow the server's current time zone. After a system restart the NIC counters start from 0 and the new value is counted as is; traffic while Gately is not running is not back-filled; when the system cannot read NIC counters (for example macOS) the dialog says so;
- Records are kept for 90 days by default and take very little space (about 100 bytes per hour per interface). Administrators can change the NIC traffic statistics switch and the retention (up to 365 days) at the bottom of the statistics dialog; when off, nothing new is recorded and existing records are kept, and the dialog has a Clear records button;
- The API is `GET /api/system/nettraffic` (`days`, `date` and `nic` parameters); clearing uses `DELETE /api/system/nettraffic`. See the [API reference](/en/docs/reference/api-reference).

## Confirm after saving and automatic rollback {#confirm}

When you manage Gately remotely through a domain, changing port forwarding, protocol routing, the web service or global settings can cut off the very path the admin UI uses. So after saving these, the admin UI checks over a freshly opened connection that it can still reach Gately:

- If access works, it is confirmed silently in the background;
- If it can't be confirmed, a countdown dialog appears and confirms on its own once access comes back; "Roll back now" is offered while Gately can still be reached, otherwise that request can't get through either, so wait for the countdown or run `gately rollback -pending` on the server;
- If it still isn't confirmed when time runs out, Gately restarts and restores the previous configuration on startup. The changed version is kept in [Config History](/en/docs/guide/audit). The page reloads once Gately is back and tells you which changes were rolled back.

Confirmation uses a WebSocket: browsers always open a new connection for it, so it goes through the changed forwarding and listeners. Long-lived connections opened before the change still reach the old target after a hot update and prove nothing about the new configuration.

When the WebSocket used for confirmation fails to open, the page sends an ordinary request to check whether Gately is reachable. If it is, only the new WebSocket connection failed, and the dialog points to a proxy or CDN in front of Gately, or browser proxy settings or extensions, blocking WebSockets (except when the change involves certificates, TLS versions or ports, which can break new connections by themselves). In that case "Keep" shows a matching hint.

Settings that only take effect after a restart (admin UI listen addresses, module switches) are recorded when you restart from the admin UI, and the timer starts after the restart. If Gately starts 3 times in a row without a confirmation (for example the new configuration keeps it from running), the change is rolled back too. If you open the admin UI at a new address while a change is pending, a dialog asks you to "Keep changes" or "Roll back now".

Adjust the time limit under "Settings → Admin Access → Console listener → Confirm after saving" (30–600 seconds, 90 by default), or turn it off. It only applies to saves from the admin UI; changes made with API tokens and scripts are not affected. The API is `GET /api/system/confirm`.

### Warning before saving: current access path {#access-path}

Gately can tell which of its own forwarding your connection to the admin UI passes through: port forwarding and protocol routing record a hop when they connect to a target on this machine, and the web service adds signed path information when it proxies to the admin UI (it can't be forged from outside). The "Current access path" card at the top of "Settings → Admin Access" shows the path, for example `Visitor → Protocol routing "vps-443" → Web service "main" › site "admin.example.com" → Admin UI`. Programs on this machine such as frp or Cloudflare Tunnel show as "This machine".

Before saving, the admin UI asks the server whether the change affects this path. If it does, a dialog lists why and highlights the affected hop; you can cancel or "Save anyway":

- changing forwarding settings of a rule, listener or site on the path (renaming, grouping or remarks don't count), disabling or deleting it, or moving the site to another listener;
- turning off a module on the path (its global switch or the "Modules" setting);
- changing the admin UI listen address you are using;
- turning on "LAN access only" while connecting from outside the LAN, or "Force HTTPS" while on HTTP.

Besides the warning, confirmation and automatic rollback above still apply, so paths Gately can't see (for example another reverse proxy in front) are protected too. The API is `GET /api/system/access-path` and `POST /api/system/access-path/check`.

### Batch changes: several edits that only work together {#changeset}

Some changes only work together, for example changing the port protocol routing sends to the web service to 18081 and then moving the web service listener to 18081. Saving the first one alone cuts your current access, so you can no longer make the second. Use batch changes:

1. In the warning before saving, choose "Stage, apply together later", or click "Start batch changes" on the "Current access path" card in "Settings → Admin Access";
2. From then on, saves to port forwarding, protocol routing and the web service only update the configuration: pages show the new values, but running rules and listeners stay as they are and your current access path keeps working. A banner at the top of the page lists the staged rules and listeners, and no warnings are shown before saving meanwhile;
3. When everything is done, click "Apply all" on the banner: the staged changes take effect at once in the order they were saved, then are confirmed over a new connection like a single save; if that can't be confirmed, the whole batch is rolled back to the configuration from before it started;
4. To drop it, click "Discard changes": Gately restores the configuration from before the batch and restarts.

Before "Apply all", Gately checks whether the listen addresses of the held rules and listeners can be used on this machine and, if not, lists them with the system's reason so you can decide; the warning before saving also points out an unusable new listen address. If the change can't be confirmed or has been rolled back, the dialog and the rollback notice list the errors the modules reported meanwhile, such as a listener failing to start. Note that macOS only configures 127.0.0.1 by default; to use 127.0.0.2 or another loopback address run `sudo ifconfig lo0 alias 127.0.0.2` first. On Linux the whole 127.0.0.0/8 range works as is.

Global settings are not part of batch changes and still apply immediately. If Gately restarts during a batch, it starts with the new configuration and waits for confirmation like a single save. The API is `POST /api/system/changeset/begin`, `/apply` and `/discard`.

### Command-line rollback {#rollback-cli}

If the admin UI is already unreachable, run `gately rollback` on the server (Docker: `docker exec -it gately gately rollback`). It lists the pending change and recent config saves and lets you pick one to undo by number, or use options:

| Command | Effect |
| --- | --- |
| `gately rollback -list` | Only list, change nothing |
| `gately rollback -last` | Undo the most recent save: restore that config to its content from before the save |
| `gately rollback -pending` | Roll back the pending configuration change now |
| `gately rollback -config portforward -version <version>` | Restore a config to a given history version (see `-list`) |

You confirm by typing `yes`; add `-y` in scripts. If Gately is running it does the rollback and restarts; otherwise the config files are rewritten directly and take effect on the next start. The previous content is kept in [Config History](/en/docs/guide/audit) as well, so the rollback can be undone. Use `-c` if the config directory is not in the default location.

## Backup and restore

"Settings" provides configuration backup and restore, and is also the entry point for importing Lucky configurations.

When restoring, you can check "Keep the current administrator account" (API parameter `keepAccount=1`): `account.json`, `tokens.json` and the third-party login entries of the system settings in the backup are ignored, the current account, password, two-step verification, read-only users, API tokens and third-party login to the admin UI stay unchanged while the other settings come from the backup, and a backup without `account.json` can also be restored, which suits moving the configuration of another instance over. Restoring is refused while the default password is in use; change the password first.

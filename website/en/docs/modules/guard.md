# Intrusion Prevention

fail2ban-style intrusion prevention: Gately finds brute-force attempts in logs, sets traps on unused ports, counts port scans, adds malicious IPs to a ban list and syncs the list to the system firewall (nftables / iptables + ipset), which drops all of their traffic in the kernel.

## Capabilities

- **Log jails**: read log files, the systemd journal, command output (such as `logread -f` on OpenWrt) or Docker container logs, find failures with regular expressions and ban an IP that reaches the count within the time window. Templates are included for SSH, Dropbear, Nginx, Vaultwarden, Home Assistant, Proxmox VE and more, and you can paste sample lines into the editor to test the filters;
- **Gately events**: failed admin console logins, WAF blocks, rejected [port knocks](/en/docs/modules/knock) and failed WebDAV / FTP / SMB sign-ins can also feed a jail, no regular expression needed;
- **Web path probing**: counts requests handled by the web service by listener, path and status code, without reading logs; sources that request decoy paths such as `/.env` or `/.git`, or keep scanning unknown domains, are banned;
- **TLS handshake failures**: counts handshake failures on the web service HTTPS listeners by failure type (dropped mid-handshake, reset, timeout, not TLS or protocol error, cannot negotiate, unknown domain and more), listener and number of times, catching scans that drop during the handshake and never send an HTTP request;
- **Decoy ports**: set decoys on ports the host does not use (23, 135, 1433, 3389, 5900, 6379 and so on by default); a source is banned once its connection completes the TCP handshake;
- **Port-scan detection**: a source whose completed connections to closed ports exceed the threshold within a minute is banned;
- **Only completed handshakes count**: the kernel rules never ban on a SYN (its source address can be forged); they redirect connections to decoy ports, and the later connections of sources that exceeded the threshold, to Gately, which counts them only after the handshake completes, so forged source addresses cannot get anyone banned; SYN-only scans (such as masscan) see these ports open but are not banned; the ban reason, run log and notification list the ports that were hit;
- **One ban list**: manual bans (CIDR networks and permanent bans included) and the web service's authentication-failure bans are managed here. Manual bans cannot cover loopback addresses, since connections forwarded through this machine all show that address. Bans are persisted and restored after restarts and upgrades. A manual ban is permanent unless you choose otherwise and stays until you unban it; pick Default (the default ban duration in the settings, initially 1 hour) or a custom duration to have it lifted automatically;
- **Size limit and sign-in exemption**: the ban list holds at most 32768 entries; when it is full a new automatic ban evicts an expired entry first, then the oldest temporary automatic ban, while permanent and manual bans are never evicted; an address that signs in to the admin console successfully is exempt from decoy-port and port-scan bans for 24 hours (IPv6 by its /64); log rules, web path probing, TLS handshake failures, knock failures, file-service sign-in failures and manual bans still apply;
- **Escalating bans**: when an address is banned again within 30 days, the duration doubles up to a maximum;
- **Whitelist**: LAN, loopback, 100.64.0.0/10 (Tailscale) and the IPv6 /64 networks of this host's interfaces are ignored by default (bans are per /64, so public IPv6 devices on the same LAN are not banned along with an offender), and you can add IPs, networks or domain names (up to 64). If your public IP changes, enter a DDNS domain: it is resolved every minute, the current address is whitelisted and any automatic ban on it is lifted; if resolution fails, the previous addresses are kept for up to 24 hours. Whoever can change that DNS record can change the whitelist, and a domain behind a CDN whitelists the CDN nodes, so only enter domains you control that point directly at your own connection. A single whitelisted IPv6 address protects its whole /64.

## Where bans apply

| Environment | Effect of a ban | Trap ports | Port-scan detection |
| --- | --- | --- | --- |
| Linux (root or `CAP_NET_ADMIN`, nftables installed) | All traffic is dropped in the kernel, including SSH, other programs and traffic forwarded to Docker containers and LAN devices | Redirected by the kernel to Gately, banned after the handshake completes (needs Linux 5.2 or later; on older kernels Gately listens itself) | Available (needs Linux 5.2 or later) |
| Docker (host network + `cap_add: NET_ADMIN`) | Same as above, rules are written to the host | Same | Available |
| fnOS package, OpenWrt 22.03 and later | Same as above (runs as root, nftables is built in) | Same | Available |
| Synology DSM and other Linux whose kernel lacks nf_tables (Docker with host network + `NET_ADMIN`; a direct install needs ipset and iptables legacy) | Same as above, using the iptables mangle table and ipset | Same as above | Available (threshold capped at 255 per minute) |
| Everything else (Windows, macOS, FreeBSD, Linux with neither nftables nor iptables (legacy) and ipset, or without permission) | Only Gately's own services: port forwarding, web service, STUN, WebDAV, FTP, SMB, frps logins and the admin console | Served by Gately, only catches connections that complete the handshake | Not available |

The top of the page shows the firewall sync status and, when it is not available, the reason and how to fix it.

## Firewall rules

With "Sync to system firewall" on, Gately creates its own `inet gately` table in nftables and leaves the system's rules (fw4, Docker, ufw and so on) alone:

- The `prerouting` chain (priority -190, after connection tracking and before destination NAT) drops packets from banned addresses, whether they are for this host or forwarded to a container or LAN device. Replies to connections this host opens itself (DNS, package mirrors and so on) still get through even if the other end is banned. IPv6 is banned per /64;
- the `redir` chain (nat, priority -90, after destination NAT such as Docker or OpenWrt port forwards) only looks at new TCP connections to the host, and allow-listed addresses are skipped: connections to decoy ports, and for 10 minutes the connections of suspicious sources that connected to closed ports more often than the threshold within a minute (the first time in IPv6 strict mode), are redirected to Gately listeners on random ports and only count after the handshake completes; the counting and suspicious-source sets such as `meter4` / `sus4` hold at most 65536 entries each, and so do the ban sets `ban4` / `ban6`;
- The whole table is deleted when sync is turned off or Gately stops. If another program removes it, Gately rewrites it within 10 seconds.

When the kernel has no nf_tables (Synology DSM, for example), Gately uses iptables (legacy) and ipset instead, again without touching the existing rules: the first rule of `PREROUTING` in the mangle table jumps to Gately's own `GATELY_PRE` chain, which does what the `pre` chain does; single banned addresses go into the ipset sets `gately_ban4` / `gately_ban6` (IPv6 by /64, at most 65536 entries each), and ranges and permanent bans become rules in the `GATELY_DENY` chain; the end of `PREROUTING` in the nat table jumps to `GATELY_NAT`, which does what the `redir` chain does, with suspicious sources in `gately_sus4` / `gately_sus6`. When programs such as the Synology firewall insert their rules in front, the jump is moved back to the top within 10 seconds; cleared chains are rewritten automatically. Scan detection counts with the recent module, and thresholds above 255 per minute are treated as 255. The chains and sets older versions kept in `INPUT` of the mangle table are cleaned up when the rules are written after upgrading.

When the kernel cannot redirect (nftables needs inet-family nat from Linux 5.2, iptables needs the `REDIRECT` target in the nat table), Gately writes no redirect rules and says so in the run log and on the page: Gately listens on the decoy ports itself (up to 64), port-scan detection is unavailable and all other bans keep working; every rewrite of the rules tries again.

"View rules" on the page shows the complete rules currently in place.

::: tip Docker
Use `network_mode: host` and grant `NET_ADMIN` so the rules are written to the host:

```yaml
    network_mode: host
    cap_add:
      - NET_ADMIN
```

Without it, bans still apply to Gately's own services. To read host logs, mount the log directory into the container, e.g. `- /var/log:/var/log/host:ro`, and enter `/var/log/host/auth.log` in the jail. The systemd journal source is not available in a container.

The image uses nftables 1.1.1 by default, so the tables it writes can still be listed by the 1.0.6 shipped with hosts such as Debian 12 and fnOS. When the host's nft is 1.1.2 or later and has created sets (for example Docker 29's nftables backend or Debian 13), 1.1.1 crashes while reading those sets; Gately detects this, switches to the nftables 1.1.5 bundled in the image (`/usr/lib/gately/nft/nft`) and logs the switch once.
:::

## Log jails

| Source | Enter | Notes |
| --- | --- | --- |
| Log file | File paths, one per line | Reads new lines from the end of the file and follows rotation (rename or truncate) |
| systemd journal | Service units such as `ssh.service` | Read through `journalctl -f` |
| Command output | One command such as `logread -f` | Restarted when it exits |
| Docker container | Container name | Read through the Docker connection of the Docker module |
| Gately event | Admin login failure / WAF block / port knock rejected / file service sign-in failure | Events carry the source IP; leave filters and ignore rules empty to match all events, or enter one reason keyword or `field=keyword` per line (such as `service=FTP`, `host=example.com`, `path=/api/login`), up to 50 lines and 200 characters each |
| Web path probing | Listeners (optional) and path rules | Counts web service requests, see below |
| TLS handshake failures | Listeners (optional) and failure types | Counts handshake failures on web service HTTPS listeners, see below |

Filters are Go regular expressions (RE2 syntax), one per line, with `<HOST>` standing for the source address, for example:

```
Failed password for (?:invalid user )?\S* ?from <HOST>
```

Lines matching an "Ignore" expression are not counted. The time window, failure count and ban duration are set per jail; the duration can be the default, custom or permanent. With "Observe mode" enabled, reaching the threshold logs a warning without banning the IP or incrementing ban counts, and each source is logged at most once per window (at least 60 s) so new rules can be dry-run safely.

Fields available in `field=keyword`: `host`, `path`, `reason` for WAF blocks; `reason`, `via` and `identity` for rejected port knocks; `service` (`WebDAV`, `FTP`, `SMB`) and `user` for file service sign-in failures. Admin login failures have no fields, so enter a keyword. A bare keyword matches the event reason, request path or message text. Matching is case-insensitive.

The Gately event source includes the built-in template "File service sign-in failures" (preset `gately-files`). Failed WebDAV, FTP and SMB sign-ins, and attempts refused after too many failures, are counted per source IP; by default 10 within 10 minutes bans the source, with the default ban duration. A source is counted at most once every 5 seconds, so a client that sends several requests or retries with a wrong password counts once. The source address comes from the TCP connection (WebDAV honors forwarded headers only when a trusted proxy is configured). Requests without credentials are not counted (WebDAV waiting for the 401 challenge, Windows Explorer's anonymous SMB probe).

## Web path probing

With the source set to "Web path probing", the jail counts requests handled by the web service directly, without reading logs:

- **Listeners**: pick one or more; leave empty for all listeners;
- **Paths**: one per line; leave empty for all paths. `*` matches any characters (including `/`), the whole path must match, case-insensitive. For example `*/.env` matches `/.env` and `/api/.env`. Lines starting with `~` are Go regular expressions. Variants such as `//.env` or `/a/../.env` also match through the normalized path;
- **Excluded paths**: same syntax; matching requests are not counted;
- **What counts**: by default only 404 and 444 (missing content, or a connection closed by a "Close connection" site), so requests for pages that exist do not count. With "Any status code" every response counts, which suits decoy paths because single-page apps return 200 for any path. "Any status code" needs path rules or "Unknown domains only", otherwise saving is rejected;
- **Access control denials**: when a site's When denied is set to Close connection, requests rejected by a ban, IP access control or the country filter count as 403 on regular sites, so legitimate visitors outside the list are not banned, and as 444 on the default site, the same as a Close connection default site; a default site that uses a reverse proxy with an allowlist for your own IPs still has unknown domain scans counted;
- **Unknown domains only**: counts only requests whose domain matches no site, that is, requests handled by the default site, or answered with 404 by the listener when there is no default site.

Three templates are included:

| Template | Condition | Notes |
| --- | --- | --- |
| Web decoy paths | `/.env`, `/.git`, `wp-login.php`, `phpinfo.php`, `phpmyadmin` and more, any status code, once | Bans for 1 day. Remove matching lines first if a site actually runs WordPress, phpMyAdmin and the like |
| Unknown domain scans | Unknown domains only, 5 times in 1 minute | Bans for 1 day. Pairs with a "Close connection" default site: a scanner is banned after a few 444s, and with firewall sync later connections are dropped |
| Web 404 probing | All paths, 10 times in 1 minute | Paths browsers request on their own, such as favicon, robots.txt and `.map` files, are excluded. 404s returned by proxied backends count too, so missing gallery thumbnails or an app polling a missing endpoint can trigger it; check the access log before enabling and raise the count or add excluded paths if needed |

"Probe ban" on a listener card of the web service opens this page with that listener selected and the decoy template applied; the rule is stored and enforced by intrusion protection. While editing a jail you can paste request paths to test the path rules.

When a site enables "Trust signed-in users" (see [Web service](./web)), requests from visitors authenticated by that site's Gately authentication are not counted by path probing. Unknown-domain requests handled by the default site and visitors who are not signed in are still counted, and other rules such as port scans, decoy ports and failed logins are not affected.

When an outer site of a two-tier Gately enables "Trust backend auth marker", requests from users confirmed as signed in by the inner instance are not counted by path probing on the outer one either.

::: warning Ban scope
Whichever listener triggers it, the ban goes into the same ban list and applies to all listeners, sites and Gately's other services; with firewall sync on, the system firewall also drops all traffic from the address.
:::

The source address is the same as in the access log: it is restored through the PROXY protocol, and for sites behind a CDN through the web service's [visitor real IP](/en/docs/modules/web#real-ip) (trusted proxies and the real-IP request header). Without trusted proxies configured for a CDN, the CDN node would be banned, so configure trusted proxies first before using path probing on such listeners. When Gately sits behind another reverse proxy on the same host, the source is a loopback address: with "Ignore LAN addresses" on it is never banned, and the jail has no effect.

## TLS handshake failures

With the source "TLS handshake failures", a jail counts TLS handshake failures on the web service HTTPS listeners. Probes that drop during the handshake never send an HTTP request, so "Web path probing" cannot see them; this source handles them:

- **Listeners**: pick one or more, leave empty for all listeners;
- **Failure types**: pick at least one; only the ticked types count:

| Type | Meaning |
| --- | --- |
| Dropped mid-handshake (EOF) | The peer connects then closes, or drops mid-handshake. Common in port probes; browser preconnects also do this |
| Connection reset | The peer reset the connection (connection reset, broken pipe) |
| Handshake timeout | The peer connects but never completes the handshake |
| Not TLS / protocol error | The peer sends plain HTTP, SSLv2, garbage or a too-old protocol version. Normal browsers never do |
| Cannot negotiate parameters | No shared cipher suite, key exchange, curve or application protocol |
| Unknown domain (no certificate) | The requested domain belongs to no site. A site with the domain filled in but no certificate is a configuration problem and is not counted |
| Client aborted (TLS alert) | The peer aborts with a TLS alert, e.g. it does not trust the certificate. Usually the client's own setup; not recommended for banning |
| Other | Failures that fit none of the types above |

Every handshake failure counts, unaffected by log throttling. The source address is already restored through the PROXY protocol; there are no request headers yet during the handshake, so addresses listed under the web service's "trusted proxies" (CDN origin-pull nodes) are not counted, which keeps others from using a CDN to cause handshake failures and get those nodes banned; allowlisted addresses are not counted and addresses that are already banned stop accumulating. In the jail editor, paste a handshake failure reason (the English reason after "TLS handshake failed" in the log) to see which type it falls into.

Two templates are built in:

| Template | Condition | Notes |
| --- | --- | --- |
| TLS abnormal handshake | Not TLS / protocol error, cannot negotiate parameters, 5 times in 1 minute | Bans for 1 day. Normal browsers never cause these failures |
| TLS handshake aborted | Dropped mid-handshake, reset, timeout, 20 times in 1 minute | Uses the default ban duration. Browser preconnects and unstable networks cause these too, so do not lower the count |

## Port-scan detection trade-offs

Scan detection counts new connections to ports **this host is not listening on**. Listening TCP ports are treated as open: ports of Gately's own modules are registered as soon as listening succeeds and take effect within 300 milliseconds, while ports of other programs are refreshed every 10 seconds; ports forwarded elsewhere by other firewall rules never pass through the `input` chain and are not counted. The default threshold is 12 per minute. A normal client retrying a closed port does so about 5 times a minute, so do not go below 10.

Trap ports that are in use are excluded automatically so legitimate visitors are not banned.

Ports registered as open automatically: Web service listeners (including the extra HTTP port), port forwarding, protocol routing, SMB, WebDAV, the FTP control port with its passive port range, and the TCP ports of STUN; for frps, the bind port, vhost ports, the externally reachable dashboard port and allowPorts ranges of up to 1024 ports, plus the TCP remote ports frpc requests after login (up to 4096 per instance, cleared when the instance stops); TCP listeners of EasyTier instances and TCP port forwards bound to non-loopback addresses; the SOCKS5 ports that Tailscale and NetBird listen on externally.

frpc clients signed in to frps are exempt from decoy ports and scan detection: after an frpc signs in to frps with the correct token, Gately adds its source address to the `input` chain's allow set (IPv6 by /64). The exemption holds for 10 minutes after sign-in and for as long as the client keeps a connection to the frps bind port; once that connection closes after the 10 minutes, the exemption lapses until the frpc signs in again; it is withdrawn when the instance stops or its token or bind port changes, and each instance remembers at most 32 addresses. A home public address is usually shared by many devices, and when one of them runs a mesh VPN that does TCP hole punching (for example, one whose public address was detected through a proxy and turned out to be the server itself), it connects to many closed ports on the server within seconds; without this exemption the whole address would be banned as a scanner and the frpc behind it would drop and be unable to reconnect. Log rules, manual bans and access control still apply to these addresses; frps instances without a token get no exemption.

## IPv6 strict mode

IPv6 has no NAT, so every device has a public address, and once that address shows up in DNS or certificate transparency logs, scanners can connect to it directly. The "IPv6 strict mode" option of port scan detection switches IPv6 to an allowlist: IPv6 sources may only connect to open ports (listening ports plus "Extra open ports"), and the first connection to any other port gets them banned, with no threshold counting. IPv4 still uses the threshold.

- Bans apply to the whole /64, so other devices in the same /64 are banned too. Whitelisted addresses and the addresses covered by "Ignore private addresses" are not affected.
- A port a Gately module starts listening on counts as open immediately, a port another program starts listening on within about 10 seconds, and the mode takes effect about 15 seconds after being turned on or after a restart; until then the threshold applies. The threshold also applies when the listening ports cannot be read.
- A port that stops listening still counts as open for 10 minutes, so visitors retrying while frps reconnects, frpc logs in again after a drop, or a program or listener restarts are not banned. When the FTP service has a passive port range, the whole range counts as open; with passive ports assigned at random by the system they cannot be listed in advance, IPv6 data connections would be banned as scans, and the run log says so: set a passive port range in the FTP service.
- Ports used by other programs through firewall rules must be added to "Extra open ports" first, or sources connecting to them will be banned.
- Only new TCP connections are counted. Firewall sync must be active and port scan detection must be enabled.

## Relationship with the web service

Bans from the web service's "Ban after failed authentication" go into the same ban list, so with firewall sync on they apply to the whole host rather than only to web sites. With "Ignore LAN addresses" on, LAN addresses are never banned automatically.

The web service and the WAF learn the real client address through the PROXY protocol and the [visitor real IP](/en/docs/modules/web#real-ip) setting in the web service's global settings (trusted proxies and the real-IP request header). For sites behind a CDN, first enter the CDN's origin-pull addresses under "Visitor real IP" and choose the real-IP request header; then failed-auth bans and the "WAF blocks" jail ban the visitor. Without that setting they would ban the CDN's nodes.

## Notifications

Bans raise the `Intrusion Prevention: IP banned` event, which you can subscribe to in the [Notification Center](/en/docs/modules/notify). Addresses banned by trap ports and scan detection in the same check are combined into one notification, which also lists the ports that were hit when they were recorded.

## Verification

Verified in isolated network namespaces on fnOS (Debian 12, nftables 1.0.6) and iStoreOS 24.10 (nftables 1.1.1): trap ports and scan detection (IPv4 and IPv6) ban in the kernel and are imported into the ban list; log files (including rotation), the systemd journal, Docker container logs and failed admin logins all trigger bans; manual network and permanent bans, unbanning, escalating durations, restoring after a restart, rewriting after the table is removed externally and cleaning up on stop all behave as expected; a Docker container without `NET_ADMIN` is reported as lacking permission and falls back to user-space trap ports.

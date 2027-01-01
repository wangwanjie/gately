---
title: Changelog
description: Release announcements and notes for each Gately version.
---

# Changelog

Announcements for major releases are listed below. See [GitHub Releases](https://github.com/wangwanjie/gately/releases) for the full changes and downloads of every version.

## [v0.8.4](/en/news/v0.8.4)

January 2, 2027 · Shared users can sign in with Passkeys only; Tailscale Service definitions are created, updated and deleted automatically; access logs can record extra request headers; the web topology merges identical domains on several ports; certificates get a free-form display name; disconnected SMB clients no longer hold on to files; fixes API tokens being able to probe the internal network through uptime monitors.

## [v0.8.3](/en/news/v0.8.3)

December 31, 2026 · Fixes two high-severity vulnerabilities, GitHub sign-in impersonation and a site authentication bypass through path variants, so upgrade as soon as possible; per-path rate limits, ASN filtering and a request pre-filter for sites; path rules can serve a panel, a redirect or static files; Tailscale Services give each app its own name; runtime logs can be forwarded to syslog; wildcard certificates with DuckDNS; Docker batch upgrades pull in parallel and show each container; the WAF engine is updated to coraza 3.9.0.

## [v0.8.2](/en/news/v0.8.2)

December 26, 2026 · Maintenance plans show a maintenance page during planned downtime; path rules can reject a path; saved instances summarize the status of several machines through read-only tokens; Docker update checks no longer download images; two-factor sign-in can trust a device; a Feishu custom app channel and domain names in the intrusion protection whitelist.

## [v0.8.1](/en/news/v0.8.1)

December 24, 2026 · The Web service gains a listener-level country filter that closes connections before the TLS handshake; static file sites support path backends; DNS provider credentials are saved once and reused in DDNS, certificates and Quick site; the topology merges identical backends; third-party sign-in callbacks are no longer requested twice.

## [v0.8.0](/en/news/v0.8.0)

December 23, 2026 · Runtime logs overhauled: context, cross-module viewing and export, redacted sharing, temporary debugging and object logs; Docker and Web terminal reworked, with more reliable phone input; the admin interface refined, with lower memory use and a smaller binary.

## [v0.7.9](/en/news/v0.7.9)

December 20, 2026 · New uptime monitoring module and incident timeline; site diagnosis checks domain, certificate, backends and authentication in one click; request route testing; references and impact listed before deleting, disabling or restoring configuration; edit dialogs guard against lost changes and read-only accounts can view all configuration; phone lists, batch actions and global search are easier to use.

## [v0.7.8](/en/news/v0.7.8)

December 19, 2026 · Built-in WireGuard networking module; DDNS can set the Cloudflare proxy status per record; new WPush notification channel; automatic opening for the fnOS system firewall; GeoIP shows Chinese names for provinces and cities; admins who enter through admin sign-in bypass are treated as signed-in users; auth users become a tab on the Web services page, and Docker tasks can be stopped again.

## [v0.7.7](/en/news/v0.7.7)

December 14, 2026 · Tailscale instances can manage Serve / Funnel rules; DDNS can take the IPv6 address of a LAN device from the DHCPv6 leases on OpenWrt; the Web service gains global LAN ranges; Wake-on-LAN supports ICMP online checks; the Docker and storage pages are easier to use; fixes security issues such as the unlimited number of STUN UDP sessions, as well as the nft crash under Docker 29, duplicate third-party sign-in callbacks and more.

## [v0.7.6](/en/news/v0.7.6)

December 9, 2026 · New health check endpoint and an active-standby high availability guide; EasyTier and Tailscale open the firewall automatically, with firewalld support; WebDAV, FTP and navigation panel links can be discovered on the LAN; frp shows proxy and connection status; webhooks and scripts can be tested before saving; the security score can dismiss hardening reminders; fixes false wildcard DDNS self-check reports, X-Forwarded-Port behind several proxy layers, and more.

## [v0.7.5](/en/news/v0.7.5)

December 7, 2026 · New Homebrew and apt (Debian / Ubuntu) installation methods, and the admin interface can be installed as an app (PWA); frp, File Browser, ntfy and cloudflared accept extra configuration; Docker Compose projects can use a chosen directory; the navigation panel gains visitor display options and search engines visible after sign-in; email notifications support a sender name; fixes WAF drop returning 200, the app showing as stopped after an fnOS reboot, and more.

## [v0.7.4](/en/news/v0.7.4)

December 4, 2026 · New rclone mounts that mount a WebDAV drive as a local disk; the Web service gains encrypted SNI (ECH) and single-page app fallback; protocol routing can route by request header and hand connections straight to a local Web listener; port forwarding and protocol routing can reach targets through a proxy; certificates can be fetched from an upstream URL on a schedule; Bark push encryption; OIDC sign-in can choose the identity field; fixes the online upgrade progress dialog getting stuck.

## [v0.7.2](/en/news/v0.7.2)

December 3, 2026 · Hosting for the ntfy push service; a global server name, backup file names that carry a server label so several servers can share one backup directory; certificate deployment to storage mounts; a Docker network proxy; theme preferences synced between computer and phone; the navigation panel can be added to a phone home screen; OpenWrt packages upgrade online; fixes the admin interface returning 403 after importing a Lucky backup.

## [v0.7.0](/en/news/v0.7.0)

December 1, 2026 · The admin sidebar is regrouped by purpose with a new Diagnostics page; network traffic statistics on the overview; outbound proxy for web sites, per-site robots.txt and favicon, variables in fixed text and request headers; email backups; a Docker upgrade progress banner and a reworked disk usage view; global and own STUN webhooks both take effect; a separate failure-notice switch for scheduled tasks; global search jumps straight to settings.

## [v0.6.9](/en/news/v0.6.9)

November 29, 2026 · File service users gain a note, an enable switch and a picker for storage mounts; scheduled tasks retry on failure and notify when they still fail; path rules can set h2c on their own; frpc encrypt and compress switches; sites can forward admin cookies and trusted proxies can be treated as HTTPS; fixes the dynv6 AAAA record not updating, the WAF save error on Windows, FN Connect sign-in on fnOS and more.

## [v0.6.8.8](/en/news/v0.6.8.8)

November 25, 2026 · Site domains accept a wildcard on any segment (audiobook.*); navigation panel groups can be set to visible after sign-in and renamed, and link icons gain Icon sites and Trim margins; the overview can look up the public IP; upload and download follow Gately's own point of view everywhere; fixes the reverse proxy dropping query parameters that contain semicolons and backends redirecting to http under HTTPS.

## [v0.6.8.6](/en/news/v0.6.8.6)

November 23, 2026 · Network topology shows upload rates with a selectable averaging period; SMTP notifications can skip certificate verification; the Windows overview shows full resource information; fixes the overview count of Docker containers whose health check fails and the topology fold arrow direction.

## [v0.6.8.5](/en/news/v0.6.8.5)

November 23, 2026 · Visitor IP locations; GeoIP databases as .mmdb.gz and .tar.gz; several single sign-on domains; 9 built-in styles for the Web authentication sign-in pages; fixes saving settings over plain HTTP on the fnOS gateway and the Docker task panel covering buttons.

## [v0.6.8.4](/en/news/v0.6.8.4)

November 19, 2026 · Security fix: notification channel keys could appear in delivery errors; changes to port forwarding, protocol routing, Web services and global settings take effect only once a new connection confirms them and are otherwise rolled back automatically; failed notifications are retried and resent when the channel recovers; certificates can use the fnOS system certificate; System settings shows storage usage; fixes Intrusion Prevention trap ports occupying the admin port and making Gately exit on restart.

## [v0.6.8.2](/en/news/v0.6.8.2)

November 18, 2026 · Port Knocking supports one key per person; port forwarding and protocol routing can exempt sources from the per-source limit; when proxying to another Gately, the backend's own sign-in and secure-entry cookies are no longer stripped; the 421 seen since v0.6.8.1 behind a front reverse proxy is fixed; navigation panels support drag-and-drop sorting and panel groups; reverse proxies share the backend connection pool, halving memory at a thousand sites.

## [v0.6.8.1](/en/news/v0.6.8.1)

November 17, 2026 · Fixes the siteCerts format error when adding or editing a site in v0.6.8; when a wildcard certificate covers several domains routed by the protocol router to different Gately instances, the "Site not found" caused by browser connection reuse now returns 421 so the browser reconnects; the navigation panel gains 1×1 / 1×2 / 2×2 link sizes, direct opening of multi-address links, link icon fetching and page switches.

## [v0.6.8](/en/news/v0.6.8)

November 17, 2026 · Security fixes (write tokens reading the config directory, site third-party sign-in redirect, pre-auth SMB crash and more) and release signing; global search, a first-run guide and a quick site wizard with a sidebar trimmed to 27 entries; Nginx Proxy Manager and Sun-Panel import; navigation panel layout and address chooser; intrusion prevention, port forwarding connection limits, frps KCP/QUIC, parallel DNS queries and log levels.

## [v0.6.6.6](/en/news/v0.6.6.6)

November 15, 2026 · The navigation panel gains search engines, sign-in-only links, a background image and more; Dynamic DNS adds 16 DNS providers and improves TTL and the Cloudflare proxy status; intrusion prevention trusted sources keep frpc from being banned by scan detection; admin sign-in bypass is started by the administrator; response cache fixes.

## [v0.6.6.4](/en/news/v0.6.6.4)

November 14, 2026 · Admin sign-in hardening with a security score; always-deny list for IP access control; knock admission and release after login, admin sign-in bypass, shared user Passkeys and cleartext HTTP/2 backends for web sites; ban reasons include the matched port.

## [v0.6.6.2](/en/news/v0.6.6.2)

November 14, 2026 · Managed EasyTier networking; intrusion prevention gets a TLS handshake failure source and port scan detection recognizes the open ports of every module; alert for admin logins from a new address.

## [v0.6.6](/en/news/v0.6.6)

November 12, 2026 · Security hardening: forged source headers and unlimited file service login attempts fixed; server-side session revocation with sign out of all devices; outbound request limits; per-path backends can strip the path prefix; visitor source port passed to backends; restore can keep the current administrator account; auth marker for two-tier Gately.

## [v0.6.5.5](/en/news/v0.6.5.5)

November 11, 2026 · Port Knocking; Wake-on-LAN remote shutdown through an agent and HTTP requests; trust signed-in users in the Web service; route by user for more site types; administrator requests skip the site WAF; OpenWrt apk no longer replaces the binary with one for another architecture.

## [v0.6.5.4](/en/news/v0.6.5.4)

November 11, 2026 · Wake-on-LAN remote shutdown and Bemfa voice control; extra HTTP port on Web service listeners; navigation panel themes.

## [v0.6.5.3](/en/news/v0.6.5.3)

November 10, 2026 · Security fix (response cache); navigation panels; visitor audit; network topology replay; per-path cache rules; the Web terminal checks host fingerprints by key type; resizable log panel.

## [v0.6.5.2](/en/news/v0.6.5.2)

November 8, 2026 · Intrusion prevention and automatic firewall opening on Synology DSM and other kernels without nf_tables; first-label wildcards for sites; forward auth follows 401 redirects; fixes an exit on HTTP/2 requests.

## [v0.6.5.1](/en/news/v0.6.5.1)

November 7, 2026 · Start at boot with gately service; paged long lists; bulk adding DDNS records; crash.log; signed and notarized macOS binaries.

## [v0.6.5](/en/news/v0.6.5)

November 6, 2026 · Backend timeouts, visitor timeouts and automatic retry for reverse proxy sites; passing identity to backends; automatic firewall ports for listeners and forwarding rules; daily access log archives and log export; IPv6 strict mode in Guard; resource usage of managed processes.

## [v0.6.4.1](/en/news/v0.6.4.1)

November 4, 2026 · Tailscale and NetBird support multiple instances; notifications include the server name; protocol routing routes can be disabled temporarily; fixes DNSPod record sync and certificate validation failures and public IP lookups failing after ipw.cn went offline.

## [v0.6.4](/en/news/v0.6.4)

November 3, 2026 · Custom builds: pick only the modules and UI languages you need on build.gately.cn and generate smaller packages and Docker images online; the admin console can hide the signs of unauthorized access; Web sites can choose from 10 error page styles or a custom page, and can replace backend error pages.

## [v0.6.3.5](/en/news/v0.6.3.5)

November 3, 2026 · New NetBird networking; automatic checks for new versions and security advisories with alerts; every list item can be copied; Web sites can move to another listener; page headers and list toolbars stay visible while scrolling; notifications, Webhooks and IP lists can use a proxy; Docker background tasks can be stopped; includes security fixes, upgrading is recommended.

## [v0.6.3](/en/news/v0.6.3)

November 2, 2026 · New Performance module (trends, time to first byte and threshold alerts); WAF can use a self-hosted SafeLine detection engine; lists and Web Services sites support batch operations; STUN rules can open firewall ports on this machine automatically; fixes DNS-01 issuance failing because of wildcard CNAMEs; Web Services logs can hide banned sources and the console's own requests.

## [v0.6.2.3](/en/news/v0.6.2.3)

November 2, 2026 · Network topology becomes its own page with seven layouts, zoom and full-window mode, and mask categories you can choose; the home page and READMEs show screenshots in each language, with a 2 minute tour video.

## [v0.6.2.2](/en/news/v0.6.2.2)

November 1, 2026 · Web Services gains a topology view and can take the visitor's real IP from trusted proxies and show live connections per site with close and ban; Port Forwarding, Protocol Routing, STUN and frps get source IP allowlists and blocklists; Dynamic DNS writes remarks to the provider and can delete records there; Gately can upgrade its own container from the Docker page; the Web Terminal supports long-press selection on phones.


## [v0.6.2](/en/news/v0.6.2)

October 31, 2026 · A new Protocol Routing module lets HTTPS, SSH, RDP, OpenVPN and more share one port; every long list can be grouped and sorted; Dynamic DNS can use STUN public addresses; STUN works behind multiple NATs; several security hardening changes.

## [v0.6.1.1](/en/news/v0.6.1.1)

October 30, 2026 · Intrusion Prevention bans web path probing; a new Auth users page manages shared users and OIDC; shared users can change their own password; sites can close the connection when access is denied; Cloudflare token tunnel routes can be edited in Gately; logs get an Exclude filter.

## [v0.6.1](/en/news/v0.6.1)

October 30, 2026 · Security fix: read-only accounts and read-only API tokens can no longer read container environment variables and start commands in plain text; certificates can be issued over IPv4 only or IPv6 only; the Docker page no longer upgrades or recreates Gately's own container; notifications and logs follow the admin interface language.

## [v0.6.0.4](/en/news/v0.6.0.4)

October 29, 2026 · Adds a LuCI app for OpenWrt to see the service state, start and stop the service and set the admin port from LuCI; redirect sites support variables such as `{path}`, `{1}` and `{STUN_RuleName_PORT}`; shared users and OIDC clients in the global settings are shown as summaries and edited in a dialog.

## [v0.6.0.3](/en/news/v0.6.0.3)

October 28, 2026 · Fixes a LAN Gately receiving plain HTTP through a trusted PROXY source not recognizing that visitors used HTTPS, which broke OIDC sign-in with an https issuer, left cookies without Secure and caused plain HTTP redirect loops.

## [v0.6.0.2](/en/news/v0.6.0.2)

October 28, 2026 · Fixes the web terminal hanging at "Connecting" when opened from the fnOS desktop, File Browser failing to start with a relative configuration directory, and Chinese text entered by users being partly translated in API responses for other languages.

## [v0.6.0.1](/en/news/v0.6.0.1)

October 27, 2026 · Dynamic DNS and port forwarding get groups, sorting and search; the Web Service, Dynamic DNS and port forwarding pages can set the group of many items at once, drag several checked items together and rename groups.

## [v0.6.0](/en/news/v0.6.0)

October 27, 2026 · Several frpc and frps instances; the Web Service routes signed-in users to their own backends, groups, sorts and searches sites, and can forward Gately sign-in cookies; certificates detect the DNS zone of delegated subdomains; saved passwords and keys can be shown on request.

## [v0.5.9.1](/en/news/v0.5.9.1)

October 26, 2026 · HTTPS listeners of the Web Service can accept HTTP on the same port (redirect or serve); File Browser instances can list their access URLs; saving an edited File Browser instance or Cloudflare tunnel no longer fails.

## [v0.5.9](/en/news/v0.5.9)

October 26, 2026 · Hosted File Browser; IP address and short-lived certificates; online install, update, rollback and uninstall for frp, cloudflared, Tailscale and File Browser; the file service shared users move to a page of their own.

## [v0.5.8.1](/en/news/v0.5.8.1)

October 26, 2026 · WebDAV, FTP and SMB share one list of shared users; the Web Service gains a Close connection site type and logs the Referer and User-Agent; frps can listen on chosen addresses; copy buttons work over HTTP.

## [v0.5.8](/en/news/v0.5.8)

October 25, 2026 · A built-in OIDC identity provider lets shared users sign in to Gitea, Grafana and other applications; new SMB Service; every log can be filtered; WAF rule groups can be reordered; site headers can be picked from common entries.

## [v0.5.7](/en/news/v0.5.7)

October 24, 2026 · Storage Mounts can connect to SMB shares; themes become 15 palettes with light and dark, custom accent and corners; the management interface is compressed and the binary is about 11% smaller.

## [v0.5.6.4](/en/news/v0.5.6.4)

October 23, 2026 · Certificate auto deploy can copy to several local directories, each with its own command, and write the certificate and key under custom file names.

## [v0.5.6.3](/en/news/v0.5.6.3)

October 23, 2026 · Fixes the overview hiding the br-lan interface on OpenWrt, and the time zone that could not be set and stayed on UTC.

## [v0.5.6.2](/en/news/v0.5.6.2)

October 23, 2026 · Redesigned Web service login and error pages with two-step verification in a popup. Fixes the Docker module failing to connect on Docker 29, the overview flashing before the login page, and Cloudflare credentials and renamed DDNS records imported from Lucky not syncing.

## [v0.5.6.1](/en/news/v0.5.6.1)

October 22, 2026 · Fixes firewall rules written by the Docker image crashing an older nft on the host.

## [v0.5.6](/en/news/v0.5.6)

October 22, 2026 · Adds intrusion prevention: fail2ban-style log jails, trap ports and port-scan detection, with bans synced to nftables.

## [v0.5.5.2](/en/news/v0.5.5.2)

October 22, 2026 · Fixes sensitive files in the config directory being readable by other local users on fnOS and similar filesystems.

## [v0.5.5.1](/en/news/v0.5.5.1)

October 21, 2026 · Runtime logs are written to disk and survive restarts and upgrades.

## [v0.5.5](/en/news/v0.5.5)

October 21, 2026 · Import nginx configs, auto deploy certificates to other hosts and containers, large uploads and WebDAV behind the WAF, subscribed IP lists, and new self-check items for certificate coverage and frp conflicts.

## [v0.5.4](/en/news/v0.5.4)

October 21, 2026 · Online upgrade for Linux binary installs, so PVE LXC containers no longer need to be recreated; new OpenWrt packages (.ipk / .apk).

## [v0.5.3](/en/news/v0.5.3)

October 21, 2026 · Native fnOS app that plugs into the fnOS unified gateway and signs fnOS administrators in with their fnOS session; feature modules can be turned on or off.

## [v0.5.2](/en/news/v0.5.2)

October 20, 2026 · SNI routing lets several services share port 443, Web Services can replace nginx, shared users add TOTP and single sign-on, and a performance comparison with haproxy + nginx.

## [v0.5.0](/en/news/v0.5.0)

October 19, 2026 · Audit log, config history and rollback, Passkey, read-only accounts, ACME HTTP-01, HTTP/3, PROXY protocol, global Prometheus metrics, network self-check, and signed releases.

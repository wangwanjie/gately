# Gately Admin API

The Gately Admin API supports scripting and bulk automation.

Authentication: create a token on the "API Tokens" page of the admin console and send the header `Authorization: Bearer gtl_xxxx`.

Permissions: each token has only the permissions selected at creation, in the form `<module>:read` or `<module>:write`; write permission includes read. Account, two-factor authentication and token management endpoints, as well as backup, restore, restart and system settings endpoints, can be used by login sessions only.

Send the request body with `Content-Type: application/json`; errors are returned uniformly as `{"error": "message"}`.

Modules turned off under "Settings → Modules" serve no API: their endpoints return 403 and no longer appear in the API docs of the running instance. Modules not compiled into a custom build (build.gately.cn) return 404 on their endpoints, saying the module is not included in this build, and are likewise left out of the API docs of the running instance.

Website: https://gately.cn

A machine-readable description is available in `openapi.json` (OpenAPI 3.0) in the same directory.

## Quick start

```bash
# View system status (requires status:read)
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/status

# List all DDNS tasks (requires ddns:read)
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/ddns/tasks

# Sync a DDNS task immediately (requires ddns:write; take the key from the list returned in the previous step)
curl -X POST -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/ddns/tasks/<key>/sync
```

## Permissions

| Permission domain | Name | Available permissions |
| --- | --- | --- |
| `portforward` | Port forwarding | `portforward:read`、`portforward:write` |
| `protoroute` | Protocol Routing | `protoroute:read`、`protoroute:write` |
| `ddns` | Dynamic DNS | `ddns:read`、`ddns:write` |
| `stun` | STUN traversal | `stun:read`、`stun:write` |
| `tailscale` | Tailscale networking | `tailscale:read`、`tailscale:write` |
| `netbird` | NetBird network | `netbird:read`、`netbird:write` |
| `easytier` | EasyTier networking | `easytier:read`、`easytier:write` |
| `wireguard` | WireGuard networking | `wireguard:read`、`wireguard:write` |
| `frp` | frp tunneling | `frp:read`、`frp:write` |
| `cloudflared` | Cloudflare Tunnel | `cloudflared:read`、`cloudflared:write` |
| `ssl` | SSL certificate | `ssl:read`、`ssl:write` |
| `waf` | WAF firewall | `waf:read`、`waf:write` |
| `webservice` | Web service | `webservice:read`、`webservice:write` |
| `guard` | Intrusion Prevention | `guard:read`、`guard:write` |
| `knock` | Port knocking | `knock:read`、`knock:write` |
| `wol` | Wake-on-LAN | `wol:read`、`wol:write` |
| `webterminal` | Web terminal | `webterminal:read`、`webterminal:write` |
| `cron` | Scheduled task | `cron:read`、`cron:write` |
| `docker` | Docker management | `docker:read`、`docker:write` |
| `webdav` | WebDAV Service | `webdav:read`、`webdav:write` |
| `ftp` | FTP service | `ftp:read`、`ftp:write` |
| `smb` | SMB Service | `smb:read`、`smb:write` |
| `filebrowser` | File Browser | `filebrowser:read`、`filebrowser:write` |
| `storage` | Storage Mounts | `storage:read`、`storage:write` |
| `rclone` | rclone Mounts | `rclone:read`、`rclone:write` |
| `notify` | Notification center | `notify:read`、`notify:write` |
| `ntfy` | ntfy | `ntfy:read`、`ntfy:write` |
| `perf` | Performance | `perf:read`、`perf:write` |
| `uptime` | Uptime monitoring | `uptime:read`、`uptime:write` |
| `nettools` | Network diagnostics | `nettools:read`、`nettools:write` |
| `backup` | Configuration backup | `backup:read`、`backup:write` |
| `status` | System status | `status:read` |
| `logs` | System logs | `logs:read` |
| `metrics` | Metrics (Prometheus) | `metrics:read` |
| `import` | Lucky configuration import | `import:write` |
| `fileusers` | File service shared users | `fileusers:read`、`fileusers:write` |
| `dnscreds` | DNS provider credentials | `dnscreds:read`、`dnscreds:write` |

Wildcards: `*:read` means read-only access to all modules; `*:write` or `*` means read-write access to all modules.

## Port forwarding

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/portforward/logs` | `portforward:read` | View module runtime logs |
| GET | `/api/portforward/logs/sources` | `portforward:read` | List all sources of module logs |
| GET | `/api/portforward/logs/export` | `portforward:read` | Export module logs |
| GET | `/api/portforward/logs/context` | `portforward:read` | View the context of a module log entry |
| GET | `/api/portforward/logs/stats` | `portforward:read` | Module log anomaly overview |
| GET | `/api/portforward/logs/debug` | `portforward:read` | View temporary debug status of module logs |
| POST | `/api/portforward/logs/debug` | `portforward:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/portforward/logs/debug` | `portforward:write` | End temporary debugging of module logs |
| DELETE | `/api/portforward/logs` | `portforward:write` | Clear module runtime logs |
| GET | `/api/portforward/rules` | `portforward:read` | List Port forwarding rule |
| POST | `/api/portforward/rules` | `portforward:write` | Create Port forwarding rule |
| POST | `/api/portforward/rules/{key}/copy` | `portforward:write` | Duplicate Port forwarding rule |
| PUT | `/api/portforward/rules/{key}` | `portforward:write` | Update Port forwarding rule |
| DELETE | `/api/portforward/rules/{key}` | `portforward:write` | Delete Port forwarding rule |
| PUT | `/api/portforward/rules/{key}/enable` | `portforward:write` | Enable or disable Port forwarding rule |
| PUT | `/api/portforward/rules-order` | `portforward:write` | Reorder Port forwarding rule |
| PUT | `/api/portforward/rules-enable` | `portforward:write` | Enable or disable in bulk: Port forwarding rule |
| POST | `/api/portforward/rules-delete` | `portforward:write` | Delete in bulk: Port forwarding rule |
| PUT | `/api/portforward/rules-group` | `portforward:write` | Set group in bulk: Port forwarding rule |
| GET | `/api/portforward/settings` | `portforward:read` | Read port forwarding global settings |
| PUT | `/api/portforward/settings` | `portforward:write` | Save port forwarding global settings |

## Protocol Routing

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/protoroute/logs` | `protoroute:read` | View module runtime logs |
| GET | `/api/protoroute/logs/sources` | `protoroute:read` | List all sources of module logs |
| GET | `/api/protoroute/logs/export` | `protoroute:read` | Export module logs |
| GET | `/api/protoroute/logs/context` | `protoroute:read` | View the context of a module log entry |
| GET | `/api/protoroute/logs/stats` | `protoroute:read` | Module log anomaly overview |
| GET | `/api/protoroute/logs/debug` | `protoroute:read` | View temporary debug status of module logs |
| POST | `/api/protoroute/logs/debug` | `protoroute:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/protoroute/logs/debug` | `protoroute:write` | End temporary debugging of module logs |
| DELETE | `/api/protoroute/logs` | `protoroute:write` | Clear module runtime logs |
| GET | `/api/protoroute/rules` | `protoroute:read` | List protocol routing rule |
| POST | `/api/protoroute/rules` | `protoroute:write` | Create protocol routing rule |
| POST | `/api/protoroute/rules/{key}/copy` | `protoroute:write` | Duplicate protocol routing rule |
| PUT | `/api/protoroute/rules/{key}` | `protoroute:write` | Update protocol routing rule |
| DELETE | `/api/protoroute/rules/{key}` | `protoroute:write` | Delete protocol routing rule |
| PUT | `/api/protoroute/rules/{key}/enable` | `protoroute:write` | Enable or disable protocol routing rule |
| PUT | `/api/protoroute/rules-order` | `protoroute:write` | Reorder protocol routing rule |
| PUT | `/api/protoroute/rules-enable` | `protoroute:write` | Enable or disable in bulk: protocol routing rule |
| POST | `/api/protoroute/rules-delete` | `protoroute:write` | Delete in bulk: protocol routing rule |
| PUT | `/api/protoroute/rules-group` | `protoroute:write` | Set group in bulk: protocol routing rule |
| GET | `/api/protoroute/settings` | `protoroute:read` | Get protocol routing settings |
| PUT | `/api/protoroute/settings` | `protoroute:write` | Save protocol routing settings |

## Dynamic DNS

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/ddns/logs` | `ddns:read` | View module runtime logs |
| GET | `/api/ddns/logs/sources` | `ddns:read` | List all sources of module logs |
| GET | `/api/ddns/logs/export` | `ddns:read` | Export module logs |
| GET | `/api/ddns/logs/context` | `ddns:read` | View the context of a module log entry |
| GET | `/api/ddns/logs/stats` | `ddns:read` | Module log anomaly overview |
| GET | `/api/ddns/logs/debug` | `ddns:read` | View temporary debug status of module logs |
| POST | `/api/ddns/logs/debug` | `ddns:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/ddns/logs/debug` | `ddns:write` | End temporary debugging of module logs |
| DELETE | `/api/ddns/logs` | `ddns:write` | Clear module runtime logs |
| GET | `/api/ddns/tasks` | `ddns:read` | List DDNS task |
| POST | `/api/ddns/tasks` | `ddns:write` | Create DDNS task |
| POST | `/api/ddns/tasks/{key}/copy` | `ddns:write` | Duplicate DDNS task |
| PUT | `/api/ddns/tasks/{key}` | `ddns:write` | Update DDNS task |
| DELETE | `/api/ddns/tasks/{key}` | `ddns:write` | Delete DDNS task |
| PUT | `/api/ddns/tasks/{key}/enable` | `ddns:write` | Enable or disable DDNS task |
| PUT | `/api/ddns/tasks-order` | `ddns:write` | Reorder DDNS task |
| PUT | `/api/ddns/tasks-enable` | `ddns:write` | Enable or disable in bulk: DDNS task |
| POST | `/api/ddns/tasks-delete` | `ddns:write` | Delete in bulk: DDNS task |
| PUT | `/api/ddns/tasks-group` | `ddns:write` | Set group in bulk: DDNS task |
| GET | `/api/ddns/tasks/{key}/secrets` | `ddns:write` | View secrets in plain text |
| POST | `/api/ddns/tasks/{key}/sync` | `ddns:write` | Sync a DDNS task immediately |
| DELETE | `/api/ddns/tasks/{key}/records/{rec}` | `ddns:write` | Delete one record from a DDNS task |
| POST | `/api/ddns/tasks/{key}/remote-delete` | `ddns:write` | Delete the DNS records of a DDNS task at the DNS provider |
| PUT | `/api/ddns/tasks/{key}/records-layout` | `ddns:write` | Reorder and group a task's DNS records |
| GET | `/api/ddns/providers` | `ddns:read` | List supported DNS providers and their required parameters |
| GET | `/api/ddns/netinterfaces` | `ddns:read` | List network interfaces and addresses on this machine |
| GET | `/api/ddns/dhcpv6-leases` | `ddns:read` | List devices with current odhcpd DHCPv6 leases on OpenWrt (grouped by DUID) |
| POST | `/api/ddns/iptest` | `ddns:write` | Test public IP lookup |
| POST | `/api/ddns/test-webhook` | Login sessions only | Call the webhook once with a (possibly unsaved) task configuration; returns the variable values, the rendered request and the response |
| GET | `/api/ddns/defaults` | `ddns:read` | Read DDNS defaults |
| GET | `/api/ddns/settings` | `ddns:read` | Read DDNS global settings |
| PUT | `/api/ddns/settings` | `ddns:write` | Save DDNS global settings |

## STUN traversal

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/stun/logs` | `stun:read` | View module runtime logs |
| GET | `/api/stun/logs/sources` | `stun:read` | List all sources of module logs |
| GET | `/api/stun/logs/export` | `stun:read` | Export module logs |
| GET | `/api/stun/logs/context` | `stun:read` | View the context of a module log entry |
| GET | `/api/stun/logs/stats` | `stun:read` | Module log anomaly overview |
| GET | `/api/stun/logs/debug` | `stun:read` | View temporary debug status of module logs |
| POST | `/api/stun/logs/debug` | `stun:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/stun/logs/debug` | `stun:write` | End temporary debugging of module logs |
| DELETE | `/api/stun/logs` | `stun:write` | Clear module runtime logs |
| GET | `/api/stun/rules` | `stun:read` | List STUN rule |
| POST | `/api/stun/rules` | `stun:write` | Create STUN rule |
| POST | `/api/stun/rules/{key}/copy` | `stun:write` | Duplicate STUN rule |
| PUT | `/api/stun/rules/{key}` | `stun:write` | Update STUN rule |
| DELETE | `/api/stun/rules/{key}` | `stun:write` | Delete STUN rule |
| PUT | `/api/stun/rules/{key}/enable` | `stun:write` | Enable or disable STUN rule |
| PUT | `/api/stun/rules-order` | `stun:write` | Reorder STUN rule |
| PUT | `/api/stun/rules-enable` | `stun:write` | Enable or disable in bulk: STUN rule |
| POST | `/api/stun/rules-delete` | `stun:write` | Delete in bulk: STUN rule |
| PUT | `/api/stun/rules-group` | `stun:write` | Set group in bulk: STUN rule |
| POST | `/api/stun/rules/{key}/restart` | `stun:write` | Restart a STUN rule |
| GET | `/api/stun/netinterfaces` | `stun:read` | List network interfaces and addresses on this machine |
| GET | `/api/stun/settings` | `stun:read` | Read STUN global settings |
| PUT | `/api/stun/settings` | `stun:write` | Save STUN global settings |
| POST | `/api/stun/test-hook` | Login sessions only | Call the webhook or run the script once with a (possibly unsaved) configuration; returns the variable values and the request and response or the script output |

## Tailscale networking

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/tailscale/logs` | `tailscale:read` | View module runtime logs |
| GET | `/api/tailscale/logs/sources` | `tailscale:read` | List all sources of module logs |
| GET | `/api/tailscale/logs/export` | `tailscale:read` | Export module logs |
| GET | `/api/tailscale/logs/context` | `tailscale:read` | View the context of a module log entry |
| GET | `/api/tailscale/logs/stats` | `tailscale:read` | Module log anomaly overview |
| GET | `/api/tailscale/logs/debug` | `tailscale:read` | View temporary debug status of module logs |
| POST | `/api/tailscale/logs/debug` | `tailscale:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/tailscale/logs/debug` | `tailscale:write` | End temporary debugging of module logs |
| DELETE | `/api/tailscale/logs` | `tailscale:write` | Clear module runtime logs |
| GET | `/api/tailscale/instances` | `tailscale:read` | List Tailscale instance |
| POST | `/api/tailscale/instances` | `tailscale:write` | Add a Tailscale instance |
| POST | `/api/tailscale/instances/{key}/copy` | `tailscale:write` | Duplicate Tailscale instance |
| PUT | `/api/tailscale/instances/{key}` | `tailscale:write` | Update Tailscale instance |
| DELETE | `/api/tailscale/instances/{key}` | `tailscale:write` | Delete Tailscale instance |
| PUT | `/api/tailscale/instances/{key}/enable` | `tailscale:write` | Enable or disable Tailscale instance |
| PUT | `/api/tailscale/instances-order` | `tailscale:write` | Reorder Tailscale instance |
| PUT | `/api/tailscale/instances-enable` | `tailscale:write` | Enable or disable in bulk: Tailscale instance |
| POST | `/api/tailscale/instances-delete` | `tailscale:write` | Delete in bulk: Tailscale instance |
| PUT | `/api/tailscale/instances-group` | `tailscale:write` | Set group in bulk: Tailscale instance |
| GET | `/api/tailscale/instances/{key}/secrets` | `tailscale:write` | View secrets in plain text |
| GET | `/api/tailscale/status` | `tailscale:read` | View the connection status of all Tailscale instances |
| GET | `/api/tailscale/instances/{key}/status` | `tailscale:read` | View the connection status of a Tailscale instance |
| POST | `/api/tailscale/instances/{key}/restart` | `tailscale:write` | Restart a Tailscale instance |
| POST | `/api/tailscale/instances/{key}/logout` | `tailscale:write` | Sign a Tailscale instance out |
| GET | `/api/tailscale/instances/{key}/serve` | `tailscale:read` | View the Serve / Funnel rules of an instance and whether they are active |
| PUT | `/api/tailscale/instances/{key}/serve` | `tailscale:write` | Save the Serve / Funnel rules of an instance and apply them |
| GET | `/api/tailscale/instances/{key}/services` | `tailscale:read` | Show the Tailscale Services hosted by an instance and their state |
| PUT | `/api/tailscale/instances/{key}/services` | `tailscale:write` | Save the Tailscale Services hosted by an instance and apply them |
| POST | `/api/tailscale/instances/{key}/services/sync` | `tailscale:write` | Sync the Service definitions again now, including definitions that could not be deleted |
| POST | `/api/tailscale/instances/{key}/services/{name}/claim` | `tailscale:write` | Take over an existing Service definition with the same name; the instance then updates it and deletes it together with the Service |
| POST | `/api/tailscale/instances/{key}/services/{name}/keep-definition` | `tailscale:write` | Give up deleting a Service definition and keep it in the tailnet |
| GET | `/api/tailscale/settings` | `tailscale:read` | Read Tailscale program settings |
| PUT | `/api/tailscale/settings` | Login sessions only | Save Tailscale program settings |
| GET | `/api/tailscale/install` | `tailscale:read` | View the install info and progress of a managed program |
| POST | `/api/tailscale/install` | `tailscale:write` | Install or update a managed program online |
| POST | `/api/tailscale/install/check` | `tailscale:write` | Check a managed program for updates |
| POST | `/api/tailscale/install/rollback` | `tailscale:write` | Switch to a saved previous version |
| DELETE | `/api/tailscale/install` | `tailscale:write` | Uninstall a managed program |
| DELETE | `/api/tailscale/install/backups/{id}` | `tailscale:write` | Delete a saved previous version |
| POST | `/api/tailscale/reset` | `tailscale:write` | Restore the module default settings |

## NetBird network

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/netbird/logs` | `netbird:read` | View module runtime logs |
| GET | `/api/netbird/logs/sources` | `netbird:read` | List all sources of module logs |
| GET | `/api/netbird/logs/export` | `netbird:read` | Export module logs |
| GET | `/api/netbird/logs/context` | `netbird:read` | View the context of a module log entry |
| GET | `/api/netbird/logs/stats` | `netbird:read` | Module log anomaly overview |
| GET | `/api/netbird/logs/debug` | `netbird:read` | View temporary debug status of module logs |
| POST | `/api/netbird/logs/debug` | `netbird:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/netbird/logs/debug` | `netbird:write` | End temporary debugging of module logs |
| DELETE | `/api/netbird/logs` | `netbird:write` | Clear module runtime logs |
| GET | `/api/netbird/instances` | `netbird:read` | List NetBird instance |
| POST | `/api/netbird/instances` | `netbird:write` | Add a NetBird instance |
| POST | `/api/netbird/instances/{key}/copy` | `netbird:write` | Duplicate NetBird instance |
| PUT | `/api/netbird/instances/{key}` | `netbird:write` | Update NetBird instance |
| DELETE | `/api/netbird/instances/{key}` | `netbird:write` | Delete NetBird instance |
| PUT | `/api/netbird/instances/{key}/enable` | `netbird:write` | Enable or disable NetBird instance |
| PUT | `/api/netbird/instances-order` | `netbird:write` | Reorder NetBird instance |
| PUT | `/api/netbird/instances-enable` | `netbird:write` | Enable or disable in bulk: NetBird instance |
| POST | `/api/netbird/instances-delete` | `netbird:write` | Delete in bulk: NetBird instance |
| PUT | `/api/netbird/instances-group` | `netbird:write` | Set group in bulk: NetBird instance |
| GET | `/api/netbird/instances/{key}/secrets` | `netbird:write` | View secrets in plain text |
| GET | `/api/netbird/status` | `netbird:read` | View the connection status of all NetBird instances |
| GET | `/api/netbird/instances/{key}/status` | `netbird:read` | View the connection status of a NetBird instance |
| POST | `/api/netbird/instances/{key}/restart` | `netbird:write` | Restart a NetBird instance |
| POST | `/api/netbird/instances/{key}/logout` | `netbird:write` | Log out of a NetBird instance |
| GET | `/api/netbird/settings` | `netbird:read` | Get NetBird program settings |
| PUT | `/api/netbird/settings` | Login sessions only | Save NetBird program settings |
| GET | `/api/netbird/install` | `netbird:read` | View the install info and progress of a managed program |
| POST | `/api/netbird/install` | `netbird:write` | Install or update a managed program online |
| POST | `/api/netbird/install/check` | `netbird:write` | Check a managed program for updates |
| POST | `/api/netbird/install/rollback` | `netbird:write` | Switch to a saved previous version |
| DELETE | `/api/netbird/install` | `netbird:write` | Uninstall a managed program |
| DELETE | `/api/netbird/install/backups/{id}` | `netbird:write` | Delete a saved previous version |
| POST | `/api/netbird/reset` | `netbird:write` | Restore the module default settings |

## EasyTier networking

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/easytier/logs` | `easytier:read` | View module runtime logs |
| GET | `/api/easytier/logs/sources` | `easytier:read` | List all sources of module logs |
| GET | `/api/easytier/logs/export` | `easytier:read` | Export module logs |
| GET | `/api/easytier/logs/context` | `easytier:read` | View the context of a module log entry |
| GET | `/api/easytier/logs/stats` | `easytier:read` | Module log anomaly overview |
| GET | `/api/easytier/logs/debug` | `easytier:read` | View temporary debug status of module logs |
| POST | `/api/easytier/logs/debug` | `easytier:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/easytier/logs/debug` | `easytier:write` | End temporary debugging of module logs |
| DELETE | `/api/easytier/logs` | `easytier:write` | Clear module runtime logs |
| GET | `/api/easytier/instances` | `easytier:read` | List EasyTier instance |
| POST | `/api/easytier/instances` | `easytier:write` | Add an EasyTier instance |
| POST | `/api/easytier/instances/{key}/copy` | `easytier:write` | Duplicate EasyTier instance |
| PUT | `/api/easytier/instances/{key}` | `easytier:write` | Update EasyTier instance |
| DELETE | `/api/easytier/instances/{key}` | `easytier:write` | Delete EasyTier instance |
| PUT | `/api/easytier/instances/{key}/enable` | `easytier:write` | Enable or disable EasyTier instance |
| PUT | `/api/easytier/instances-order` | `easytier:write` | Reorder EasyTier instance |
| PUT | `/api/easytier/instances-enable` | `easytier:write` | Enable or disable in bulk: EasyTier instance |
| POST | `/api/easytier/instances-delete` | `easytier:write` | Delete in bulk: EasyTier instance |
| PUT | `/api/easytier/instances-group` | `easytier:write` | Set group in bulk: EasyTier instance |
| GET | `/api/easytier/instances/{key}/secrets` | `easytier:write` | View secrets in plain text |
| GET | `/api/easytier/status` | `easytier:read` | View the running status of all EasyTier instances |
| GET | `/api/easytier/instances/{key}/status` | `easytier:read` | View the running status of an EasyTier instance |
| POST | `/api/easytier/instances/{key}/restart` | `easytier:write` | Restart an EasyTier instance |
| GET | `/api/easytier/settings` | `easytier:read` | Read EasyTier program settings |
| PUT | `/api/easytier/settings` | Login sessions only | Save EasyTier program settings |
| GET | `/api/easytier/install` | `easytier:read` | View the install info and progress of a managed program |
| POST | `/api/easytier/install` | `easytier:write` | Install or update a managed program online |
| POST | `/api/easytier/install/check` | `easytier:write` | Check a managed program for updates |
| POST | `/api/easytier/install/rollback` | `easytier:write` | Switch to a saved previous version |
| DELETE | `/api/easytier/install` | `easytier:write` | Uninstall a managed program |
| DELETE | `/api/easytier/install/backups/{id}` | `easytier:write` | Delete a saved previous version |
| POST | `/api/easytier/reset` | `easytier:write` | Restore the module default settings |

## WireGuard networking

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/wireguard/logs` | `wireguard:read` | View module runtime logs |
| GET | `/api/wireguard/logs/sources` | `wireguard:read` | List all sources of module logs |
| GET | `/api/wireguard/logs/export` | `wireguard:read` | Export module logs |
| GET | `/api/wireguard/logs/context` | `wireguard:read` | View the context of a module log entry |
| GET | `/api/wireguard/logs/stats` | `wireguard:read` | Module log anomaly overview |
| GET | `/api/wireguard/logs/debug` | `wireguard:read` | View temporary debug status of module logs |
| POST | `/api/wireguard/logs/debug` | `wireguard:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/wireguard/logs/debug` | `wireguard:write` | End temporary debugging of module logs |
| DELETE | `/api/wireguard/logs` | `wireguard:write` | Clear module runtime logs |
| GET | `/api/wireguard/instances` | `wireguard:read` | List WireGuard interfaces |
| POST | `/api/wireguard/instances` | `wireguard:write` | Add a WireGuard interface |
| POST | `/api/wireguard/instances/{key}/copy` | `wireguard:write` | Duplicate WireGuard interfaces |
| PUT | `/api/wireguard/instances/{key}` | `wireguard:write` | Update WireGuard interfaces |
| DELETE | `/api/wireguard/instances/{key}` | `wireguard:write` | Delete WireGuard interfaces |
| PUT | `/api/wireguard/instances/{key}/enable` | `wireguard:write` | Enable or disable WireGuard interfaces |
| PUT | `/api/wireguard/instances-order` | `wireguard:write` | Reorder WireGuard interfaces |
| PUT | `/api/wireguard/instances-enable` | `wireguard:write` | Enable or disable in bulk: WireGuard interfaces |
| POST | `/api/wireguard/instances-delete` | `wireguard:write` | Delete in bulk: WireGuard interfaces |
| PUT | `/api/wireguard/instances-group` | `wireguard:write` | Set group in bulk: WireGuard interfaces |
| GET | `/api/wireguard/instances/{key}/secrets` | `wireguard:write` | View secrets in plain text |
| GET | `/api/wireguard/status` | `wireguard:read` | View the running status of all WireGuard interfaces |
| GET | `/api/wireguard/instances/{key}/status` | `wireguard:read` | View the running status of a WireGuard interface |
| POST | `/api/wireguard/instances/{key}/restart` | `wireguard:write` | Rebuild a WireGuard interface |
| GET | `/api/wireguard/instances/{key}/peers/{peer}/config` | `wireguard:write` | Export the peer's config file |
| POST | `/api/wireguard/keypair` | `wireguard:write` | Generate a WireGuard key pair |
| POST | `/api/wireguard/psk` | `wireguard:write` | Generate a preshared key |
| POST | `/api/wireguard/reset` | `wireguard:write` | Restore the module default settings |

## frp tunneling

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/frp/logs` | `frp:read` | View module runtime logs |
| GET | `/api/frp/logs/sources` | `frp:read` | List all sources of module logs |
| GET | `/api/frp/logs/export` | `frp:read` | Export module logs |
| GET | `/api/frp/logs/context` | `frp:read` | View the context of a module log entry |
| GET | `/api/frp/logs/stats` | `frp:read` | Module log anomaly overview |
| GET | `/api/frp/logs/debug` | `frp:read` | View temporary debug status of module logs |
| POST | `/api/frp/logs/debug` | `frp:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/frp/logs/debug` | `frp:write` | End temporary debugging of module logs |
| DELETE | `/api/frp/logs` | `frp:write` | Clear module runtime logs |
| GET | `/api/frp/clients` | `frp:read` | List frp client |
| POST | `/api/frp/clients` | `frp:write` | Create frp client |
| POST | `/api/frp/clients/{key}/copy` | `frp:write` | Duplicate frp client |
| PUT | `/api/frp/clients/{key}` | `frp:write` | Update frp client |
| DELETE | `/api/frp/clients/{key}` | `frp:write` | Delete frp client |
| PUT | `/api/frp/clients/{key}/enable` | `frp:write` | Enable or disable frp client |
| PUT | `/api/frp/clients-order` | `frp:write` | Reorder frp client |
| PUT | `/api/frp/clients-enable` | `frp:write` | Enable or disable in bulk: frp client |
| POST | `/api/frp/clients-delete` | `frp:write` | Delete in bulk: frp client |
| PUT | `/api/frp/clients-group` | `frp:write` | Set group in bulk: frp client |
| GET | `/api/frp/clients/{key}/secrets` | `frp:write` | View secrets in plain text |
| GET | `/api/frp/servers` | `frp:read` | List frp server |
| POST | `/api/frp/servers` | `frp:write` | Create frp server |
| POST | `/api/frp/servers/{key}/copy` | `frp:write` | Duplicate frp server |
| PUT | `/api/frp/servers/{key}` | `frp:write` | Update frp server |
| DELETE | `/api/frp/servers/{key}` | `frp:write` | Delete frp server |
| PUT | `/api/frp/servers/{key}/enable` | `frp:write` | Enable or disable frp server |
| PUT | `/api/frp/servers-order` | `frp:write` | Reorder frp server |
| PUT | `/api/frp/servers-enable` | `frp:write` | Enable or disable in bulk: frp server |
| POST | `/api/frp/servers-delete` | `frp:write` | Delete in bulk: frp server |
| PUT | `/api/frp/servers-group` | `frp:write` | Set group in bulk: frp server |
| GET | `/api/frp/servers/{key}/secrets` | `frp:write` | View secrets in plain text |
| GET | `/api/frp/proxies` | `frp:read` | List frp proxies |
| POST | `/api/frp/proxies` | `frp:write` | Create frp proxies |
| POST | `/api/frp/proxies/{key}/copy` | `frp:write` | Duplicate frp proxies |
| PUT | `/api/frp/proxies/{key}` | `frp:write` | Update frp proxies |
| DELETE | `/api/frp/proxies/{key}` | `frp:write` | Delete frp proxies |
| PUT | `/api/frp/proxies/{key}/enable` | `frp:write` | Enable or disable frp proxies |
| PUT | `/api/frp/proxies-order` | `frp:write` | Reorder frp proxies |
| PUT | `/api/frp/proxies-enable` | `frp:write` | Enable or disable in bulk: frp proxies |
| POST | `/api/frp/proxies-delete` | `frp:write` | Delete in bulk: frp proxies |
| PUT | `/api/frp/proxies-group` | `frp:write` | Set group in bulk: frp proxies |
| GET | `/api/frp/proxies/{key}/secrets` | `frp:write` | View secrets in plain text |
| POST | `/api/frp/import` | `frp:write` | Import an existing frpc / frps configuration (legacy ini and new toml are supported); preview only when apply is false |
| GET | `/api/frp/status` | `frp:read` | Read the status of all enabled instances (frpc proxy status and frps summary) |
| GET | `/api/frp/servers/{key}/status` | `frp:read` | Read the proxies, clients and connection sources of an frps instance |
| GET | `/api/frp/install` | `frp:read` | View the install info and progress of a managed program |
| POST | `/api/frp/install` | `frp:write` | Install or update a managed program online |
| POST | `/api/frp/install/check` | `frp:write` | Check a managed program for updates |
| POST | `/api/frp/install/rollback` | `frp:write` | Switch to a saved previous version |
| DELETE | `/api/frp/install` | `frp:write` | Uninstall a managed program |
| DELETE | `/api/frp/install/backups/{id}` | `frp:write` | Delete a saved previous version |
| POST | `/api/frp/clients/{key}/restart` | `frp:write` | Restart frpc instance |
| POST | `/api/frp/servers/{key}/restart` | `frp:write` | Restart frps instance |
| GET | `/api/frp/settings` | `frp:read` | Get program paths and versions |
| PUT | `/api/frp/settings` | `frp:write` | Save program paths |
| POST | `/api/frp/reset` | `frp:write` | Restore the module default settings |

## Cloudflare Tunnel

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/cloudflared/logs` | `cloudflared:read` | View module runtime logs |
| GET | `/api/cloudflared/logs/sources` | `cloudflared:read` | List all sources of module logs |
| GET | `/api/cloudflared/logs/export` | `cloudflared:read` | Export module logs |
| GET | `/api/cloudflared/logs/context` | `cloudflared:read` | View the context of a module log entry |
| GET | `/api/cloudflared/logs/stats` | `cloudflared:read` | Module log anomaly overview |
| GET | `/api/cloudflared/logs/debug` | `cloudflared:read` | View temporary debug status of module logs |
| POST | `/api/cloudflared/logs/debug` | `cloudflared:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/cloudflared/logs/debug` | `cloudflared:write` | End temporary debugging of module logs |
| DELETE | `/api/cloudflared/logs` | `cloudflared:write` | Clear module runtime logs |
| GET | `/api/cloudflared/tunnels` | `cloudflared:read` | List Cloudflare Tunnel |
| POST | `/api/cloudflared/tunnels` | `cloudflared:write` | Create Cloudflare Tunnel |
| POST | `/api/cloudflared/tunnels/{key}/copy` | `cloudflared:write` | Duplicate Cloudflare Tunnel |
| PUT | `/api/cloudflared/tunnels/{key}` | `cloudflared:write` | Update Cloudflare Tunnel |
| DELETE | `/api/cloudflared/tunnels/{key}` | `cloudflared:write` | Delete Cloudflare Tunnel |
| PUT | `/api/cloudflared/tunnels/{key}/enable` | `cloudflared:write` | Enable or disable Cloudflare Tunnel |
| PUT | `/api/cloudflared/tunnels-order` | `cloudflared:write` | Reorder Cloudflare Tunnel |
| PUT | `/api/cloudflared/tunnels-enable` | `cloudflared:write` | Enable or disable in bulk: Cloudflare Tunnel |
| POST | `/api/cloudflared/tunnels-delete` | `cloudflared:write` | Delete in bulk: Cloudflare Tunnel |
| PUT | `/api/cloudflared/tunnels-group` | `cloudflared:write` | Set group in bulk: Cloudflare Tunnel |
| GET | `/api/cloudflared/tunnels/{key}/secrets` | `cloudflared:write` | View secrets in plain text |
| POST | `/api/cloudflared/tunnels/{key}/restart` | `cloudflared:write` | Restart a Cloudflare Tunnel |
| GET | `/api/cloudflared/tunnels/{key}/ingress` | `cloudflared:read` | Read the routes of a token tunnel |
| PUT | `/api/cloudflared/tunnels/{key}/ingress` | `cloudflared:write` | Save the routes of a token tunnel |
| GET | `/api/cloudflared/settings` | `cloudflared:read` | Read Cloudflare Tunnel settings |
| PUT | `/api/cloudflared/settings` | `cloudflared:write` | Save Cloudflare Tunnel settings |
| GET | `/api/cloudflared/install` | `cloudflared:read` | View the install info and progress of a managed program |
| POST | `/api/cloudflared/install` | `cloudflared:write` | Install or update a managed program online |
| POST | `/api/cloudflared/install/check` | `cloudflared:write` | Check a managed program for updates |
| POST | `/api/cloudflared/install/rollback` | `cloudflared:write` | Switch to a saved previous version |
| DELETE | `/api/cloudflared/install` | `cloudflared:write` | Uninstall a managed program |
| DELETE | `/api/cloudflared/install/backups/{id}` | `cloudflared:write` | Delete a saved previous version |
| POST | `/api/cloudflared/reset` | `cloudflared:write` | Restore the module default settings |

## SSL certificate

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/ssl/logs` | `ssl:read` | View module runtime logs |
| GET | `/api/ssl/logs/sources` | `ssl:read` | List all sources of module logs |
| GET | `/api/ssl/logs/export` | `ssl:read` | Export module logs |
| GET | `/api/ssl/logs/context` | `ssl:read` | View the context of a module log entry |
| GET | `/api/ssl/logs/stats` | `ssl:read` | Module log anomaly overview |
| GET | `/api/ssl/logs/debug` | `ssl:read` | View temporary debug status of module logs |
| POST | `/api/ssl/logs/debug` | `ssl:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/ssl/logs/debug` | `ssl:write` | End temporary debugging of module logs |
| DELETE | `/api/ssl/logs` | `ssl:write` | Clear module runtime logs |
| GET | `/api/ssl/certs` | `ssl:read` | List Certificate |
| POST | `/api/ssl/certs` | `ssl:write` | Create Certificate |
| POST | `/api/ssl/certs/{key}/copy` | `ssl:write` | Duplicate Certificate |
| PUT | `/api/ssl/certs/{key}` | `ssl:write` | Update Certificate |
| DELETE | `/api/ssl/certs/{key}` | `ssl:write` | Delete Certificate |
| PUT | `/api/ssl/certs/{key}/enable` | `ssl:write` | Enable or disable Certificate |
| PUT | `/api/ssl/certs-order` | `ssl:write` | Reorder Certificate |
| PUT | `/api/ssl/certs-enable` | `ssl:write` | Enable or disable in bulk: Certificate |
| POST | `/api/ssl/certs-delete` | `ssl:write` | Delete in bulk: Certificate |
| PUT | `/api/ssl/certs-group` | `ssl:write` | Set group in bulk: Certificate |
| GET | `/api/ssl/certs/{key}/secrets` | `ssl:write` | View secrets in plain text |
| POST | `/api/ssl/certs/{key}/renew` | `ssl:write` | Issue or renew a certificate immediately |
| GET | `/api/ssl/certs/{key}/download` | `ssl:write` | Download certificate and private key |
| POST | `/api/ssl/certs/{key}/deploy` | `ssl:write` | Deploy a certificate now |
| POST | `/api/ssl/test-script` | `ssl:write` | Run the certificate change script once with (possibly unsaved) mapping settings; returns the variable values, exit code and output |
| GET | `/api/ssl/deploy-targets` | `ssl:read` | List available deployment targets |
| GET | `/api/ssl/fnos-certs` | `ssl:read` | List fnOS system certificates |
| GET | `/api/ssl/providers` | `ssl:read` | List supported DNS validation providers |
| GET | `/api/ssl/settings` | `ssl:read` | Read certificate global settings |
| PUT | `/api/ssl/settings` | `ssl:write` | Save certificate global settings |

## WAF firewall

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/waf/logs` | `waf:read` | View module runtime logs |
| GET | `/api/waf/logs/sources` | `waf:read` | List all sources of module logs |
| GET | `/api/waf/logs/export` | `waf:read` | Export module logs |
| GET | `/api/waf/logs/context` | `waf:read` | View the context of a module log entry |
| GET | `/api/waf/logs/stats` | `waf:read` | Module log anomaly overview |
| GET | `/api/waf/logs/debug` | `waf:read` | View temporary debug status of module logs |
| POST | `/api/waf/logs/debug` | `waf:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/waf/logs/debug` | `waf:write` | End temporary debugging of module logs |
| DELETE | `/api/waf/logs` | `waf:write` | Clear module runtime logs |
| GET | `/api/waf/instances` | `waf:read` | List WAF instance |
| POST | `/api/waf/instances` | `waf:write` | Create WAF instance |
| POST | `/api/waf/instances/{key}/copy` | `waf:write` | Duplicate WAF instance |
| PUT | `/api/waf/instances/{key}` | `waf:write` | Update WAF instance |
| DELETE | `/api/waf/instances/{key}` | `waf:write` | Delete WAF instance |
| PUT | `/api/waf/instances/{key}/enable` | `waf:write` | Enable or disable WAF instance |
| PUT | `/api/waf/instances-order` | `waf:write` | Reorder WAF instance |
| PUT | `/api/waf/instances-enable` | `waf:write` | Enable or disable in bulk: WAF instance |
| POST | `/api/waf/instances-delete` | `waf:write` | Delete in bulk: WAF instance |
| PUT | `/api/waf/instances-group` | `waf:write` | Set group in bulk: WAF instance |
| POST | `/api/waf/safeline/test` | `waf:write` | Test the SafeLine detection engine |
| GET | `/api/waf/crs` | `waf:read` | List OWASP CRS rule files |
| GET | `/api/waf/crs/{file}` | `waf:read` | Read a CRS rule file |

## Web service

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/webservice/logs` | `webservice:read` | View module runtime logs |
| GET | `/api/webservice/logs/sources` | `webservice:read` | List all sources of module logs |
| GET | `/api/webservice/logs/export` | `webservice:read` | Export module logs |
| GET | `/api/webservice/logs/context` | `webservice:read` | View the context of a module log entry |
| GET | `/api/webservice/logs/stats` | `webservice:read` | Module log anomaly overview |
| GET | `/api/webservice/logs/debug` | `webservice:read` | View temporary debug status of module logs |
| POST | `/api/webservice/logs/debug` | `webservice:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/webservice/logs/debug` | `webservice:write` | End temporary debugging of module logs |
| DELETE | `/api/webservice/logs` | `webservice:write` | Clear module runtime logs |
| GET | `/api/webservice/listeners` | `webservice:read` | List Web service listening |
| POST | `/api/webservice/listeners` | `webservice:write` | Create Web service listening |
| POST | `/api/webservice/listeners/{key}/copy` | `webservice:write` | Duplicate Web service listening |
| PUT | `/api/webservice/listeners/{key}` | `webservice:write` | Update Web service listening |
| DELETE | `/api/webservice/listeners/{key}` | `webservice:write` | Delete Web service listening |
| PUT | `/api/webservice/listeners/{key}/enable` | `webservice:write` | Enable or disable Web service listening |
| PUT | `/api/webservice/listeners-order` | `webservice:write` | Reorder Web service listening |
| PUT | `/api/webservice/listeners-enable` | `webservice:write` | Enable or disable in bulk: Web service listening |
| POST | `/api/webservice/listeners-delete` | `webservice:write` | Delete in bulk: Web service listening |
| GET | `/api/webservice/iplists` | `webservice:read` | List subscribed IP lists |
| POST | `/api/webservice/iplists` | `webservice:write` | Create Subscribed IP list |
| POST | `/api/webservice/iplists/{key}/copy` | `webservice:write` | Duplicate Subscribed IP list |
| PUT | `/api/webservice/iplists/{key}` | `webservice:write` | Update Subscribed IP list |
| DELETE | `/api/webservice/iplists/{key}` | `webservice:write` | Delete Subscribed IP list |
| PUT | `/api/webservice/iplists/{key}/enable` | `webservice:write` | Enable or disable Subscribed IP list |
| PUT | `/api/webservice/iplists-order` | `webservice:write` | Reorder Subscribed IP list |
| PUT | `/api/webservice/iplists-enable` | `webservice:write` | Enable or disable in bulk: Subscribed IP list |
| POST | `/api/webservice/iplists-delete` | `webservice:write` | Delete in bulk: Subscribed IP list |
| POST | `/api/webservice/iplists/{key}/refresh` | `webservice:write` | Refresh a subscribed IP list now |
| GET | `/api/webservice/errorpages` | `webservice:read` | List custom error pages (without page content) |
| POST | `/api/webservice/errorpages` | `webservice:write` | Add a custom error page: an uploaded page is sanitized before saving; for a file page the file is checked for availability |
| GET | `/api/webservice/errorpages/{key}` | `webservice:read` | Read a custom error page (including page content) |
| PUT | `/api/webservice/errorpages/{key}` | `webservice:write` | Edit a custom error page |
| DELETE | `/api/webservice/errorpages/{key}` | `webservice:write` | Delete a custom error page (rejected while sites still use it) |
| POST | `/api/webservice/errorpages/check` | `webservice:write` | Check a page for safety and usability and generate a preview without saving |
| GET | `/api/webservice/errorpages/styles` | `webservice:read` | Preview of the default style and all built-in styles; ?code= sets the status code (default 502) |
| GET | `/api/webservice/errorpages/{key}/preview` | `webservice:read` | Preview of a custom error page; ?code= sets the status code (default 502) |
| GET | `/api/webservice/panels` | `webservice:read` | List Navigation panels |
| POST | `/api/webservice/panels` | `webservice:write` | Create Navigation panels |
| POST | `/api/webservice/panels/{key}/copy` | `webservice:write` | Duplicate Navigation panels |
| PUT | `/api/webservice/panels/{key}` | `webservice:write` | Update Navigation panels |
| DELETE | `/api/webservice/panels/{key}` | `webservice:write` | Delete Navigation panels |
| PUT | `/api/webservice/panels/{key}/enable` | `webservice:write` | Enable or disable Navigation panels |
| PUT | `/api/webservice/panels-order` | `webservice:write` | Reorder Navigation panels |
| PUT | `/api/webservice/panels-enable` | `webservice:write` | Enable or disable in bulk: Navigation panels |
| POST | `/api/webservice/panels-delete` | `webservice:write` | Delete in bulk: Navigation panels |
| PUT | `/api/webservice/panels-group` | `webservice:write` | Set group in bulk: Navigation panels |
| POST | `/api/webservice/panels/preview` | `webservice:write` | Navigation panel preview |
| GET | `/api/webservice/panels/icons` | `webservice:read` | Built-in icons for navigation panels |
| POST | `/api/webservice/panels/sunpanel` | `webservice:write` | Convert Sun-Panel config |
| POST | `/api/webservice/panels/favicon` | `webservice:write` | Fetch a site icon from link addresses: tries each address in order, reads the icons declared in the page and its Web App Manifest, falls back to /favicon.ico, and returns a data:image picture without saving. Addresses must be http/https and contain no variables |
| GET | `/api/webservice/maintenance` | `webservice:read` | List Maintenance plans |
| POST | `/api/webservice/maintenance` | `webservice:write` | Create Maintenance plans |
| POST | `/api/webservice/maintenance/{key}/copy` | `webservice:write` | Duplicate Maintenance plans |
| PUT | `/api/webservice/maintenance/{key}` | `webservice:write` | Update Maintenance plans |
| DELETE | `/api/webservice/maintenance/{key}` | `webservice:write` | Delete Maintenance plans |
| PUT | `/api/webservice/maintenance/{key}/enable` | `webservice:write` | Enable or disable Maintenance plans |
| PUT | `/api/webservice/maintenance-order` | `webservice:write` | Reorder Maintenance plans |
| PUT | `/api/webservice/maintenance-enable` | `webservice:write` | Enable or disable in bulk: Maintenance plans |
| POST | `/api/webservice/maintenance-delete` | `webservice:write` | Delete in bulk: Maintenance plans |
| GET | `/api/webservice/users` | `webservice:read` | Read shared users and the OIDC identity provider |
| PUT | `/api/webservice/users` | `webservice:write` | Save shared users and the OIDC identity provider, set sites in bulk |
| DELETE | `/api/webservice/users/{id}/passkeys/{cred}` | `webservice:write` | Delete a Passkey of a shared user (id is the shared user ID, cred is the Passkey ID); Passkeys can only be registered by the users themselves, administrators can only delete them, for example when a device is lost |
| POST | `/api/webservice/sites/batch` | `webservice:write` | Bulk site operations: enable, disable, delete, add, remove or replace domains, change some options, or move to another listener; changes are saved only if every site passes validation, and nothing changes if any site fails |
| GET | `/api/webservice/cache` | `webservice:read` | Entry count and size of the site's response cache (?listener=&site=) |
| POST | `/api/webservice/cache/purge` | `webservice:write` | Clear the site's response cache: leave path empty to clear everything, otherwise only entries whose path matches (same syntax as cache rule paths, * supported) |
| POST | `/api/webservice/listeners/{key}/ech/rotate` | `webservice:write` | Rotate the listener's ECH key: the new key takes effect immediately and the previous key keeps decrypting; returns the listener view, where ech.configList is the new config to publish in the HTTPS record |
| POST | `/api/webservice/import/nginx` | `webservice:write` | Import nginx config |
| GET | `/api/webservice/settings` | `webservice:read` | Read Web service global settings |
| GET | `/api/webservice/settings/secrets/totp` | `webservice:write` | View the TOTP secrets of shared users in plain text (indexed by username) |
| GET | `/api/webservice/settings/secrets/oauth` | `webservice:write` | View the Client Secrets of third-party logins in plain text (indexed by login method ID) |
| GET | `/api/webservice/settings/secrets/marker` | `webservice:write` | View the auth marker key in plain text (authMarkerKey) |
| POST | `/api/webservice/totp-secret` | `webservice:write` | Generate a new TOTP key for a shared user (not saved; takes effect after saving settings) |
| PUT | `/api/webservice/settings` | `webservice:write` | Save Web service global settings |
| GET | `/api/webservice/stats` | `webservice:read` | Per-minute site statistics (?listener=&site=&minutes=) |
| GET | `/api/webservice/metrics` | `webservice:read` | Metrics in Prometheus text format |
| GET | `/api/webservice/topology` | `webservice:read` | Web Services topology snapshot |
| GET | `/api/webservice/route-match` | `webservice:read` | Request route dry run: given an access URL (?url=&method=&listener=&ip=), returns the listener, site, path rule and reason a request would hit; the result comes from the running listeners and matches actual handling, and steps that depend on the visitor address, login state and so on are marked as decided at runtime |
| GET | `/api/webservice/cert-impact` | `webservice:read,ssl:read` | Certificate change impact (?cert=certificate key): lists the site domains currently served over HTTPS by this certificate, and the certificates handshakes would use after it is deleted or disabled (empty when there is no replacement) |
| GET | `/api/webservice/site-templates` | `webservice:read` | Use an existing site as a template: lists the settings a reverse proxy site can carry over (site, same structure as the site configuration), with the key, name, domains, backends, remarks, accounts and passwords, share links, path backends, route by user, outbound proxy, site icon and release-after-login entry removed; omitted lists the fields the site sets but the template does not carry |
| GET | `/api/webservice/visitors` | `webservice:read` | Visitor audit list |
| GET | `/api/webservice/visitors/detail` | `webservice:read` | Audit record of one visitor |
| POST | `/api/webservice/visitors/delete` | `webservice:write` | Delete visitor audit records |
| GET | `/api/webservice/visitors/settings` | `webservice:read` | Read visitor audit settings and storage status |
| PUT | `/api/webservice/visitors/settings` | `webservice:write` | Save visitor audit settings |
| GET | `/api/webservice/topology/replay` | `webservice:read` | Topology replay overview |
| GET | `/api/webservice/topology/replay/frame` | `webservice:read` | Topology replay snapshot at a moment |
| PUT | `/api/webservice/topology/replay/settings` | `webservice:write` | Change topology replay settings |
| GET | `/api/webservice/loginpage` | `webservice:read` | Read the appearance settings of the web authentication pages (sign-in, password change, Passkey management) and the list of built-in styles |
| PUT | `/api/webservice/loginpage` | `webservice:write` | Save the appearance of the web authentication pages: style, accent color, background image, logo, title, description, footer branding and custom CSS |
| POST | `/api/webservice/loginpage/preview` | `webservice:write` | Generate login page previews for an appearance (which may not be saved yet); when styles is empty, the default style and all built-in styles are generated |
| POST | `/api/webservice/diagnose` | `webservice:write` | Site check |
| GET | `/api/webservice/connections` | `webservice:read` | Requests in progress and recently ended long requests of a site (?listener=&site=&q=) |
| POST | `/api/webservice/connections/close` | `webservice:write` | Close a request in progress on a site, optionally banning its source address (banSeconds -1 means permanent) |
| GET | `/api/webservice/bans` | `webservice:read` | Currently banned IPs |
| POST | `/api/webservice/bans` | `webservice:write` | Manually ban an IP (seconds: 0 means 24 hours, -1 means permanent) |
| DELETE | `/api/webservice/bans` | `webservice:write` | Remove a ban (body is {"key": address}) |
| GET | `/api/webservice/geoip` | `webservice:read` | GeoIP database status |
| POST | `/api/webservice/geoip/upload` | `webservice:write` | Upload a GeoIP database (multipart field file, .mmdb) |
| POST | `/api/webservice/geoip/download` | `webservice:write` | Download a GeoIP database (.mmdb) from a URL |
| DELETE | `/api/webservice/geoip` | `webservice:write` | Remove the GeoIP database |
| GET | `/api/webservice/geoip/asn` | `webservice:read` | ASN database status |
| GET | `/api/webservice/geoip/asn/search` | `webservice:read` | Search all ASN numbers and organizations in the loaded ASN database (?q=keyword&ids=list&limit=50) |
| POST | `/api/webservice/geoip/asn/upload` | `webservice:write` | Upload an ASN database (multipart field file, .mmdb) |
| POST | `/api/webservice/geoip/asn/download` | `webservice:write` | Download an ASN database (.mmdb) from a URL |
| DELETE | `/api/webservice/geoip/asn` | `webservice:write` | Remove ASN database |

## Intrusion Prevention

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/guard/logs` | `guard:read` | View module runtime logs |
| GET | `/api/guard/logs/sources` | `guard:read` | List all sources of module logs |
| GET | `/api/guard/logs/export` | `guard:read` | Export module logs |
| GET | `/api/guard/logs/context` | `guard:read` | View the context of a module log entry |
| GET | `/api/guard/logs/stats` | `guard:read` | Module log anomaly overview |
| GET | `/api/guard/logs/debug` | `guard:read` | View temporary debug status of module logs |
| POST | `/api/guard/logs/debug` | `guard:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/guard/logs/debug` | `guard:write` | End temporary debugging of module logs |
| DELETE | `/api/guard/logs` | `guard:write` | Clear module runtime logs |
| GET | `/api/guard/jails` | `guard:read` | List intrusion prevention rule |
| POST | `/api/guard/jails` | `guard:write` | Create intrusion prevention rule |
| POST | `/api/guard/jails/{key}/copy` | `guard:write` | Duplicate intrusion prevention rule |
| PUT | `/api/guard/jails/{key}` | `guard:write` | Update intrusion prevention rule |
| DELETE | `/api/guard/jails/{key}` | `guard:write` | Delete intrusion prevention rule |
| PUT | `/api/guard/jails/{key}/enable` | `guard:write` | Enable or disable intrusion prevention rule |
| PUT | `/api/guard/jails-order` | `guard:write` | Reorder intrusion prevention rule |
| PUT | `/api/guard/jails-enable` | `guard:write` | Enable or disable in bulk: intrusion prevention rule |
| POST | `/api/guard/jails-delete` | `guard:write` | Delete in bulk: intrusion prevention rule |
| PUT | `/api/guard/jails-group` | `guard:write` | Set group in bulk: intrusion prevention rule |
| GET | `/api/guard/presets` | `guard:read` | Jail templates for common services |
| POST | `/api/guard/jails/test` | `guard:write` | Test a jail with samples |
| GET | `/api/guard/status` | `guard:read` | Firewall sync status and environment |
| GET | `/api/guard/settings` | `guard:read` | Global settings |
| PUT | `/api/guard/settings` | `guard:write` | Update global settings |
| GET | `/api/guard/bans` | `guard:read` | Currently banned IPs |
| POST | `/api/guard/bans` | `guard:write` | Ban an IP or network manually (seconds: 0 uses the default duration, -1 means permanent) |
| DELETE | `/api/guard/bans` | `guard:write` | Remove a ban (body is {"key": address}) |
| GET | `/api/guard/firewall/rules` | `guard:read` | Rules Gately wrote to the system firewall (text) |

## Port knocking

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/knock/logs` | `knock:read` | View module runtime logs |
| GET | `/api/knock/logs/sources` | `knock:read` | List all sources of module logs |
| GET | `/api/knock/logs/export` | `knock:read` | Export module logs |
| GET | `/api/knock/logs/context` | `knock:read` | View the context of a module log entry |
| GET | `/api/knock/logs/stats` | `knock:read` | Module log anomaly overview |
| GET | `/api/knock/logs/debug` | `knock:read` | View temporary debug status of module logs |
| POST | `/api/knock/logs/debug` | `knock:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/knock/logs/debug` | `knock:write` | End temporary debugging of module logs |
| DELETE | `/api/knock/logs` | `knock:write` | Clear module runtime logs |
| GET | `/api/knock/rules` | `knock:read` | List Port knocking rules |
| POST | `/api/knock/rules` | `knock:write` | Create Port knocking rules |
| POST | `/api/knock/rules/{key}/copy` | `knock:write` | Duplicate Port knocking rules |
| PUT | `/api/knock/rules/{key}` | `knock:write` | Update Port knocking rules |
| DELETE | `/api/knock/rules/{key}` | `knock:write` | Delete Port knocking rules |
| PUT | `/api/knock/rules/{key}/enable` | `knock:write` | Enable or disable Port knocking rules |
| PUT | `/api/knock/rules-order` | `knock:write` | Reorder Port knocking rules |
| PUT | `/api/knock/rules-enable` | `knock:write` | Enable or disable in bulk: Port knocking rules |
| POST | `/api/knock/rules-delete` | `knock:write` | Delete in bulk: Port knocking rules |
| PUT | `/api/knock/rules-group` | `knock:write` | Set group in bulk: Port knocking rules |
| GET | `/api/knock/rules/{key}/secrets` | `knock:write` | View secrets in plain text |
| GET | `/api/knock/settings` | `knock:read` | Global settings |
| PUT | `/api/knock/settings` | `knock:write` | Update global settings |
| GET | `/api/knock/status` | `knock:read` | Listening, firewall blocking status and currently valid grants |
| DELETE | `/api/knock/grants` | `knock:write` | Revoke a grant (body is {"addr": address, "rule": rule key}; leave rule empty to revoke all grants of that address; write a network grant's address as address/prefix length) |
| GET | `/api/knock/firewall/rules` | `knock:read` | Block rules Gately wrote to the system firewall (text) |

## Wake-on-LAN

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/wol/logs` | `wol:read` | View module runtime logs |
| GET | `/api/wol/logs/sources` | `wol:read` | List all sources of module logs |
| GET | `/api/wol/logs/export` | `wol:read` | Export module logs |
| GET | `/api/wol/logs/context` | `wol:read` | View the context of a module log entry |
| GET | `/api/wol/logs/stats` | `wol:read` | Module log anomaly overview |
| GET | `/api/wol/logs/debug` | `wol:read` | View temporary debug status of module logs |
| POST | `/api/wol/logs/debug` | `wol:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/wol/logs/debug` | `wol:write` | End temporary debugging of module logs |
| DELETE | `/api/wol/logs` | `wol:write` | Clear module runtime logs |
| GET | `/api/wol/devices` | `wol:read` | List Wake a device |
| POST | `/api/wol/devices` | `wol:write,webterminal:write` | Create Wake a device |
| POST | `/api/wol/devices/{key}/copy` | `wol:write,webterminal:write` | Duplicate Wake a device |
| PUT | `/api/wol/devices/{key}` | `wol:write,webterminal:write` | Update Wake a device |
| DELETE | `/api/wol/devices/{key}` | `wol:write` | Delete Wake a device |
| PUT | `/api/wol/devices/{key}/enable` | `wol:write` | Enable or disable Wake a device |
| PUT | `/api/wol/devices-order` | `wol:write` | Reorder Wake a device |
| PUT | `/api/wol/devices-enable` | `wol:write` | Enable or disable in bulk: Wake a device |
| POST | `/api/wol/devices-delete` | `wol:write` | Delete in bulk: Wake a device |
| PUT | `/api/wol/devices-group` | `wol:write` | Set group in bulk: Wake a device |
| GET | `/api/wol/devices/{key}/secrets` | `wol:write` | View secrets in plain text |
| POST | `/api/wol/devices/{key}/wake` | `wol:write` | Send a Wake-on-LAN magic packet to a device |
| POST | `/api/wol/devices/{key}/shutdown` | `wol:write,webterminal:write` | Remote shutdown (the agent method can also restart and sleep) |
| GET | `/api/wol/agents` | `wol:read` | Agent connection info, indexed by device key |
| POST | `/api/wol/devices/{key}/agent-token` | `wol:write` | Regenerate the agent token; connected agents will be disconnected |
| GET | `/api/wol/agent-script/{name}` | `wol:read` | Download the agent script (gately-agent.sh or gately-agent.ps1) |
| GET | `/api/wol/agent-scripts` | `wol:read` | SHA-256 of the agent scripts, keyed by file name; install commands use it to verify the downloaded script |
| GET | `/api/wol/status` | `wol:read` | View device online status |
| GET | `/api/wol/ssh-targets` | `wol:read,webterminal:read` | List SSH connections usable for remote shutdown |
| GET | `/api/wol/bemfa` | `wol:read` | Bemfa settings and connection status |
| GET | `/api/wol/bemfa/secrets` | `wol:write` | Show Bemfa private key |
| PUT | `/api/wol/bemfa` | `wol:write` | Update Bemfa settings |
| POST | `/api/wol/public/agent/poll` | Login-free | Wake-on-LAN agent long poll for commands |
| POST | `/api/wol/public/agent/ack` | Login-free | Wake-on-LAN agent acknowledges a command or reports its result |
| GET | `/api/wol/public/agent/{name}` | Login-free | Download a Wake-on-LAN agent script |
| POST | `/api/wol/public/agent/{name}` | Login-free | Download a Wake-on-LAN agent script |

## Web terminal

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/webterminal/logs` | `webterminal:read` | View module runtime logs |
| GET | `/api/webterminal/logs/sources` | `webterminal:read` | List all sources of module logs |
| GET | `/api/webterminal/logs/export` | `webterminal:read` | Export module logs |
| GET | `/api/webterminal/logs/context` | `webterminal:read` | View the context of a module log entry |
| GET | `/api/webterminal/logs/stats` | `webterminal:read` | Module log anomaly overview |
| GET | `/api/webterminal/logs/debug` | `webterminal:read` | View temporary debug status of module logs |
| POST | `/api/webterminal/logs/debug` | `webterminal:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/webterminal/logs/debug` | `webterminal:write` | End temporary debugging of module logs |
| DELETE | `/api/webterminal/logs` | `webterminal:write` | Clear module runtime logs |
| GET | `/api/webterminal/connections` | `webterminal:read` | List Terminal connection |
| POST | `/api/webterminal/connections` | `webterminal:write` | Create Terminal connection |
| POST | `/api/webterminal/connections/{key}/copy` | `webterminal:write` | Duplicate Terminal connection |
| PUT | `/api/webterminal/connections/{key}` | `webterminal:write` | Update Terminal connection |
| DELETE | `/api/webterminal/connections/{key}` | `webterminal:write` | Delete Terminal connection |
| PUT | `/api/webterminal/connections/{key}/enable` | `webterminal:write` | Enable or disable Terminal connection |
| PUT | `/api/webterminal/connections-order` | `webterminal:write` | Reorder Terminal connection |
| PUT | `/api/webterminal/connections-enable` | `webterminal:write` | Enable or disable in bulk: Terminal connection |
| POST | `/api/webterminal/connections-delete` | `webterminal:write` | Delete in bulk: Terminal connection |
| PUT | `/api/webterminal/connections-group` | `webterminal:write` | Set group in bulk: Terminal connection |
| GET | `/api/webterminal/connections/{key}/secrets` | `webterminal:write` | View secrets in plain text |
| DELETE | `/api/webterminal/connections/{key}/hostkey` | `webterminal:write` | Clear the recorded host key |
| POST | `/api/webterminal/connections/{key}/test` | `webterminal:write` | Test a saved connection |
| POST | `/api/webterminal/connections/test` | `webterminal:write` | Test temporary connection parameters |
| PUT | `/api/webterminal/connections/{key}/quickaccess` | `webterminal:write` | Set the quick access for a connection |
| GET | `/api/webterminal/credentials` | `webterminal:read` | List Terminal credential preset |
| POST | `/api/webterminal/credentials` | `webterminal:write` | Create Terminal credential preset |
| POST | `/api/webterminal/credentials/{key}/copy` | `webterminal:write` | Duplicate Terminal credential preset |
| PUT | `/api/webterminal/credentials/{key}` | `webterminal:write` | Update Terminal credential preset |
| DELETE | `/api/webterminal/credentials/{key}` | `webterminal:write` | Delete Terminal credential preset |
| PUT | `/api/webterminal/credentials/{key}/enable` | `webterminal:write` | Enable or disable Terminal credential preset |
| PUT | `/api/webterminal/credentials-order` | `webterminal:write` | Reorder Terminal credential preset |
| PUT | `/api/webterminal/credentials-enable` | `webterminal:write` | Enable or disable in bulk: Terminal credential preset |
| POST | `/api/webterminal/credentials-delete` | `webterminal:write` | Delete in bulk: Terminal credential preset |
| GET | `/api/webterminal/credentials/{key}/secrets` | `webterminal:write` | View secrets in plain text |
| GET | `/api/webterminal/connections/{key}/ws` | `webterminal:write` | Open a terminal session (WebSocket) |
| GET | `/api/webterminal/sessions/{id}/ws` | `webterminal:write` | Attach to an existing terminal session (WebSocket) |
| GET | `/api/webterminal/sessions` | `webterminal:read` | List terminal sessions |
| GET | `/api/webterminal/sessions/{id}` | `webterminal:read` | View terminal session details |
| PUT | `/api/webterminal/sessions/{id}/remark` | `webterminal:write` | Modify the note of a terminal session |
| GET | `/api/webterminal/sessions/{id}/stats` | `webterminal:read` | View terminal session statistics |
| DELETE | `/api/webterminal/sessions/{id}` | `webterminal:write` | Close a terminal session |
| GET | `/api/webterminal/security` | Login sessions only | View terminal security settings status |
| POST | `/api/webterminal/security/agreement` | Login sessions only | Accept the terminal user agreement |
| POST | `/api/webterminal/security/2fa/setup` | Login sessions only | Generate a terminal two-factor secret |
| POST | `/api/webterminal/security/2fa/enable` | Login sessions only | Enable terminal two-factor authentication |
| POST | `/api/webterminal/security/2fa/disable` | Login sessions only | Disable terminal two-factor authentication |
| POST | `/api/webterminal/security/verify2fa` | Login sessions only | Verify a terminal two-factor code |
| GET | `/api/webterminal/security/check2fa` | Login sessions only | Check whether terminal two-factor verification has passed |
| GET | `/api/webterminal/sftp/{key}/list` | `webterminal:write` | List a remote directory |
| GET | `/api/webterminal/sftp/{key}/read` | `webterminal:write` | Read a remote file |
| POST | `/api/webterminal/sftp/{key}/write` | `webterminal:write` | Write a remote file |
| POST | `/api/webterminal/sftp/{key}/upload` | `webterminal:write` | Upload a file to a remote host |
| POST | `/api/webterminal/sftp/{key}/mkdir` | `webterminal:write` | Create a remote directory |
| POST | `/api/webterminal/sftp/{key}/touch` | `webterminal:write` | Create an empty remote file |
| POST | `/api/webterminal/sftp/{key}/rename` | `webterminal:write` | Rename or move a remote file |
| POST | `/api/webterminal/sftp/{key}/copy` | `webterminal:write` | Copy a remote file |
| POST | `/api/webterminal/sftp/{key}/chmod` | `webterminal:write` | Change remote file permissions |
| DELETE | `/api/webterminal/sftp/{key}/remove` | `webterminal:write` | Delete a remote file |
| POST | `/api/webterminal/sftp/{key}/compress` | `webterminal:write` | Compress files on a remote host |
| POST | `/api/webterminal/sftp/{key}/decompress` | `webterminal:write` | Extract files on a remote host |
| GET | `/api/webterminal/sftp/{key}/preview-archive` | `webterminal:write` | Preview the contents of a remote archive |
| GET | `/api/webterminal/settings` | `webterminal:read` | Read Web terminal settings |
| PUT | `/api/webterminal/settings` | `webterminal:write` | Save Web terminal settings |
| GET | `/api/webterminal/shells` | `webterminal:read` | List the shells available on this machine |
| GET | `/api/webterminal/globalshortcuts` | `webterminal:read` | Read global quick commands |
| PUT | `/api/webterminal/globalshortcuts` | `webterminal:write` | Save global quick commands |
| GET | `/api/webterminal/splitlayout` | `webterminal:read` | Read split-pane layout |
| PUT | `/api/webterminal/splitlayout` | `webterminal:write` | Save split-pane layout |
| DELETE | `/api/webterminal/splitlayout` | `webterminal:write` | Clear split-pane layout |

## Scheduled task

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/cron/logs` | `cron:read` | View module runtime logs |
| GET | `/api/cron/logs/sources` | `cron:read` | List all sources of module logs |
| GET | `/api/cron/logs/export` | `cron:read` | Export module logs |
| GET | `/api/cron/logs/context` | `cron:read` | View the context of a module log entry |
| GET | `/api/cron/logs/stats` | `cron:read` | Module log anomaly overview |
| GET | `/api/cron/logs/debug` | `cron:read` | View temporary debug status of module logs |
| POST | `/api/cron/logs/debug` | `cron:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/cron/logs/debug` | `cron:write` | End temporary debugging of module logs |
| DELETE | `/api/cron/logs` | `cron:write` | Clear module runtime logs |
| GET | `/api/cron/tasks` | `cron:read` | List Scheduled task |
| POST | `/api/cron/tasks` | `cron:write` | Create Scheduled task |
| POST | `/api/cron/tasks/{key}/copy` | `cron:write` | Duplicate Scheduled task |
| PUT | `/api/cron/tasks/{key}` | `cron:write` | Update Scheduled task |
| DELETE | `/api/cron/tasks/{key}` | `cron:write` | Delete Scheduled task |
| PUT | `/api/cron/tasks/{key}/enable` | `cron:write` | Enable or disable Scheduled task |
| PUT | `/api/cron/tasks-order` | `cron:write` | Reorder Scheduled task |
| PUT | `/api/cron/tasks-enable` | `cron:write` | Enable or disable in bulk: Scheduled task |
| POST | `/api/cron/tasks-delete` | `cron:write` | Delete in bulk: Scheduled task |
| PUT | `/api/cron/tasks-group` | `cron:write` | Set group in bulk: Scheduled task |
| POST | `/api/cron/tasks/{key}/run` | `cron:write` | Run a scheduled task immediately |
| POST | `/api/cron/test` | Login sessions only | Run a (possibly unsaved) task once as a test (not recorded in history, no retries); returns the variable values and the request and response or the command output |
| POST | `/api/cron/parse` | `cron:write` | Parse and preview a Cron expression |

## Docker management

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/docker/logs` | `docker:read` | View module runtime logs |
| GET | `/api/docker/logs/sources` | `docker:read` | List all sources of module logs |
| GET | `/api/docker/logs/export` | `docker:read` | Export module logs |
| GET | `/api/docker/logs/context` | `docker:read` | View the context of a module log entry |
| GET | `/api/docker/logs/stats` | `docker:read` | Module log anomaly overview |
| GET | `/api/docker/logs/debug` | `docker:read` | View temporary debug status of module logs |
| POST | `/api/docker/logs/debug` | `docker:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/docker/logs/debug` | `docker:write` | End temporary debugging of module logs |
| DELETE | `/api/docker/logs` | `docker:write` | Clear module runtime logs |
| GET | `/api/docker/tasks` | `docker:read` | List background tasks |
| GET | `/api/docker/tasks/{id}` | `docker:read` | View background task progress and output |
| POST | `/api/docker/tasks/{id}/cancel` | `docker:write` | Cancel a running background task |
| DELETE | `/api/docker/tasks` | `docker:write` | Clean up finished background tasks |
| GET | `/api/docker/images` | `docker:read` | List images |
| POST | `/api/docker/images/pull` | `docker:write` | Pull an image |
| POST | `/api/docker/images/push` | `docker:write` | Push an image |
| POST | `/api/docker/images/search` | `docker:write` | Search images |
| POST | `/api/docker/images/load` | `docker:write` | Import an image file |
| POST | `/api/docker/images/build` | `docker:write` | Build an image |
| GET | `/api/docker/images/{id}` | `docker:read` | View image details |
| POST | `/api/docker/images/{id}/tag` | `docker:write` | Tag an image |
| DELETE | `/api/docker/images/{id}` | `docker:write` | Delete an image |
| GET | `/api/docker/images/{id}/export` | `docker:write` | Export an image |
| GET | `/api/docker/networks` | `docker:read` | List networks |
| POST | `/api/docker/networks` | `docker:write` | Create a network |
| DELETE | `/api/docker/networks/{id}` | `docker:write` | Delete a network |
| POST | `/api/docker/networks/{id}/connect` | `docker:write` | Connect a container to a network |
| POST | `/api/docker/networks/{id}/disconnect` | `docker:write` | Disconnect a container from a network |
| GET | `/api/docker/volumes` | `docker:read` | List volumes |
| POST | `/api/docker/volumes` | `docker:write` | Create a volume |
| DELETE | `/api/docker/volumes/{name}` | `docker:write` | Delete a volume |
| GET | `/api/docker/volumes/{name}/export` | `docker:write` | Export a volume |
| POST | `/api/docker/volumes/{name}/import` | `docker:write` | Import data into a volume |
| GET | `/api/docker/compose/projects` | `docker:read` | List Compose projects |
| POST | `/api/docker/compose/projects` | `docker:write` | Create a Compose project |
| POST | `/api/docker/compose/{project}/up` | `docker:write` | Start a Compose project |
| POST | `/api/docker/compose/{project}/pull` | `docker:write` | Pull Compose project images |
| POST | `/api/docker/compose/{project}/{action}` | `docker:write` | Run an action on a Compose project |
| GET | `/api/docker/compose/{project}/config` | `docker:write` | Read a Compose file |
| PUT | `/api/docker/compose/{project}/config` | `docker:write` | Save a Compose file |
| GET | `/api/docker/compose/{project}/logs` | `docker:read` | View Compose project logs |
| DELETE | `/api/docker/compose/{project}` | `docker:write` | Delete a Compose project |
| GET | `/api/docker/info` | `docker:read` | View Docker engine info |
| GET | `/api/docker/disk-usage` | `docker:read` | View Docker disk usage |
| POST | `/api/docker/prune` | `docker:write` | Clean up unused Docker resources |
| GET | `/api/docker/settings` | `docker:read` | Read Docker module settings |
| PUT | `/api/docker/settings` | `docker:write` | Save Docker module settings |
| GET | `/api/docker/settings/secrets` | `docker:write` | View registry passwords in plain text (keys are `registry:<registry address>`) |
| GET | `/api/docker/containers` | `docker:read` | List containers |
| POST | `/api/docker/containers` | `docker:write` | Create a container |
| POST | `/api/docker/containers/check-all` | `docker:write` | Check all containers for image updates |
| POST | `/api/docker/containers/upgrade-batch` | `docker:write` | Upgrade containers in bulk |
| POST | `/api/docker/images/upgrade-check` | `docker:write` | Check whether an image has a new version |
| GET | `/api/docker/containers/{id}` | `docker:read` | View container details |
| GET | `/api/docker/containers/{id}/secrets` | `docker:write` | View container environment variables and start command in plain text |
| DELETE | `/api/docker/containers/{id}` | `docker:write` | Delete a container |
| POST | `/api/docker/containers/{id}/edit` | `docker:write` | Modify container configuration and recreate it |
| POST | `/api/docker/containers/{id}/rename` | `docker:write` | Rename a container |
| POST | `/api/docker/containers/{id}/commit` | `docker:write` | Commit a container as an image |
| POST | `/api/docker/containers/{id}/check` | `docker:write` | Check whether a container image has updates |
| POST | `/api/docker/containers/{id}/upgrade` | `docker:write` | Upgrade a container image and recreate the container |
| POST | `/api/docker/containers/{id}/{action}` | `docker:write` | Run an action on a container |
| GET | `/api/docker/containers/{id}/logs` | `docker:read` | View container logs |
| GET | `/api/docker/containers/{id}/stats` | `docker:read` | View container resource usage |
| GET | `/api/docker/containers/{id}/processes` | `docker:read` | View processes inside a container |
| GET | `/api/docker/containers/{id}/files/list` | `docker:write` | List a directory inside a container |
| GET | `/api/docker/containers/{id}/files/read` | `docker:write` | Read a file inside a container |
| GET | `/api/docker/containers/{id}/files/download` | `docker:write` | Download a file from a container |
| POST | `/api/docker/containers/{id}/files/write` | `docker:write` | Write a file inside a container |
| POST | `/api/docker/containers/{id}/files/mkdir` | `docker:write` | Create a directory inside a container |
| POST | `/api/docker/containers/{id}/files/rename` | `docker:write` | Rename a file inside a container |
| POST | `/api/docker/containers/{id}/files/upload` | `docker:write` | Upload a file to a container |
| DELETE | `/api/docker/containers/{id}/files` | `docker:write` | Delete a file inside a container |
| GET | `/api/docker/containers/{id}/exec` | `docker:write` | Open a terminal inside a container (WebSocket) |

## WebDAV Service

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/webdav/logs` | `webdav:read` | View module runtime logs |
| GET | `/api/webdav/logs/sources` | `webdav:read` | List all sources of module logs |
| GET | `/api/webdav/logs/export` | `webdav:read` | Export module logs |
| GET | `/api/webdav/logs/context` | `webdav:read` | View the context of a module log entry |
| GET | `/api/webdav/logs/stats` | `webdav:read` | Module log anomaly overview |
| GET | `/api/webdav/logs/debug` | `webdav:read` | View temporary debug status of module logs |
| POST | `/api/webdav/logs/debug` | `webdav:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/webdav/logs/debug` | `webdav:write` | End temporary debugging of module logs |
| DELETE | `/api/webdav/logs` | `webdav:write` | Clear module runtime logs |
| GET | `/api/webdav/settings` | `webdav:read` | Read WebDAV settings |
| GET | `/api/webdav/settings/secrets` | `webdav:write` | View local user passwords in plain text |
| GET | `/api/webdav/shared-users` | `webdav:read` | Get file service shared users (legacy endpoint) |
| PUT | `/api/webdav/shared-users` | `webdav:write,ftp:write,smb:write` | Save file service shared users (legacy endpoint) |
| PUT | `/api/webdav/settings` | `webdav:write` | Save WebDAV settings |

## FTP service

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/ftp/logs` | `ftp:read` | View module runtime logs |
| GET | `/api/ftp/logs/sources` | `ftp:read` | List all sources of module logs |
| GET | `/api/ftp/logs/export` | `ftp:read` | Export module logs |
| GET | `/api/ftp/logs/context` | `ftp:read` | View the context of a module log entry |
| GET | `/api/ftp/logs/stats` | `ftp:read` | Module log anomaly overview |
| GET | `/api/ftp/logs/debug` | `ftp:read` | View temporary debug status of module logs |
| POST | `/api/ftp/logs/debug` | `ftp:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/ftp/logs/debug` | `ftp:write` | End temporary debugging of module logs |
| DELETE | `/api/ftp/logs` | `ftp:write` | Clear module runtime logs |
| GET | `/api/ftp/settings` | `ftp:read` | Read FTP settings |
| GET | `/api/ftp/settings/secrets` | `ftp:write` | View local user passwords in plain text |
| GET | `/api/ftp/shared-users` | `ftp:read` | Get file service shared users (legacy endpoint) |
| PUT | `/api/ftp/shared-users` | `webdav:write,ftp:write,smb:write` | Save file service shared users (legacy endpoint) |
| PUT | `/api/ftp/settings` | `ftp:write` | Save FTP settings |

## SMB Service

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/smb/logs` | `smb:read` | View module runtime logs |
| GET | `/api/smb/logs/sources` | `smb:read` | List all sources of module logs |
| GET | `/api/smb/logs/export` | `smb:read` | Export module logs |
| GET | `/api/smb/logs/context` | `smb:read` | View the context of a module log entry |
| GET | `/api/smb/logs/stats` | `smb:read` | Module log anomaly overview |
| GET | `/api/smb/logs/debug` | `smb:read` | View temporary debug status of module logs |
| POST | `/api/smb/logs/debug` | `smb:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/smb/logs/debug` | `smb:write` | End temporary debugging of module logs |
| DELETE | `/api/smb/logs` | `smb:write` | Clear module runtime logs |
| GET | `/api/smb/settings` | `smb:read` | Get SMB settings |
| GET | `/api/smb/settings/secrets` | `smb:write` | View local user passwords in plain text |
| GET | `/api/smb/shared-users` | `smb:read` | Get file service shared users (legacy endpoint) |
| PUT | `/api/smb/shared-users` | `webdav:write,ftp:write,smb:write` | Save file service shared users (legacy endpoint) |
| PUT | `/api/smb/settings` | `smb:write` | Save SMB settings |

## File Browser

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/filebrowser/logs` | `filebrowser:read` | View module runtime logs |
| GET | `/api/filebrowser/logs/sources` | `filebrowser:read` | List all sources of module logs |
| GET | `/api/filebrowser/logs/export` | `filebrowser:read` | Export module logs |
| GET | `/api/filebrowser/logs/context` | `filebrowser:read` | View the context of a module log entry |
| GET | `/api/filebrowser/logs/stats` | `filebrowser:read` | Module log anomaly overview |
| GET | `/api/filebrowser/logs/debug` | `filebrowser:read` | View temporary debug status of module logs |
| POST | `/api/filebrowser/logs/debug` | `filebrowser:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/filebrowser/logs/debug` | `filebrowser:write` | End temporary debugging of module logs |
| DELETE | `/api/filebrowser/logs` | `filebrowser:write` | Clear module runtime logs |
| GET | `/api/filebrowser/instances` | `filebrowser:read` | List File Browser instance |
| POST | `/api/filebrowser/instances` | `filebrowser:write` | Create File Browser instance |
| POST | `/api/filebrowser/instances/{key}/copy` | `filebrowser:write` | Duplicate File Browser instance |
| PUT | `/api/filebrowser/instances/{key}` | `filebrowser:write` | Update File Browser instance |
| DELETE | `/api/filebrowser/instances/{key}` | `filebrowser:write` | Delete File Browser instance |
| PUT | `/api/filebrowser/instances/{key}/enable` | `filebrowser:write` | Enable or disable File Browser instance |
| PUT | `/api/filebrowser/instances-order` | `filebrowser:write` | Reorder File Browser instance |
| PUT | `/api/filebrowser/instances-enable` | `filebrowser:write` | Enable or disable in bulk: File Browser instance |
| POST | `/api/filebrowser/instances-delete` | `filebrowser:write` | Delete in bulk: File Browser instance |
| PUT | `/api/filebrowser/instances-group` | `filebrowser:write` | Set group in bulk: File Browser instance |
| GET | `/api/filebrowser/instances/{key}/secrets` | `filebrowser:write` | View secrets in plain text |
| POST | `/api/filebrowser/instances/{key}/restart` | `filebrowser:write` | Restart a File Browser instance |
| GET | `/api/filebrowser/settings` | `filebrowser:read` | Read File Browser program settings |
| PUT | `/api/filebrowser/settings` | `filebrowser:write` | Save File Browser program settings |
| GET | `/api/filebrowser/install` | `filebrowser:read` | View the install info and progress of a managed program |
| POST | `/api/filebrowser/install` | `filebrowser:write` | Install or update a managed program online |
| POST | `/api/filebrowser/install/check` | `filebrowser:write` | Check a managed program for updates |
| POST | `/api/filebrowser/install/rollback` | `filebrowser:write` | Switch to a saved previous version |
| DELETE | `/api/filebrowser/install` | `filebrowser:write` | Uninstall a managed program |
| DELETE | `/api/filebrowser/install/backups/{id}` | `filebrowser:write` | Delete a saved previous version |
| POST | `/api/filebrowser/reset` | `filebrowser:write` | Restore the module default settings |

## Storage Mounts

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/storage/logs` | `storage:read` | View module runtime logs |
| GET | `/api/storage/logs/sources` | `storage:read` | List all sources of module logs |
| GET | `/api/storage/logs/export` | `storage:read` | Export module logs |
| GET | `/api/storage/logs/context` | `storage:read` | View the context of a module log entry |
| GET | `/api/storage/logs/stats` | `storage:read` | Module log anomaly overview |
| GET | `/api/storage/logs/debug` | `storage:read` | View temporary debug status of module logs |
| POST | `/api/storage/logs/debug` | `storage:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/storage/logs/debug` | `storage:write` | End temporary debugging of module logs |
| DELETE | `/api/storage/logs` | `storage:write` | Clear module runtime logs |
| GET | `/api/storage/mounts` | `storage:read` | List Storage Mounts |
| POST | `/api/storage/mounts` | `storage:write` | Create Storage Mounts |
| POST | `/api/storage/mounts/{key}/copy` | `storage:write` | Duplicate Storage Mounts |
| PUT | `/api/storage/mounts/{key}` | `storage:write` | Update Storage Mounts |
| DELETE | `/api/storage/mounts/{key}` | `storage:write` | Delete Storage Mounts |
| PUT | `/api/storage/mounts/{key}/enable` | `storage:write` | Enable or disable Storage Mounts |
| PUT | `/api/storage/mounts-order` | `storage:write` | Reorder Storage Mounts |
| PUT | `/api/storage/mounts-enable` | `storage:write` | Enable or disable in bulk: Storage Mounts |
| POST | `/api/storage/mounts-delete` | `storage:write` | Delete in bulk: Storage Mounts |
| PUT | `/api/storage/mounts-group` | `storage:write` | Set group in bulk: Storage Mounts |
| GET | `/api/storage/mounts/{key}/secrets` | `storage:write` | View secrets in plain text |
| GET | `/api/storage/files/{key}/list` | `storage:write` | List a storage directory |
| GET | `/api/storage/files/{key}/download` | `storage:write` | Download a storage file |
| POST | `/api/storage/files/{key}/upload` | `storage:write` | Upload a file to storage |
| POST | `/api/storage/files/{key}/mkdir` | `storage:write` | Create a storage directory |
| POST | `/api/storage/files/{key}/rename` | `storage:write` | Rename or move a storage file |
| DELETE | `/api/storage/files/{key}` | `storage:write` | Delete a storage file |

## rclone Mounts

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/rclone/logs` | `rclone:read` | View module runtime logs |
| GET | `/api/rclone/logs/sources` | `rclone:read` | List all sources of module logs |
| GET | `/api/rclone/logs/export` | `rclone:read` | Export module logs |
| GET | `/api/rclone/logs/context` | `rclone:read` | View the context of a module log entry |
| GET | `/api/rclone/logs/stats` | `rclone:read` | Module log anomaly overview |
| GET | `/api/rclone/logs/debug` | `rclone:read` | View temporary debug status of module logs |
| POST | `/api/rclone/logs/debug` | `rclone:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/rclone/logs/debug` | `rclone:write` | End temporary debugging of module logs |
| DELETE | `/api/rclone/logs` | `rclone:write` | Clear module runtime logs |
| GET | `/api/rclone/mounts` | `rclone:read` | List Entry |
| POST | `/api/rclone/mounts` | `rclone:write` | Create Entry |
| POST | `/api/rclone/mounts/{key}/copy` | `rclone:write` | Duplicate Entry |
| PUT | `/api/rclone/mounts/{key}` | `rclone:write` | Update Entry |
| DELETE | `/api/rclone/mounts/{key}` | `rclone:write` | Delete Entry |
| PUT | `/api/rclone/mounts/{key}/enable` | `rclone:write` | Enable or disable Entry |
| PUT | `/api/rclone/mounts-order` | `rclone:write` | Reorder Entry |
| PUT | `/api/rclone/mounts-enable` | `rclone:write` | Enable or disable in bulk: Entry |
| POST | `/api/rclone/mounts-delete` | `rclone:write` | Delete in bulk: Entry |
| PUT | `/api/rclone/mounts-group` | `rclone:write` | Set group in bulk: Entry |
| GET | `/api/rclone/mounts/{key}/secrets` | `rclone:write` | View secrets in plain text |
| POST | `/api/rclone/mounts/{key}/restart` | `rclone:write` | Restart an rclone mount point |
| GET | `/api/rclone/settings` | `rclone:read` | Read rclone program settings |
| PUT | `/api/rclone/settings` | `rclone:write` | Save rclone program settings |
| GET | `/api/rclone/install` | `rclone:read` | View the install info and progress of a managed program |
| POST | `/api/rclone/install` | `rclone:write` | Install or update a managed program online |
| POST | `/api/rclone/install/check` | `rclone:write` | Check a managed program for updates |
| POST | `/api/rclone/install/rollback` | `rclone:write` | Switch to a saved previous version |
| DELETE | `/api/rclone/install` | `rclone:write` | Uninstall a managed program |
| DELETE | `/api/rclone/install/backups/{id}` | `rclone:write` | Delete a saved previous version |
| POST | `/api/rclone/reset` | `rclone:write` | Restore the module default settings |

## Notification center

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/notify/logs` | `notify:read` | View module runtime logs |
| GET | `/api/notify/logs/sources` | `notify:read` | List all sources of module logs |
| GET | `/api/notify/logs/export` | `notify:read` | Export module logs |
| GET | `/api/notify/logs/context` | `notify:read` | View the context of a module log entry |
| GET | `/api/notify/logs/stats` | `notify:read` | Module log anomaly overview |
| GET | `/api/notify/logs/debug` | `notify:read` | View temporary debug status of module logs |
| POST | `/api/notify/logs/debug` | `notify:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/notify/logs/debug` | `notify:write` | End temporary debugging of module logs |
| DELETE | `/api/notify/logs` | `notify:write` | Clear module runtime logs |
| GET | `/api/notify/channels` | `notify:read` | List Notification channel |
| POST | `/api/notify/channels` | `notify:write` | Create Notification channel |
| POST | `/api/notify/channels/{key}/copy` | `notify:write` | Duplicate Notification channel |
| PUT | `/api/notify/channels/{key}` | `notify:write` | Update Notification channel |
| DELETE | `/api/notify/channels/{key}` | `notify:write` | Delete Notification channel |
| PUT | `/api/notify/channels/{key}/enable` | `notify:write` | Enable or disable Notification channel |
| PUT | `/api/notify/channels-order` | `notify:write` | Reorder Notification channel |
| PUT | `/api/notify/channels-enable` | `notify:write` | Enable or disable in bulk: Notification channel |
| POST | `/api/notify/channels-delete` | `notify:write` | Delete in bulk: Notification channel |
| PUT | `/api/notify/channels-group` | `notify:write` | Set group in bulk: Notification channel |
| GET | `/api/notify/channels/{key}/secrets` | `notify:write` | View secrets in plain text |
| GET | `/api/notify/rules` | `notify:read` | List Notification rule |
| POST | `/api/notify/rules` | `notify:write` | Create Notification rule |
| POST | `/api/notify/rules/{key}/copy` | `notify:write` | Duplicate Notification rule |
| PUT | `/api/notify/rules/{key}` | `notify:write` | Update Notification rule |
| DELETE | `/api/notify/rules/{key}` | `notify:write` | Delete Notification rule |
| PUT | `/api/notify/rules/{key}/enable` | `notify:write` | Enable or disable Notification rule |
| PUT | `/api/notify/rules-order` | `notify:write` | Reorder Notification rule |
| PUT | `/api/notify/rules-enable` | `notify:write` | Enable or disable in bulk: Notification rule |
| POST | `/api/notify/rules-delete` | `notify:write` | Delete in bulk: Notification rule |
| PUT | `/api/notify/rules-group` | `notify:write` | Set group in bulk: Notification rule |
| GET | `/api/notify/settings` | `notify:read` | Get notification settings |
| PUT | `/api/notify/settings` | `notify:write` | Save notification settings |
| GET | `/api/notify/event-types` | `notify:read` | Event types that can be subscribed to |
| GET | `/api/notify/history` | `notify:read` | Recent delivery records |
| POST | `/api/notify/channels/{key}/test` | Login sessions only | Send a test notification to a channel |
| POST | `/api/notify/channels/test-webhook` | Login sessions only | Send a test notification with a (possibly unsaved) webhook channel configuration; returns the variable values, the rendered request and the response |
| GET | `/api/notify/pending` | `notify:read` | Pending notifications |
| DELETE | `/api/notify/pending` | `notify:write` | Clear pending notifications |

## ntfy

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/ntfy/logs` | `ntfy:read` | View module runtime logs |
| GET | `/api/ntfy/logs/sources` | `ntfy:read` | List all sources of module logs |
| GET | `/api/ntfy/logs/export` | `ntfy:read` | Export module logs |
| GET | `/api/ntfy/logs/context` | `ntfy:read` | View the context of a module log entry |
| GET | `/api/ntfy/logs/stats` | `ntfy:read` | Module log anomaly overview |
| GET | `/api/ntfy/logs/debug` | `ntfy:read` | View temporary debug status of module logs |
| POST | `/api/ntfy/logs/debug` | `ntfy:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/ntfy/logs/debug` | `ntfy:write` | End temporary debugging of module logs |
| DELETE | `/api/ntfy/logs` | `ntfy:write` | Clear module runtime logs |
| GET | `/api/ntfy/server` | `ntfy:read` | Read the ntfy server configuration and status |
| PUT | `/api/ntfy/server` | `ntfy:write` | Save the ntfy server configuration and start or stop it as needed |
| GET | `/api/ntfy/server/secrets` | `ntfy:write` | Reveal the admin password and access token |
| POST | `/api/ntfy/restart` | `ntfy:write` | Restart the ntfy server |
| GET | `/api/ntfy/settings` | `ntfy:read` | Read ntfy program settings |
| PUT | `/api/ntfy/settings` | `ntfy:write` | Save ntfy program settings |
| GET | `/api/ntfy/install` | `ntfy:read` | View the install info and progress of a managed program |
| POST | `/api/ntfy/install` | `ntfy:write` | Install or update a managed program online |
| POST | `/api/ntfy/install/check` | `ntfy:write` | Check a managed program for updates |
| POST | `/api/ntfy/install/rollback` | `ntfy:write` | Switch to a saved previous version |
| DELETE | `/api/ntfy/install` | `ntfy:write` | Uninstall a managed program |
| DELETE | `/api/ntfy/install/backups/{id}` | `ntfy:write` | Delete a saved previous version |
| POST | `/api/ntfy/reset` | `ntfy:write` | Restore the module default settings |

## Performance

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/perf/logs` | `perf:read` | View module runtime logs |
| GET | `/api/perf/logs/sources` | `perf:read` | List all sources of module logs |
| GET | `/api/perf/logs/export` | `perf:read` | Export module logs |
| GET | `/api/perf/logs/context` | `perf:read` | View the context of a module log entry |
| GET | `/api/perf/logs/stats` | `perf:read` | Module log anomaly overview |
| GET | `/api/perf/logs/debug` | `perf:read` | View temporary debug status of module logs |
| POST | `/api/perf/logs/debug` | `perf:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/perf/logs/debug` | `perf:write` | End temporary debugging of module logs |
| DELETE | `/api/perf/logs` | `perf:write` | Clear module runtime logs |
| GET | `/api/perf/rules` | `perf:read` | List Performance alert rules |
| POST | `/api/perf/rules` | `perf:write` | Create Performance alert rules |
| POST | `/api/perf/rules/{key}/copy` | `perf:write` | Duplicate Performance alert rules |
| PUT | `/api/perf/rules/{key}` | `perf:write` | Update Performance alert rules |
| DELETE | `/api/perf/rules/{key}` | `perf:write` | Delete Performance alert rules |
| PUT | `/api/perf/rules/{key}/enable` | `perf:write` | Enable or disable Performance alert rules |
| PUT | `/api/perf/rules-order` | `perf:write` | Reorder Performance alert rules |
| PUT | `/api/perf/rules-enable` | `perf:write` | Enable or disable in bulk: Performance alert rules |
| POST | `/api/perf/rules-delete` | `perf:write` | Delete in bulk: Performance alert rules |
| PUT | `/api/perf/rules-group` | `perf:write` | Set group in bulk: Performance alert rules |
| GET | `/api/perf/metrics` | `perf:read` | Metrics available for alerts |
| GET | `/api/perf/overview` | `perf:read` | Host and process history (?range=60s|1h|24h) |
| GET | `/api/perf/sites` | `perf:read` | Each site's metrics over roughly the last 60 seconds |
| GET | `/api/perf/alerts` | `perf:read` | Alerts in progress (pending and firing) |
| GET | `/api/perf/processes` | `perf:read` | Managed processes (frpc, tailscaled and so on) with their current and last 60 seconds of resource usage |

## Uptime monitoring

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/uptime/logs` | `uptime:read` | View module runtime logs |
| GET | `/api/uptime/logs/sources` | `uptime:read` | List all sources of module logs |
| GET | `/api/uptime/logs/export` | `uptime:read` | Export module logs |
| GET | `/api/uptime/logs/context` | `uptime:read` | View the context of a module log entry |
| GET | `/api/uptime/logs/stats` | `uptime:read` | Module log anomaly overview |
| GET | `/api/uptime/logs/debug` | `uptime:read` | View temporary debug status of module logs |
| POST | `/api/uptime/logs/debug` | `uptime:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/uptime/logs/debug` | `uptime:write` | End temporary debugging of module logs |
| DELETE | `/api/uptime/logs` | `uptime:write` | Clear module runtime logs |
| GET | `/api/uptime/monitors` | `uptime:read` | List Uptime monitoring targets |
| POST | `/api/uptime/monitors` | Login sessions only | Create Uptime monitoring targets |
| POST | `/api/uptime/monitors/{key}/copy` | Login sessions only | Duplicate Uptime monitoring targets |
| PUT | `/api/uptime/monitors/{key}` | `uptime:write` | Update Uptime monitoring targets |
| DELETE | `/api/uptime/monitors/{key}` | `uptime:write` | Delete Uptime monitoring targets |
| PUT | `/api/uptime/monitors/{key}/enable` | `uptime:write` | Enable or disable Uptime monitoring targets |
| PUT | `/api/uptime/monitors-order` | `uptime:write` | Reorder Uptime monitoring targets |
| PUT | `/api/uptime/monitors-enable` | `uptime:write` | Enable or disable in bulk: Uptime monitoring targets |
| POST | `/api/uptime/monitors-delete` | `uptime:write` | Delete in bulk: Uptime monitoring targets |
| PUT | `/api/uptime/monitors-group` | `uptime:write` | Set group in bulk: Uptime monitoring targets |
| GET | `/api/uptime/windows` | `uptime:read` | List Maintenance window |
| POST | `/api/uptime/windows` | `uptime:write` | Create Maintenance window |
| POST | `/api/uptime/windows/{key}/copy` | `uptime:write` | Duplicate Maintenance window |
| PUT | `/api/uptime/windows/{key}` | `uptime:write` | Update Maintenance window |
| DELETE | `/api/uptime/windows/{key}` | `uptime:write` | Delete Maintenance window |
| PUT | `/api/uptime/windows/{key}/enable` | `uptime:write` | Enable or disable Maintenance window |
| PUT | `/api/uptime/windows-order` | `uptime:write` | Reorder Maintenance window |
| PUT | `/api/uptime/windows-enable` | `uptime:write` | Enable or disable in bulk: Maintenance window |
| POST | `/api/uptime/windows-delete` | `uptime:write` | Delete in bulk: Maintenance window |
| GET | `/api/uptime/settings` | `uptime:read` | Read uptime monitoring settings |
| PUT | `/api/uptime/settings` | `uptime:write` | Save uptime monitoring settings |
| GET | `/api/uptime/status` | `uptime:read` | Overall uptime monitoring status |
| GET | `/api/uptime/monitors/{key}/samples` | `uptime:read` | Sample records of the monitor |
| POST | `/api/uptime/monitors/{key}/check` | `uptime:write` | Check now |
| GET | `/api/uptime/incidents` | `uptime:read` | Recent outage and recovery records |
| POST | `/api/uptime/test` | `uptime:write` | Test once with the unsaved configuration |

## Network diagnostics

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/nettools/logs` | `nettools:read` | View module runtime logs |
| GET | `/api/nettools/logs/sources` | `nettools:read` | List all sources of module logs |
| GET | `/api/nettools/logs/export` | `nettools:read` | Export module logs |
| GET | `/api/nettools/logs/context` | `nettools:read` | View the context of a module log entry |
| GET | `/api/nettools/logs/stats` | `nettools:read` | Module log anomaly overview |
| GET | `/api/nettools/logs/debug` | `nettools:read` | View temporary debug status of module logs |
| POST | `/api/nettools/logs/debug` | `nettools:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/nettools/logs/debug` | `nettools:write` | End temporary debugging of module logs |
| DELETE | `/api/nettools/logs` | `nettools:write` | Clear module runtime logs |
| POST | `/api/nettools/run` | `nettools:write` | Run a diagnostic tool and return a task (tool: ping / traceroute / tcp / dns / speed / scan) |
| GET | `/api/nettools/tasks` | `nettools:read` | Recent diagnostic tasks |
| GET | `/api/nettools/tasks/{id}` | `nettools:read` | Task details and output |
| DELETE | `/api/nettools/tasks/{id}` | `nettools:write` | Cancel a running task, or delete a finished one |
| GET | `/api/nettools/settings` | `nettools:read` | Diagnostic settings |
| PUT | `/api/nettools/settings` | `nettools:write` | Modify the probe blocklist |
| GET | `/api/nettools/networks` | `nettools:read` | Network ranges on this machine that can be used for LAN scanning |

## Configuration backup

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/backup/logs` | `backup:read` | View module runtime logs |
| GET | `/api/backup/logs/sources` | `backup:read` | List all sources of module logs |
| GET | `/api/backup/logs/export` | `backup:read` | Export module logs |
| GET | `/api/backup/logs/context` | `backup:read` | View the context of a module log entry |
| GET | `/api/backup/logs/stats` | `backup:read` | Module log anomaly overview |
| GET | `/api/backup/logs/debug` | `backup:read` | View temporary debug status of module logs |
| POST | `/api/backup/logs/debug` | `backup:write` | Temporarily enable debug level for module logs |
| DELETE | `/api/backup/logs/debug` | `backup:write` | End temporary debugging of module logs |
| DELETE | `/api/backup/logs` | `backup:write` | Clear module runtime logs |
| GET | `/api/backup/targets` | `backup:read` | List Backup destinations |
| POST | `/api/backup/targets` | `backup:write` | Create Backup destinations |
| POST | `/api/backup/targets/{key}/copy` | `backup:write` | Duplicate Backup destinations |
| PUT | `/api/backup/targets/{key}` | `backup:write` | Update Backup destinations |
| DELETE | `/api/backup/targets/{key}` | `backup:write` | Delete Backup destinations |
| PUT | `/api/backup/targets/{key}/enable` | `backup:write` | Enable or disable Backup destinations |
| PUT | `/api/backup/targets-order` | `backup:write` | Reorder Backup destinations |
| PUT | `/api/backup/targets-enable` | `backup:write` | Enable or disable in bulk: Backup destinations |
| POST | `/api/backup/targets-delete` | `backup:write` | Delete in bulk: Backup destinations |
| GET | `/api/backup/settings` | `backup:read` | Backup settings |
| PUT | `/api/backup/settings` | `backup:write` | Modify backup settings (send the placeholder for the passphrase to keep it unchanged) |
| GET | `/api/backup/secrets` | Login sessions only | View secrets in plain text |
| POST | `/api/backup/run` | `backup:write` | Run a backup now |
| GET | `/api/backup/status` | `backup:read` | Latest backup result and next run time |
| GET | `/api/backup/mounts` | `backup:read` | Storage mount points that can serve as backup destinations |
| GET | `/api/backup/mail-channels` | `backup:read` | Email channels usable as backup destinations (from Notifications) |
| GET | `/api/backup/local` | Login sessions only | List of local backup files |
| GET | `/api/backup/local/{name}` | Login sessions only | Download a local backup file |

## DNS provider credentials

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/dnscreds/credentials` | `dnscreds:read` | List DNS provider credentials |
| POST | `/api/dnscreds/credentials` | `dnscreds:write` | Create DNS provider credentials |
| POST | `/api/dnscreds/credentials/{key}/copy` | `dnscreds:write` | Duplicate DNS provider credentials |
| PUT | `/api/dnscreds/credentials/{key}` | `dnscreds:write` | Update a DNS provider credential |
| DELETE | `/api/dnscreds/credentials/{key}` | `dnscreds:write` | Delete a DNS provider credential |
| PUT | `/api/dnscreds/credentials/{key}/enable` | `dnscreds:write` | Enable or disable DNS provider credentials |
| PUT | `/api/dnscreds/credentials-order` | `dnscreds:write` | Reorder DNS provider credentials |
| PUT | `/api/dnscreds/credentials-enable` | `dnscreds:write` | Enable or disable in bulk: DNS provider credentials |
| POST | `/api/dnscreds/credentials-delete` | `dnscreds:write` | Delete in bulk: DNS provider credentials |
| GET | `/api/dnscreds/credentials/{key}/secrets` | `dnscreds:write` | View secrets in plain text |
| GET | `/api/dnscreds/providers` | `dnscreds:read` | List DNS providers |

## File service shared users

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/fileusers` | `fileusers:read` | Get file service shared users |
| PUT | `/api/fileusers` | `fileusers:write` | Save file service shared users |
| GET | `/api/fileusers/secrets` | `fileusers:write` | View shared user passwords in plain text |

## System

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/health` | Login-free | Health check |
| GET | `/api/session` | Any valid token | View the current authenticated identity |
| GET | `/api/status` | `status:read` | View system and module status |
| PUT | `/api/system/server-name` | Login sessions only | Set the server name |
| GET | `/api/system/security` | `system:read` | Get the console security score |
| PUT | `/api/system/security/ack` | Login sessions only | Ignore or restore hardening reminders |
| GET | `/api/logs` | `logs:read` | View system logs |
| GET | `/api/logs/sources` | `logs:read` | List all sources of system logs |
| GET | `/api/logs/export` | `logs:read` | Export system logs |
| GET | `/api/logs/context` | `logs:read` | View the context of a system log entry |
| GET | `/api/logs/multi` | `logs:read` | Query runtime logs across modules |
| GET | `/api/logs/multi/export` | `logs:read` | Export runtime logs across modules |
| GET | `/api/logs/stats` | `logs:read` | System log anomaly overview |
| GET | `/api/logs/storage` | `logs:read` | View storage status of runtime logs |
| GET | `/api/logs/debug` | `logs:read` | View temporary debug status of system logs |
| POST | `/api/logs/debug` | `logs:write` | Temporarily enable debug level for system logs |
| DELETE | `/api/logs/debug` | `logs:write` | End temporary debugging of system logs |
| POST | `/api/logs/redact` | `logs:read` | Redact log snippets |
| GET | `/api/logs/timeline` | `logs:read` | Query the incident timeline |
| GET | `/api/logs/timeline/objects` | `logs:read` | List the objects selectable for the incident timeline |
| GET | `/api/instances` | `instances:read` | Read instance bookmarks |
| PUT | `/api/instances` | `instances:write` | Save instance bookmarks |
| GET | `/api/instances/status` | `instances:read` | Summarize the status of linked instances |
| PUT | `/api/instances/{key}/binding` | Login sessions only | Link an instance with a read-only token |
| DELETE | `/api/instances/{key}/binding` | Login sessions only | Unlink an instance |
| GET | `/api/system/settings` | Login sessions only | Read global settings |
| PUT | `/api/system/settings` | Login sessions only | Save global settings |
| GET | `/api/system/settings/secrets` | Login sessions only | View third-party login Client Secrets in plain text |
| POST | `/api/system/settings/syslog-test` | Login sessions only | Send a syslog test log |
| GET | `/api/system/info` | `status:read` | View system information |
| GET | `/api/system/storage` | `system:read` | View storage usage |
| GET | `/api/system/nettraffic` | `status:read` | Query NIC traffic statistics |
| DELETE | `/api/system/nettraffic` | Login sessions only | Clear NIC traffic statistics |
| GET | `/api/system/update` | `status:read` | Check for new versions and security advisories |
| GET | `/api/system/update/state` | `status:read` | View the result of the last update check |
| POST | `/api/system/upgrade` | Login sessions only | Upgrade online to the latest version |
| GET | `/api/system/upgrade/status` | Login sessions only | Show online upgrade progress |
| POST | `/api/system/upgrade/cancel` | Login sessions only | Cancel online upgrade |
| POST | `/api/system/upgrade/upload` | Login sessions only | Upgrade from an uploaded package |
| GET | `/api/system/backup` | Login sessions only | Download a configuration backup |
| GET | `/api/system/diagnostics` | Login sessions only | Export redacted diagnostics bundle |
| GET | `/api/audit` | Login sessions only | Query the audit log |
| GET | `/api/metrics` | `metrics:read` | Global Prometheus metrics |
| GET | `/api/history` | Login sessions only | List configuration history versions |
| GET | `/api/history/{name}/{id}/diff` | Login sessions only | Compare a history version with the current configuration |
| GET | `/api/history/{name}/{id}/changes` | Login sessions only | Object-level changes of rolling back to a historical version |
| POST | `/api/history/{name}/{id}/restore` | Login sessions only | Roll a configuration back to a history version |
| POST | `/api/system/restore` | Login sessions only | Restore configuration from a backup |
| POST | `/api/system/restore/check` | Login sessions only | Restore pre-check |
| POST | `/api/system/restart` | Login sessions only | Restart Gately |
| GET | `/api/system/confirm` | Login sessions only | View the pending configuration change |
| GET | `/api/system/confirm/connect` | Login sessions only | Confirm the configuration change |
| POST | `/api/system/confirm/rollback` | Login sessions only | Roll back the pending configuration change now |
| POST | `/api/system/changeset/begin` | Login sessions only | Start batch changes |
| POST | `/api/system/changeset/check` | Login sessions only | Check whether batch changes can be applied |
| POST | `/api/system/changeset/apply` | Login sessions only | Apply batch changes |
| POST | `/api/system/changeset/discard` | Login sessions only | Discard batch changes |
| GET | `/api/system/access-path` | Login sessions only | View the current access path |
| GET | `/api/system/refs/{kind}/{key}` | Login sessions only | View the references and change impact of an object |
| POST | `/api/system/access-path/check` | Login sessions only | Check whether a change affects the current access path |
| POST | `/api/system/selfcheck` | Login sessions only | Network and configuration self-check |
| PUT | `/api/system/selfcheck/ignore` | Login sessions only | Ignore or restore a self-check item |
| GET | `/api/system/public-ip` | `status:read` | View public IP addresses |
| POST | `/api/system/public-ip` | Login sessions only | Look up public IP addresses |
| GET | `/api/system/onboarding` | Login sessions only | First-run onboarding status |
| POST | `/api/system/onboarding/dismiss` | Login sessions only | Finish or close the first-run onboarding |
| POST | `/api/system/onboarding/scenes` | Login sessions only | Record the chosen usage scenes |
| POST | `/api/system/onboarding/done` | Login sessions only | Mark a Getting started checklist item as done |
| POST | `/api/system/probe` | Login sessions only | Test whether a backend address is reachable |
| GET | `/api/geoip/lookup` | Any valid token | Look up the location of IP addresses |
| GET | `/api/openapi.json` | Any valid token | Get the OpenAPI description of this API |

## Configuration import

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| POST | `/api/import/lucky` | `import:write` | Import Lucky configuration |

## API token

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| GET | `/api/tokens` | Login sessions only | List API tokens |
| GET | `/api/tokens/scopes` | Login sessions only | List the permission domains that can be granted |
| POST | `/api/tokens` | Login sessions only | Create an API token |
| PUT | `/api/tokens/order` | Login sessions only | Reorder API tokens |
| PUT | `/api/tokens/group` | Login sessions only | Set the group of several API tokens |
| PUT | `/api/tokens/{id}` | Login sessions only | Update an API token's name, group, scopes, expiry and enabled state |
| POST | `/api/tokens/{id}/regenerate` | Login sessions only | Regenerate token plaintext |
| DELETE | `/api/tokens/{id}` | Login sessions only | Delete an API token |

## Account

| Method | Path | Required permission | Description |
| --- | --- | --- | --- |
| PUT | `/api/account` | Login sessions only | Change the administrator username and password |
| POST | `/api/account/sessions/revoke` | Login sessions only | Sign out of all devices |
| PUT | `/api/account/ui-language` | Login sessions only | Record the admin console language |
| GET | `/api/account/ui-theme` | Login sessions only | Read the admin UI theme preferences |
| PUT | `/api/account/ui-theme` | Login sessions only | Save the admin UI theme preferences |
| POST | `/api/account/password-check` | Login sessions only | Pre-check password strength |
| GET | `/api/account/password-login` | Login sessions only | Check whether password login is turned off |
| PUT | `/api/account/password-login` | Login sessions only | Turn administrator password login off or on |
| GET | `/api/account/passkeys` | Login sessions only | List registered Passkeys |
| POST | `/api/account/passkeys/begin` | Login sessions only | Start Passkey registration |
| POST | `/api/account/passkeys` | Login sessions only | Finish Passkey registration |
| DELETE | `/api/account/passkeys/{id}` | Login sessions only | Delete a Passkey |
| GET | `/api/account/users` | Login sessions only | List read-only accounts |
| POST | `/api/account/users` | Login sessions only | Create a read-only account |
| PUT | `/api/account/users/{name}` | Login sessions only | Reset a read-only account's password |
| DELETE | `/api/account/users/{name}` | Login sessions only | Delete a read-only account |
| GET | `/api/account/totp` | Login sessions only | View two-factor authentication status |
| POST | `/api/account/totp/setup` | Login sessions only | Generate a two-factor secret |
| POST | `/api/account/totp/enable` | Login sessions only | Enable two-factor authentication |
| POST | `/api/account/totp/disable` | Login sessions only | Disable two-factor authentication |

## Data structures

### app.healthResp

| Field | Type |
| --- | --- |
| `status` | string |

### backup.LocalFile

| Field | Type |
| --- | --- |
| `modTime` | Time (RFC 3339) |
| `name` | string |
| `size` | integer |

### backup.Result

| Field | Type |
| --- | --- |
| `error` | string |
| `file` | string |
| `ok` | boolean |
| `pruned` | integer |
| `target` | string |

### backup.Settings

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `keep` | integer |
| `localEnable` | boolean |
| `password` | string |
| `schedule` | string |

### backup.Status

| Field | Type |
| --- | --- |
| `lastRun` | Time (RFC 3339) |
| `manual` | boolean |
| `nextRun` | Time (RFC 3339) |
| `results` | Array of `backup.Result` |
| `running` | boolean |

### backup.Target

| Field | Type |
| --- | --- |
| `channel` | string |
| `dir` | string |
| `enable` | boolean |
| `key` | string |
| `kind` | string |
| `mount` | string |
| `name` | string |

### backup.settingsView

| Field | Type |
| --- | --- |
| `effectiveName` | string |
| `enable` | boolean |
| `hasPassword` | boolean |
| `keep` | integer |
| `localEnable` | boolean |
| `password` | string |
| `schedule` | string |

### banlist.Entry

| Field | Type |
| --- | --- |
| `count` | integer |
| `created` | Time (RFC 3339) |
| `key` | string |
| `reason` | string |
| `source` | string |
| `until` | Time (RFC 3339) |

### cloudflared.Tunnel

| Field | Type |
| --- | --- |
| `apiToken` | string |
| `edgeIpVersion` | string |
| `enable` | boolean |
| `extraArgs` | string |
| `group` | string |
| `key` | string |
| `mode` | string |
| `name` | string |
| `protocol` | string |
| `remark` | string |
| `service` | string |
| `token` | string |

### cron.Task

| Field | Type |
| --- | --- |
| `command` | string |
| `enable` | boolean |
| `group` | string |
| `http` | `webhook.Config` |
| `key` | string |
| `logOutput` | string |
| `muteFail` | boolean |
| `name` | string |
| `remark` | string |
| `retries` | integer |
| `retryInterval` | integer |
| `spec` | string |
| `type` | string |

### crud.batchDeleteRequest

| Field | Type |
| --- | --- |
| `keys` | Array of string |

### crud.batchEnableRequest

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `keys` | Array of string |

### crud.enableRequest

| Field | Type |
| --- | --- |
| `enable` | boolean |

### crud.groupRequest

| Field | Type |
| --- | --- |
| `group` | string |
| `keys` | Array of string |

### crud.orderRequest

| Field | Type |
| --- | --- |
| `keys` | Array of string |

### ddns.Record

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `line` | string |
| `proxied` | boolean |
| `remark` | string |
| `sub` | string |
| `ttl` | integer |
| `type` | string |
| `value` | string |
| `zone` | string |

### ddns.RemoteDeleteResult

| Field | Type |
| --- | --- |
| `deleted` | integer |
| `domain` | string |
| `error` | string |
| `key` | string |
| `type` | string |

### ddns.Task

| Field | Type |
| --- | --- |
| `credentialKey` | string |
| `credentials` | `dnsprovider.Credentials` |
| `enable` | boolean |
| `forceInterval` | integer |
| `group` | string |
| `httpTimeout` | integer |
| `interval` | integer |
| `ipv4` | `ipsource.Source` |
| `ipv6` | `ipsource.Source` |
| `key` | string |
| `name` | string |
| `provider` | string |
| `records` | Array of `ddns.Record` |
| `remark` | string |
| `webhook` | `webhook.Config` |

### ddns.recordLayout

| Field | Type |
| --- | --- |
| `group` | string |
| `key` | string |

### ddns.recordsLayoutRequest

| Field | Type |
| --- | --- |
| `records` | Array of `ddns.recordLayout` |

### ddns.remoteDeleteRequest

| Field | Type |
| --- | --- |
| `records` | Array of string |
| `task` | `ddns.Task` |

### dnscreds.Credential

| Field | Type |
| --- | --- |
| `credentials` | `dnsprovider.Credentials` |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `provider` | string |
| `remark` | string |

### dnsprovider.Credentials

| Field | Type |
| --- | --- |
| `extra` | Map of string |
| `id` | string |
| `secret` | string |

### dnsprovider.Field

| Field | Type |
| --- | --- |
| `key` | string |
| `label` | string |
| `multiline` | boolean |
| `options` | Array of `dnsprovider.Option` |
| `placeholder` | string |
| `required` | boolean |

### dnsprovider.Meta

| Field | Type |
| --- | --- |
| `docUrl` | string |
| `extra` | Array of `dnsprovider.Field` |
| `idLabel` | string |
| `name` | string |
| `secretLabel` | string |
| `supportsAcme` | boolean |
| `supportsDelete` | boolean |
| `supportsLine` | boolean |
| `supportsProxied` | boolean |
| `supportsRemark` | boolean |
| `title` | string |

### dnsprovider.Option

| Field | Type |
| --- | --- |
| `label` | string |
| `value` | string |

### easytier.Instance

| Field | Type |
| --- | --- |
| `autoFirewall` | boolean |
| `devName` | string |
| `dhcp` | boolean |
| `enable` | boolean |
| `enableExitNode` | boolean |
| `env` | string |
| `exitNodes` | string |
| `extraArgs` | string |
| `group` | string |
| `hostname` | string |
| `ipv4` | string |
| `kcpProxy` | boolean |
| `key` | string |
| `latencyFirst` | boolean |
| `listeners` | string |
| `name` | string |
| `networkName` | string |
| `networkSecret` | string |
| `noTun` | boolean |
| `peers` | string |
| `portForwards` | string |
| `proxyNetworks` | string |
| `quicProxy` | boolean |
| `remark` | string |

### easytier.PeerView

| Field | Type |
| --- | --- |
| `cost` | string |
| `direct` | boolean |
| `ip` | string |
| `latencyMs` | number |
| `loss` | string |
| `name` | string |
| `nat` | string |
| `rx` | string |
| `tunnel` | string |
| `tx` | string |
| `version` | string |

### easytier.SelfView

| Field | Type |
| --- | --- |
| `ip` | string |
| `listeners` | Array of string |
| `name` | string |
| `nat` | string |
| `publicIps` | Array of string |

### easytier.Settings

| Field | Type |
| --- | --- |
| `corePath` | string |
| `installProxy` | string |

### easytier.SettingsView

| Field | Type |
| --- | --- |
| `core` | string |
| `settings` | `easytier.Settings` |

### easytier.StatusView

| Field | Type |
| --- | --- |
| `cli` | string |
| `core` | string |
| `daemon` | `proc.State` |
| `enable` | boolean |
| `error` | string |
| `key` | string |
| `name` | string |
| `peers` | Array of `easytier.PeerView` |
| `peersDirect` | integer |
| `self` | `easytier.SelfView` |
| `status` | string |
| `version` | string |

### events.TypeInfo

| Field | Type |
| --- | --- |
| `level` | string |
| `name` | string |
| `type` | string |

### filebrowser.Instance

| Field | Type |
| --- | --- |
| `accessUrls` | Array of string |
| `adminPassword` | string |
| `adminUser` | string |
| `authMethod` | string |
| `baseUrl` | string |
| `disableWebDav` | boolean |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `key` | string |
| `listenIp` | string |
| `locale` | string |
| `name` | string |
| `port` | integer |
| `proxyHeader` | string |
| `remark` | string |
| `sources` | Array of `filebrowser.Source` |
| `tokenHours` | integer |
| `trustProxyHeaders` | boolean |

### filebrowser.Source

| Field | Type |
| --- | --- |
| `name` | string |
| `path` | string |
| `readOnly` | boolean |

### frp.BinaryView

| Field | Type |
| --- | --- |
| `binary` | string |
| `error` | string |
| `version` | string |

### frp.Client

| Field | Type |
| --- | --- |
| `access` | `frp.ClientAccess` |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `key` | string |
| `name` | string |
| `protocol` | string |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `remark` | string |
| `serverAddr` | string |
| `serverPort` | integer |
| `token` | string |
| `user` | string |

### frp.ClientAccess

| Field | Type |
| --- | --- |
| `httpPort` | integer |
| `httpScheme` | string |
| `httpsPort` | integer |
| `subdomainHost` | string |

### frp.ClientProxyStatus

| Field | Type |
| --- | --- |
| `err` | string |
| `localAddr` | string |
| `name` | string |
| `plugin` | string |
| `remoteAddr` | string |
| `status` | string |
| `type` | string |

### frp.ClientSettings

| Field | Type |
| --- | --- |
| `extraConfig` | string |
| `protocol` | string |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `serverAddr` | string |
| `serverPort` | integer |
| `token` | string |
| `user` | string |

### frp.ClientStatus

| Field | Type |
| --- | --- |
| `error` | string |
| `proxies` | Array of `frp.ClientProxyStatus` |
| `running` | boolean |

### frp.ConnSource

| Field | Type |
| --- | --- |
| `count` | integer |
| `first` | Time (RFC 3339) |
| `ip` | string |
| `last` | Time (RFC 3339) |

### frp.ImportRequest

| Field | Type |
| --- | --- |
| `apply` | boolean |
| `content` | string |
| `name` | string |
| `proxyMode` | string |
| `role` | string |
| `target` | string |

### frp.ImportResponse

| Field | Type |
| --- | --- |
| `added` | integer |
| `applied` | boolean |
| `client` | `frp.ClientSettings` |
| `key` | string |
| `proxies` | Array of `frp.Proxy` |
| `role` | string |
| `server` | `frp.ServerSettings` |
| `warnings` | Array of string |

### frp.Proxy

| Field | Type |
| --- | --- |
| `client` | string |
| `customDomains` | Array of string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `localIp` | string |
| `localPort` | integer |
| `name` | string |
| `remark` | string |
| `remotePort` | integer |
| `secretKey` | string |
| `subdomain` | string |
| `type` | string |
| `useCompression` | boolean |
| `useEncryption` | boolean |

### frp.ProxyConnStats

| Field | Type |
| --- | --- |
| `last` | Time (RFC 3339) |
| `lastMinute` | integer |
| `minutes` | Array of integer |
| `recent` | integer |
| `sources` | Array of `frp.ConnSource` |
| `total` | integer |

### frp.Server

| Field | Type |
| --- | --- |
| `allowPorts` | string |
| `autoFirewall` | boolean |
| `bindAddr` | string |
| `bindPort` | integer |
| `dashboardAddr` | string |
| `dashboardPort` | integer |
| `dashboardPwd` | string |
| `dashboardUser` | string |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `ipDenyList` | Array of string |
| `ipDenySets` | Array of string |
| `ipList` | Array of string |
| `ipMode` | string |
| `ipSets` | Array of string |
| `kcpBindPort` | integer |
| `key` | string |
| `name` | string |
| `proxyBindAddr` | string |
| `quicBindPort` | integer |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `remark` | string |
| `subdomainHost` | string |
| `token` | string |
| `vhostHttpPort` | integer |
| `vhostHttpsPort` | integer |

### frp.ServerClientStatus

| Field | Type |
| --- | --- |
| `clientId` | string |
| `clientIp` | string |
| `disconnectedAt` | integer |
| `firstConnectedAt` | integer |
| `hostname` | string |
| `lastConnectedAt` | integer |
| `online` | boolean |
| `runId` | string |
| `user` | string |
| `version` | string |

### frp.ServerProxyStatus

| Field | Type |
| --- | --- |
| `clientVersion` | string |
| `conns` | `frp.ProxyConnStats` |
| `curConns` | integer |
| `domains` | Array of string |
| `lastCloseTime` | string |
| `lastStartTime` | string |
| `name` | string |
| `remotePort` | integer |
| `status` | string |
| `todayTrafficIn` | integer |
| `todayTrafficOut` | integer |
| `type` | string |
| `user` | string |

### frp.ServerSettings

| Field | Type |
| --- | --- |
| `allowPorts` | string |
| `autoFirewall` | boolean |
| `bindAddr` | string |
| `bindPort` | integer |
| `dashboardAddr` | string |
| `dashboardPort` | integer |
| `dashboardPwd` | string |
| `dashboardUser` | string |
| `extraConfig` | string |
| `ipDenyList` | Array of string |
| `ipDenySets` | Array of string |
| `ipList` | Array of string |
| `ipMode` | string |
| `ipSets` | Array of string |
| `kcpBindPort` | integer |
| `proxyBindAddr` | string |
| `quicBindPort` | integer |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `subdomainHost` | string |
| `token` | string |
| `vhostHttpPort` | integer |
| `vhostHttpsPort` | integer |

### frp.ServerStatus

| Field | Type |
| --- | --- |
| `clientList` | Array of `frp.ServerClientStatus` |
| `clients` | integer |
| `clientsSupported` | boolean |
| `curConns` | integer |
| `error` | string |
| `proxies` | integer |
| `proxyList` | Array of `frp.ServerProxyStatus` |
| `running` | boolean |
| `timelineStart` | integer |
| `totalTrafficIn` | integer |
| `totalTrafficOut` | integer |
| `version` | string |

### frp.ServerSummary

| Field | Type |
| --- | --- |
| `clients` | integer |
| `curConns` | integer |
| `error` | string |
| `proxies` | integer |
| `running` | boolean |
| `totalTrafficIn` | integer |
| `totalTrafficOut` | integer |
| `version` | string |

### frp.Settings

| Field | Type |
| --- | --- |
| `frpcPath` | string |
| `frpsPath` | string |

### frp.SettingsView

| Field | Type |
| --- | --- |
| `frpc` | `frp.BinaryView` |
| `frps` | `frp.BinaryView` |
| `settings` | `frp.Settings` |

### frp.StatusView

| Field | Type |
| --- | --- |
| `clients` | Map of `frp.ClientStatus` |
| `servers` | Map of `frp.ServerSummary` |

### geoip.ASNResult

| Field | Type |
| --- | --- |
| `number` | integer |
| `org` | string |

### geoip.Info

| Field | Type |
| --- | --- |
| `buildTime` | Time (RFC 3339) |
| `city` | boolean |
| `loaded` | boolean |
| `size` | integer |
| `type` | string |

### guard.AllowHostStatus

| Field | Type |
| --- | --- |
| `addresses` | Array of string |
| `error` | string |
| `host` | string |
| `updatedAt` | Time (RFC 3339) |

### guard.BanView

| Field | Type |
| --- | --- |
| `count` | integer |
| `created` | Time (RFC 3339) |
| `jail` | string |
| `key` | string |
| `reason` | string |
| `source` | string |
| `until` | Time (RFC 3339) |

### guard.FirewallStatus

| Field | Type |
| --- | --- |
| `active` | boolean |
| `backend` | string |
| `checkedAt` | Time (RFC 3339) |
| `dropped` | Map of integer |
| `enabled` | boolean |
| `error` | string |
| `hits` | Map of integer |
| `openPorts` | integer |
| `reason` | string |
| `redirect` | boolean |
| `trapPorts` | string |
| `trapSkipped` | Array of integer |
| `version` | string |

### guard.Jail

| Field | Type |
| --- | --- |
| `anyStatus` | boolean |
| `banTime` | integer |
| `enable` | boolean |
| `filter` | string |
| `findTime` | integer |
| `group` | string |
| `ignore` | string |
| `key` | string |
| `maxRetry` | integer |
| `name` | string |
| `observe` | boolean |
| `preset` | string |
| `remark` | string |
| `source` | string |
| `target` | string |
| `unknownHost` | boolean |

### guard.Platform

| Field | Type |
| --- | --- |
| `docker` | boolean |
| `inDocker` | boolean |
| `journal` | boolean |
| `os` | string |

### guard.ScanSettings

| Field | Type |
| --- | --- |
| `banSeconds` | integer |
| `enable` | boolean |
| `excludePorts` | string |
| `ipv6Strict` | boolean |
| `threshold` | integer |

### guard.Settings

| Field | Type |
| --- | --- |
| `banSeconds` | integer |
| `firewall` | boolean |
| `ignoreList` | Array of string |
| `ignorePrivate` | boolean |
| `increment` | boolean |
| `maxBanSeconds` | integer |
| `scan` | `guard.ScanSettings` |
| `trap` | `guard.TrapSettings` |

### guard.Status

| Field | Type |
| --- | --- |
| `allowHosts` | Array of `guard.AllowHostStatus` |
| `bans` | integer |
| `firewall` | `guard.FirewallStatus` |
| `platform` | `guard.Platform` |
| `userTrapPorts` | Array of integer |

### guard.TestResult

| Field | Type |
| --- | --- |
| `host` | string |
| `ignored` | boolean |
| `kind` | string |
| `line` | string |
| `matched` | boolean |

### guard.TrapSettings

| Field | Type |
| --- | --- |
| `banSeconds` | integer |
| `enable` | boolean |
| `ports` | string |

### guard.banRequest

| Field | Type |
| --- | --- |
| `key` | string |
| `reason` | string |
| `seconds` | integer |

### guard.testRequest

| Field | Type |
| --- | --- |
| `filter` | string |
| `ignore` | string |
| `lines` | string |
| `source` | string |
| `target` | string |

### hooktest.Result

| Field | Type |
| --- | --- |
| `missingStunRules` | Array of string |
| `script` | `script.Trial` |
| `vars` | Array of `hooktest.Var` |
| `webhook` | `webhook.Trial` |

### hooktest.Var

| Field | Type |
| --- | --- |
| `name` | string |
| `sample` | boolean |
| `value` | string |

### ipsource.DHCPv6Device

| Field | Type |
| --- | --- |
| `address` | string |
| `addrs` | Array of string |
| `duid` | string |
| `hostname` | string |
| `interface` | string |

### ipsource.Source

| Field | Type |
| --- | --- |
| `command` | string |
| `duid` | string |
| `enable` | boolean |
| `interface` | string |
| `regex` | string |
| `type` | string |
| `urls` | Array of string |

### knock.Counters

| Field | Type |
| --- | --- |
| `accepted` | integer |
| `ignored` | integer |
| `rejected` | integer |

### knock.FirewallStatus

| Field | Type |
| --- | --- |
| `active` | boolean |
| `allowed` | integer |
| `backend` | string |
| `checkedAt` | Time (RFC 3339) |
| `dropped` | integer |
| `error` | string |
| `needed` | boolean |
| `noIPv6` | boolean |
| `ports` | Array of string |
| `reason` | string |
| `version` | string |

### knock.GrantView

| Field | Type |
| --- | --- |
| `addr` | string |
| `identity` | string |
| `ports` | Array of string |
| `rule` | string |
| `ruleName` | string |
| `site` | string |
| `siteName` | string |
| `source` | string |
| `until` | Time (RFC 3339) |
| `user` | string |

### knock.Identity

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `encKey` | string |
| `hmacKey` | string |
| `id` | string |
| `name` | string |
| `remark` | string |

### knock.Rule

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `encKey` | string |
| `firewall` | boolean |
| `group` | string |
| `hmacKey` | string |
| `hmacType` | string |
| `identities` | Array of `knock.Identity` |
| `key` | string |
| `maxTimeout` | integer |
| `name` | string |
| `ports` | Array of string |
| `remark` | string |
| `requireAddr` | boolean |
| `sharedKeyOff` | boolean |
| `singleAddr` | boolean |
| `timeout` | integer |
| `user` | string |

### knock.Settings

| Field | Type |
| --- | --- |
| `allowLan` | boolean |
| `allowList` | Array of string |
| `autoFirewall` | boolean |
| `maxAge` | integer |
| `port` | integer |

### knock.Status

| Field | Type |
| --- | --- |
| `counters` | `knock.Counters` |
| `firewall` | `knock.FirewallStatus` |
| `grants` | Array of `knock.GrantView` |
| `listenError` | string |
| `listening` | boolean |
| `now` | Time (RFC 3339) |
| `openStatus` | string |
| `os` | string |
| `port` | integer |

### knock.revokeRequest

| Field | Type |
| --- | --- |
| `addr` | string |
| `rule` | string |

### mailer.Channel

| Field | Type |
| --- | --- |
| `key` | string |
| `name` | string |
| `to` | string |

### netbird.ConnView

| Field | Type |
| --- | --- |
| `connected` | boolean |
| `error` | string |
| `url` | string |

### netbird.Instance

| Field | Type |
| --- | --- |
| `acceptDns` | boolean |
| `acceptRoutes` | boolean |
| `blockInbound` | boolean |
| `daemonAddr` | string |
| `daemonEnv` | string |
| `daemonExtraArgs` | string |
| `enable` | boolean |
| `extraUpArgs` | string |
| `group` | string |
| `hostname` | string |
| `key` | string |
| `legacyStateDir` | boolean |
| `localForwarding` | boolean |
| `manageDaemon` | boolean |
| `managementUrl` | string |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `serverRoutes` | boolean |
| `setupKey` | string |
| `socks5` | string |
| `stateDir` | string |
| `userspace` | boolean |

### netbird.PeerView

| Field | Type |
| --- | --- |
| `connType` | string |
| `fqdn` | string |
| `ips` | Array of string |
| `lastSeen` | Time (RFC 3339) |
| `latencyMs` | number |
| `name` | string |
| `online` | boolean |
| `relay` | string |
| `routes` | Array of string |
| `rxBytes` | integer |
| `status` | string |
| `txBytes` | integer |

### netbird.SelfView

| Field | Type |
| --- | --- |
| `fqdn` | string |
| `ips` | Array of string |
| `kernel` | boolean |
| `name` | string |
| `wgPort` | integer |

### netbird.Settings

| Field | Type |
| --- | --- |
| `installProxy` | string |
| `netbirdPath` | string |

### netbird.SettingsView

| Field | Type |
| --- | --- |
| `cli` | string |
| `defaultManagementUrl` | string |
| `settings` | `netbird.Settings` |

### netbird.StatusView

| Field | Type |
| --- | --- |
| `authCode` | string |
| `authUrl` | string |
| `cli` | string |
| `daemon` | `proc.State` |
| `daemonStatus` | string |
| `enable` | boolean |
| `error` | string |
| `key` | string |
| `management` | `netbird.ConnView` |
| `name` | string |
| `peers` | Array of `netbird.PeerView` |
| `peersConnected` | integer |
| `relaysTotal` | integer |
| `relaysUp` | integer |
| `self` | `netbird.SelfView` |
| `signal` | `netbird.ConnView` |
| `version` | string |

### nettools.Request

| Field | Type |
| --- | --- |
| `cidr` | string |
| `count` | integer |
| `ports` | string |
| `seconds` | integer |
| `server` | string |
| `target` | string |
| `tool` | string |
| `type` | string |
| `url` | string |

### nettools.Settings

| Field | Type |
| --- | --- |
| `deny` | Array of string |

### nettools.Task

| Field | Type |
| --- | --- |
| `error` | string |
| `finished` | Time (RFC 3339) |
| `id` | string |
| `lines` | Array of string |
| `result` | Any |
| `started` | Time (RFC 3339) |
| `status` | string |
| `title` | string |
| `tool` | string |

### notify.Channel

| Field | Type |
| --- | --- |
| `cipherKey` | string |
| `cipherMode` | string |
| `enable` | boolean |
| `from` | string |
| `fromName` | string |
| `group` | string |
| `host` | string |
| `insecureSkipVerify` | boolean |
| `key` | string |
| `kind` | string |
| `name` | string |
| `port` | integer |
| `proxy` | string |
| `remark` | string |
| `secret` | string |
| `security` | string |
| `target` | string |
| `url` | string |
| `user` | string |
| `webhook` | `webhook.Config` |

### notify.Record

| Field | Type |
| --- | --- |
| `attempts` | integer |
| `backfill` | boolean |
| `channel` | string |
| `error` | string |
| `ok` | boolean |
| `queued` | boolean |
| `rid` | string |
| `rule` | string |
| `time` | Time (RFC 3339) |
| `title` | string |
| `type` | string |

### notify.Rule

| Field | Type |
| --- | --- |
| `channels` | Array of string |
| `enable` | boolean |
| `events` | Array of string |
| `group` | string |
| `key` | string |
| `minLevel` | string |
| `name` | string |
| `silence` | integer |

### notify.Settings

| Field | Type |
| --- | --- |
| `backfillHours` | integer |
| `proxy` | string |
| `retries` | integer |

### notify.pendingView

| Field | Type |
| --- | --- |
| `attempts` | integer |
| `channel` | string |
| `error` | string |
| `id` | string |
| `nextTry` | Time (RFC 3339) |
| `queued` | Time (RFC 3339) |
| `rule` | string |
| `title` | string |
| `type` | string |

### notify.testWebhookReq

| Field | Type |
| --- | --- |
| `proxy` | string |
| `webhook` | `webhook.Config` |

### ntfy.Server

| Field | Type |
| --- | --- |
| `adminPassword` | string |
| `adminUser` | string |
| `baseUrl` | string |
| `behindProxy` | boolean |
| `enable` | boolean |
| `extraConfig` | string |
| `listenIp` | string |
| `port` | integer |
| `remark` | string |
| `token` | string |

### perf.AlertState

| Field | Type |
| --- | --- |
| `firedAt` | integer |
| `level` | string |
| `name` | string |
| `rule` | string |
| `since` | integer |
| `state` | string |
| `subject` | string |
| `target` | string |
| `value` | number |

### perf.MetricDef

| Field | Type |
| --- | --- |
| `id` | string |
| `label` | string |
| `max` | number |
| `scope` | string |
| `unit` | string |
| `window` | boolean |

### perf.Overview

| Field | Type |
| --- | --- |
| `latest` | `perf.Point` |
| `range` | string |
| `series` | Array of `perf.Point` |
| `step` | integer |

### perf.Point

| Field | Type |
| --- | --- |
| `childCpu` | number |
| `childCpuMax` | number |
| `childRss` | number |
| `cpu` | number |
| `cpuMax` | number |
| `disk` | number |
| `goroutines` | number |
| `load1` | number |
| `mem` | number |
| `procCpu` | number |
| `procCpuMax` | number |
| `procFds` | number |
| `procRss` | number |
| `t` | integer |

### perf.ProcSample

| Field | Type |
| --- | --- |
| `cpu` | number |
| `rss` | number |
| `t` | integer |

### perf.ProcessView

| Field | Type |
| --- | --- |
| `cpu` | number |
| `module` | string |
| `name` | string |
| `pid` | integer |
| `program` | string |
| `restarts` | integer |
| `rss` | integer |
| `samples` | Array of `perf.ProcSample` |
| `since` | Time (RFC 3339) |
| `threads` | integer |

### perf.Rule

| Field | Type |
| --- | --- |
| `duration` | integer |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `level` | string |
| `metric` | string |
| `minRequests` | integer |
| `name` | string |
| `op` | string |
| `remark` | string |
| `sites` | Array of string |
| `threshold` | number |

### perf.SiteView

| Field | Type |
| --- | --- |
| `active` | integer |
| `err5xx` | number |
| `key` | string |
| `latencies` | integer |
| `name` | string |
| `p95` | number |
| `qps` | number |
| `requests` | integer |
| `upstreams` | Array of `perf.UpstreamView` |

### perf.UpstreamView

| Field | Type |
| --- | --- |
| `conns` | integer |
| `healthy` | boolean |
| `key` | string |
| `route` | string |
| `url` | string |

### portforward.Rule

| Field | Type |
| --- | --- |
| `autoFirewall` | boolean |
| `enable` | boolean |
| `group` | string |
| `ipDenyList` | Array of string |
| `ipDenySets` | Array of string |
| `ipList` | Array of string |
| `ipMode` | string |
| `ipSets` | Array of string |
| `key` | string |
| `knock` | string |
| `listenAddress` | string |
| `listenPorts` | string |
| `maxConnections` | integer |
| `maxConnsPerSource` | integer |
| `mode` | string |
| `name` | string |
| `protocols` | Array of string |
| `proxyProtocol` | string |
| `remark` | string |
| `targetAddresses` | Array of string |
| `targetPorts` | string |
| `udpSessionTimeout` | integer |
| `upstreamProxy` | string |

### proc.State

| Field | Type |
| --- | --- |
| `error` | string |
| `lastExit` | string |
| `pid` | integer |
| `restarts` | integer |
| `running` | boolean |
| `since` | Time (RFC 3339) |

### protoroute.HeaderMatch

| Field | Type |
| --- | --- |
| `name` | string |
| `value` | string |

### protoroute.Route

| Field | Type |
| --- | --- |
| `alpn` | Array of string |
| `disabled` | boolean |
| `domains` | Array of string |
| `headers` | Array of `protoroute.HeaderMatch` |
| `knock` | string |
| `name` | string |
| `protocol` | string |
| `proxyProtocol` | string |
| `targetAddresses` | Array of string |
| `targetPort` | integer |
| `targetWeb` | string |

### protoroute.Rule

| Field | Type |
| --- | --- |
| `autoFirewall` | boolean |
| `enable` | boolean |
| `group` | string |
| `ipDenyList` | Array of string |
| `ipDenySets` | Array of string |
| `ipList` | Array of string |
| `ipMode` | string |
| `ipSets` | Array of string |
| `key` | string |
| `knock` | string |
| `listenAddress` | string |
| `listenPorts` | string |
| `maxConnections` | integer |
| `maxConnsPerSource` | integer |
| `name` | string |
| `protocols` | Array of string |
| `proxyProtocol` | string |
| `remark` | string |
| `routes` | Array of `protoroute.Route` |
| `sniffTimeout` | number |
| `targetAddresses` | Array of string |
| `targetPorts` | string |
| `targetWeb` | string |
| `upstreamProxy` | string |

### rclone.Mount

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `extraArgs` | string |
| `group` | string |
| `key` | string |
| `mountMode` | string |
| `mountPoint` | string |
| `name` | string |
| `options` | `rclone.Options` |
| `password` | string |
| `preset` | string |
| `readOnly` | boolean |
| `remark` | string |
| `rootPath` | string |
| `skipVerify` | boolean |
| `type` | string |
| `url` | string |
| `username` | string |
| `vendor` | string |

### rclone.Options

| Field | Type |
| --- | --- |
| `allowNonEmpty` | boolean |
| `allowOther` | boolean |
| `attrTimeout` | string |
| `bufferSize` | string |
| `dirCacheTime` | string |
| `gid` | string |
| `networkMode` | boolean |
| `noModTime` | boolean |
| `readAhead` | string |
| `readChunkSize` | string |
| `uid` | string |
| `umask` | string |
| `vfsCacheMaxAge` | string |
| `vfsCacheMaxSize` | string |
| `vfsCacheMode` | string |
| `volName` | string |

### script.Trial

| Field | Type |
| --- | --- |
| `durationMs` | integer |
| `error` | string |
| `exitCode` | integer |
| `ok` | boolean |
| `output` | string |
| `timedOut` | boolean |
| `truncated` | boolean |

### sitediag.Check

| Field | Type |
| --- | --- |
| `at` | Time (RFC 3339) |
| `durationMs` | integer |
| `evidence` | Array of `sitediag.Evidence` |
| `id` | string |
| `links` | Array of `sitediag.Link` |
| `status` | string |

### sitediag.Evidence

| Field | Type |
| --- | --- |
| `code` | string |
| `params` | Map of string |
| `status` | string |

### sitediag.External

| Field | Type |
| --- | --- |
| `configured` | boolean |
| `evidence` | Array of `sitediag.Evidence` |

### sitediag.Link

| Field | Type |
| --- | --- |
| `kind` | string |
| `query` | string |

### sitediag.Report

| Field | Type |
| --- | --- |
| `checks` | Array of `sitediag.Check` |
| `domain` | string |
| `domains` | Array of string |
| `external` | `sitediag.External` |
| `finishedAt` | Time (RFC 3339) |
| `listener` | string |
| `site` | string |
| `startedAt` | Time (RFC 3339) |
| `status` | string |
| `trust` | Array of string |
| `vantage` | string |

### ssl.ACMEConfig

| Field | Type |
| --- | --- |
| `ca` | string |
| `challenge` | string |
| `credentialKey` | string |
| `credentials` | `dnsprovider.Credentials` |
| `directoryUrl` | string |
| `disableAuthoritativeCheck` | boolean |
| `disableCname` | boolean |
| `domains` | Array of string |
| `eabHmac` | string |
| `eabKid` | string |
| `email` | string |
| `httpPort` | integer |
| `keyType` | string |
| `network` | string |
| `profile` | string |
| `propagationTimeout` | integer |
| `provider` | string |
| `resolvers` | Array of string |
| `skipPropagationCheck` | boolean |
| `zone` | string |

### ssl.Cert

| Field | Type |
| --- | --- |
| `acme` | `ssl.ACMEConfig` |
| `certFile` | string |
| `certPem` | string |
| `certUrl` | string |
| `deploys` | Array of `ssl.Deploy` |
| `enable` | boolean |
| `fnosDomain` | string |
| `group` | string |
| `issuedProfile` | string |
| `issuerPem` | string |
| `key` | string |
| `keyFile` | string |
| `keyPem` | string |
| `keyUrl` | string |
| `mapping` | `ssl.Mapping` |
| `name` | string |
| `remark` | string |
| `source` | string |
| `updatedAt` | Time (RFC 3339) |
| `urlHeaders` | string |
| `urlProxy` | string |

### ssl.CertMatch

| Field | Type |
| --- | --- |
| `key` | string |
| `name` | string |

### ssl.Deploy

| Field | Type |
| --- | --- |
| `certName` | string |
| `command` | string |
| `connection` | string |
| `containers` | Array of string |
| `deployedAt` | Time (RFC 3339) |
| `deployedHash` | string |
| `dir` | string |
| `enable` | boolean |
| `keyName` | string |
| `remark` | string |
| `type` | string |

### ssl.Mapping

| Field | Type |
| --- | --- |
| `dir` | string |
| `enable` | boolean |
| `script` | string |

### ssl.testScriptReq

| Field | Type |
| --- | --- |
| `mapping` | `ssl.Mapping` |
| `remark` | string |

### storage.Mount

| Field | Type |
| --- | --- |
| `domain` | string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `name` | string |
| `password` | string |
| `path` | string |
| `readOnly` | boolean |
| `remark` | string |
| `skipVerify` | boolean |
| `type` | string |
| `url` | string |
| `username` | string |

### storage.MountInfo

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `readOnly` | boolean |
| `type` | string |

### stun.Bind

| Field | Type |
| --- | --- |
| `interface` | string |
| `ip` | string |
| `mode` | string |
| `regex` | string |

### stun.Rule

| Field | Type |
| --- | --- |
| `autoFirewall` | boolean |
| `autoRetry` | boolean |
| `bind` | `stun.Bind` |
| `disableCheck` | boolean |
| `disableForward` | boolean |
| `enable` | boolean |
| `group` | string |
| `heartbeatInterval` | integer |
| `ipDenyList` | Array of string |
| `ipDenySets` | Array of string |
| `ipList` | Array of string |
| `ipMode` | string |
| `ipSets` | Array of string |
| `keepAliveServers` | Array of string |
| `key` | string |
| `knock` | string |
| `localPort` | integer |
| `maxConnections` | integer |
| `name` | string |
| `natpmp` | boolean |
| `natpmpGateway` | string |
| `protocol` | string |
| `remark` | string |
| `retryInterval` | integer |
| `script` | string |
| `scriptEnable` | boolean |
| `stunServers` | Array of string |
| `stunTimeout` | integer |
| `targetAddresses` | Array of string |
| `targetPort` | integer |
| `udpSessionTimeout` | integer |
| `upnp` | boolean |
| `upnpControlUrl` | string |
| `upnpGateway` | string |
| `upnpInternalPort` | integer |
| `upnpLocalHost` | string |
| `useGlobalServers` | boolean |
| `useGlobalWebhook` | boolean |
| `webhook` | `webhook.Config` |
| `webhookOnlyOnChange` | boolean |

### stun.testHookReq

| Field | Type |
| --- | --- |
| `key` | string |
| `name` | string |
| `script` | string |
| `target` | string |
| `webhook` | `webhook.Config` |

### tailscale.Instance

| Field | Type |
| --- | --- |
| `acceptDns` | boolean |
| `acceptRoutes` | boolean |
| `advertiseExitNode` | boolean |
| `advertiseRoutes` | Array of string |
| `advertiseTags` | Array of string |
| `apiClientId` | string |
| `apiClientSecret` | string |
| `authKey` | string |
| `autoFirewall` | boolean |
| `daemonEnv` | string |
| `daemonExtraArgs` | string |
| `deletedServices` | Array of string |
| `enable` | boolean |
| `extraUpArgs` | string |
| `group` | string |
| `hostname` | string |
| `key` | string |
| `legacyStateDir` | boolean |
| `loginServer` | string |
| `manageDaemon` | boolean |
| `managedDefinitions` | Map of `tailscale.managedDefinition` |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `retiredServices` | Array of string |
| `serves` | Array of `tailscale.ServeRule` |
| `services` | Array of `tailscale.Service` |
| `socket` | string |
| `socks5` | string |
| `stateDir` | string |
| `userspace` | boolean |

### tailscale.PeerView

| Field | Type |
| --- | --- |
| `active` | boolean |
| `curAddr` | string |
| `dnsName` | string |
| `exitNode` | boolean |
| `exitNodeOption` | boolean |
| `ips` | Array of string |
| `lastSeen` | Time (RFC 3339) |
| `name` | string |
| `online` | boolean |
| `os` | string |
| `relay` | string |
| `routes` | Array of string |
| `rxBytes` | integer |
| `tags` | Array of string |
| `txBytes` | integer |

### tailscale.PendingDefinition

| Field | Type |
| --- | --- |
| `error` | string |
| `name` | string |

### tailscale.ServeApplied

| Field | Type |
| --- | --- |
| `funnel` | boolean |
| `host` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `target` | string |

### tailscale.ServeRule

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `funnel` | boolean |
| `id` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `remark` | string |
| `target` | string |

### tailscale.ServeRuleView

| Field | Type |
| --- | --- |
| `active` | boolean |
| `enable` | boolean |
| `error` | string |
| `funnel` | boolean |
| `id` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `remark` | string |
| `target` | string |
| `url` | string |

### tailscale.ServeView

| Field | Type |
| --- | --- |
| `applied` | Array of `tailscale.ServeApplied` |
| `busy` | boolean |
| `dnsName` | string |
| `error` | string |
| `rules` | Array of `tailscale.ServeRuleView` |
| `running` | boolean |

### tailscale.Service

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `endpoints` | Array of `tailscale.ServiceEndpoint` |
| `id` | string |
| `name` | string |
| `remark` | string |
| `tags` | Array of string |

### tailscale.ServiceEndpoint

| Field | Type |
| --- | --- |
| `port` | integer |
| `proto` | string |
| `proxyProtocol` | integer |
| `target` | string |

### tailscale.ServiceEndpointView

| Field | Type |
| --- | --- |
| `active` | boolean |
| `port` | integer |
| `proto` | string |
| `proxyProtocol` | integer |
| `target` | string |
| `url` | string |

### tailscale.ServiceView

| Field | Type |
| --- | --- |
| `definition` | string |
| `definitionError` | string |
| `definitionMismatch` | boolean |
| `enable` | boolean |
| `endpoints` | Array of `tailscale.ServiceEndpointView` |
| `error` | string |
| `externalTags` | Array of string |
| `id` | string |
| `ips` | Array of string |
| `name` | string |
| `remark` | string |
| `state` | string |
| `tags` | Array of string |

### tailscale.ServicesView

| Field | Type |
| --- | --- |
| `autoDefine` | boolean |
| `busy` | boolean |
| `definitionError` | string |
| `error` | string |
| `foreign` | Array of string |
| `httpsReady` | boolean |
| `pendingDefinitions` | Array of `tailscale.PendingDefinition` |
| `running` | boolean |
| `services` | Array of `tailscale.ServiceView` |
| `tagSuggestions` | Array of string |
| `tagged` | boolean |

### tailscale.Settings

| Field | Type |
| --- | --- |
| `installProxy` | string |
| `tailscalePath` | string |
| `tailscaledPath` | string |

### tailscale.SettingsView

| Field | Type |
| --- | --- |
| `cli` | string |
| `settings` | `tailscale.Settings` |

### tailscale.StatusView

| Field | Type |
| --- | --- |
| `authUrl` | string |
| `backendState` | string |
| `cli` | string |
| `daemon` | `proc.State` |
| `enable` | boolean |
| `error` | string |
| `health` | Array of string |
| `key` | string |
| `magicDnsSuffix` | string |
| `name` | string |
| `peers` | Array of `tailscale.PeerView` |
| `self` | `tailscale.PeerView` |
| `tailnet` | string |
| `version` | string |

### tailscale.managedDefinition

| Field | Type |
| --- | --- |
| `id` | string |
| `tags` | Array of string |

### thirdauth.Provider

| Field | Type |
| --- | --- |
| `clientId` | string |
| `clientSecret` | string |
| `identityClaim` | string |
| `issuer` | string |
| `key` | string |
| `name` | string |
| `proxy` | string |
| `type` | string |

### uptime.Incident

| Field | Type |
| --- | --- |
| `afterMaintenance` | boolean |
| `monitor` | string |
| `name` | string |
| `notified` | boolean |
| `reason` | string |
| `state` | string |
| `suppressed` | boolean |
| `time` | Time (RFC 3339) |

### uptime.Monitor

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `expectStatus` | string |
| `group` | string |
| `ignoreTLS` | boolean |
| `interval` | integer |
| `key` | string |
| `keyword` | string |
| `method` | string |
| `name` | string |
| `notify` | boolean |
| `remark` | string |
| `retries` | integer |
| `target` | string |
| `timeout` | integer |
| `type` | string |

### uptime.Result

| Field | Type |
| --- | --- |
| `code` | integer |
| `err` | string |
| `ms` | integer |
| `ok` | boolean |

### uptime.Sample

| Field | Type |
| --- | --- |
| `code` | integer |
| `err` | string |
| `k` | string |
| `m` | boolean |
| `ms` | integer |
| `ok` | boolean |
| `t` | Time (RFC 3339) |

### uptime.SamplesResp

| Field | Type |
| --- | --- |
| `samples` | Array of `uptime.Sample` |
| `truncated` | boolean |

### uptime.Settings

| Field | Type |
| --- | --- |
| `concurrency` | integer |
| `enable` | boolean |
| `maxStorageMB` | integer |
| `retentionDays` | integer |

### uptime.StatusSummary

| Field | Type |
| --- | --- |
| `activeWindows` | Array of string |
| `down` | integer |
| `enable` | boolean |
| `offset` | string |
| `paused` | integer |
| `running` | boolean |
| `storageBytes` | integer |
| `timezone` | string |
| `total` | integer |
| `up` | integer |

### uptime.Window

| Field | Type |
| --- | --- |
| `days` | Array of integer |
| `duration` | integer |
| `enable` | boolean |
| `end` | string |
| `key` | string |
| `kind` | string |
| `monitors` | Array of string |
| `name` | string |
| `remark` | string |
| `start` | string |

### waf.Instance

| Field | Type |
| --- | --- |
| `bodyLimitAction` | string |
| `bodyLimitMB` | integer |
| `enable` | boolean |
| `group` | string |
| `inboundThreshold` | integer |
| `key` | string |
| `mode` | string |
| `name` | string |
| `outboundThreshold` | integer |
| `paranoia` | integer |
| `regexPrefilter` | boolean |
| `remark` | string |
| `ruleSets` | Array of `waf.RuleSet` |
| `safeline` | `waf.SafeLine` |
| `skipBodyPaths` | string |
| `webdav` | boolean |

### waf.RuleSet

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `exclude` | boolean |
| `param` | string |
| `remark` | string |
| `type` | string |

### waf.SafeLine

| Field | Type |
| --- | --- |
| `addr` | string |
| `bodyLimitKB` | integer |
| `enable` | boolean |
| `failClosed` | boolean |
| `timeoutMs` | integer |

### webauthn.Credential

| Field | Type |
| --- | --- |
| `createdAt` | Time (RFC 3339) |
| `id` | string |
| `lastUsed` | Time (RFC 3339) |
| `name` | string |
| `rpId` | string |
| `signCount` | integer |
| `x` | string |
| `y` | string |

### webhook.Config

| Field | Type |
| --- | --- |
| `body` | string |
| `enable` | boolean |
| `headers` | Array of string |
| `insecureSkipVerify` | boolean |
| `method` | string |
| `proxy` | string |
| `successContent` | Array of string |
| `timeout` | integer |
| `url` | string |

### webhook.Trial

| Field | Type |
| --- | --- |
| `body` | string |
| `durationMs` | integer |
| `error` | string |
| `headers` | Array of string |
| `method` | string |
| `ok` | boolean |
| `response` | string |
| `status` | integer |
| `url` | string |

### webpage.CheckReport

| Field | Type |
| --- | --- |
| `pageTitle` | string |
| `placeholders` | Array of string |
| `removed` | Array of string |
| `size` | integer |
| `warnings` | Array of string |

### webservice.AuthUser

| Field | Type |
| --- | --- |
| `displayName` | string |
| `email` | string |
| `groups` | Array of string |
| `id` | string |
| `name` | string |
| `passkeys` | Array of `webauthn.Credential` |
| `password` | string |
| `remark` | string |
| `totpSecret` | string |

### webservice.BackendTimeouts

| Field | Type |
| --- | --- |
| `connect` | integer |
| `responseHeader` | integer |
| `tlsHandshake` | integer |

### webservice.BanInfo

| Field | Type |
| --- | --- |
| `key` | string |
| `manual` | boolean |
| `permanent` | boolean |
| `reason` | string |
| `source` | string |
| `until` | Time (RFC 3339) |

### webservice.CacheConfig

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `maxMb` | integer |
| `rules` | Array of `webservice.CacheRule` |
| `ttl` | integer |

### webservice.CacheRule

| Field | Type |
| --- | --- |
| `noCache` | boolean |
| `override` | boolean |
| `path` | string |
| `ttl` | integer |

### webservice.CacheStatsView

| Field | Type |
| --- | --- |
| `bytes` | integer |
| `enabled` | boolean |
| `entries` | integer |
| `maxBytes` | integer |

### webservice.CertImpact

| Field | Type |
| --- | --- |
| `cert` | string |
| `revision` | string |
| `sites` | Array of `webservice.CertImpactSite` |

### webservice.CertImpactSite

| Field | Type |
| --- | --- |
| `alternative` | `ssl.CertMatch` |
| `default` | boolean |
| `domain` | string |
| `enabled` | boolean |
| `listener` | string |
| `listenerName` | string |
| `site` | string |
| `siteName` | string |

### webservice.ClientTimeouts

| Field | Type |
| --- | --- |
| `readIdle` | integer |
| `writeIdle` | integer |

### webservice.ConnView

| Field | Type |
| --- | --- |
| `down` | integer |
| `durationMs` | integer |
| `end` | Time (RFC 3339) |
| `host` | string |
| `id` | string |
| `ip` | string |
| `method` | string |
| `path` | string |
| `peer` | string |
| `port` | integer |
| `proto` | string |
| `result` | string |
| `start` | Time (RFC 3339) |
| `up` | integer |
| `websocket` | boolean |

### webservice.ConnsView

| Field | Type |
| --- | --- |
| `active` | Array of `webservice.ConnView` |
| `closed` | integer |
| `history` | Array of `webservice.ConnView` |
| `matched` | integer |
| `total` | integer |

### webservice.ECHKey

| Field | Type |
| --- | --- |
| `config` | string |
| `created` | string |
| `id` | integer |
| `privateKey` | string |
| `publicName` | string |

### webservice.ECHSettings

| Field | Type |
| --- | --- |
| `configList` | string |
| `enable` | boolean |
| `keys` | Array of `webservice.ECHKey` |
| `publicName` | string |

### webservice.ErrorPage

| Field | Type |
| --- | --- |
| `file` | string |
| `html` | string |
| `key` | string |
| `name` | string |
| `remark` | string |
| `source` | string |
| `updatedAt` | Time (RFC 3339) |

### webservice.ErrorPageCheckRequest

| Field | Type |
| --- | --- |
| `code` | integer |
| `file` | string |
| `html` | string |
| `source` | string |

### webservice.ErrorPageCheckResult

| Field | Type |
| --- | --- |
| `preview` | string |
| `report` | `webpage.CheckReport` |

### webservice.ErrorPageOptions

| Field | Type |
| --- | --- |
| `codes` | string |
| `intercept` | boolean |
| `page` | string |
| `style` | string |

### webservice.ErrorPageSaved

| Field | Type |
| --- | --- |
| `page` | `webservice.ErrorPageView` |
| `report` | `webpage.CheckReport` |

### webservice.ErrorPageStyle

| Field | Type |
| --- | --- |
| `page` | string |
| `style` | string |

### webservice.ErrorPageView

| Field | Type |
| --- | --- |
| `error` | string |
| `file` | string |
| `key` | string |
| `name` | string |
| `remark` | string |
| `size` | integer |
| `source` | string |
| `updatedAt` | Time (RFC 3339) |
| `usedBy` | Array of string |

### webservice.ErrorStylePreview

| Field | Type |
| --- | --- |
| `html` | string |
| `id` | string |

### webservice.ForwardAuth

| Field | Type |
| --- | --- |
| `copyHeaders` | Array of string |
| `loginFromLocation` | boolean |
| `loginUrl` | string |
| `url` | string |

### webservice.HeaderCheckRule

| Field | Type |
| --- | --- |
| `exemptMethods` | Array of string |
| `exemptPaths` | Array of string |
| `methods` | Array of string |
| `path` | string |
| `requiredHeaders` | Array of string |

### webservice.HealthCheck

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `fails` | integer |
| `interval` | integer |
| `mode` | string |
| `passes` | integer |
| `path` | string |
| `timeout` | integer |

### webservice.IPList

| Field | Type |
| --- | --- |
| `count` | integer |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `proxy` | string |
| `refreshHours` | integer |
| `remark` | string |
| `updatedAt` | Time (RFC 3339) |
| `url` | string |

### webservice.IdentityHeader

| Field | Type |
| --- | --- |
| `field` | string |
| `header` | string |

### webservice.KnockGrant

| Field | Type |
| --- | --- |
| `minutes` | integer |
| `probeV4` | string |
| `probeV6` | string |
| `rule` | string |
| `v6Prefix` | integer |

### webservice.Listener

| Field | Type |
| --- | --- |
| `acceptProxyProtocol` | boolean |
| `accessPort` | integer |
| `accessScheme` | string |
| `autoFirewall` | boolean |
| `countries` | Array of string |
| `countryMode` | string |
| `default` | `webservice.Site` |
| `ech` | `webservice.ECHSettings` |
| `enable` | boolean |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `key` | string |
| `listenIp` | string |
| `minTls` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `remark` | string |
| `sites` | Array of `webservice.Site` |
| `tls` | boolean |

### webservice.ListenerView

| Field | Type |
| --- | --- |
| `acceptProxyProtocol` | boolean |
| `accessPort` | integer |
| `accessScheme` | string |
| `autoFirewall` | boolean |
| `countries` | Array of string |
| `countryMode` | string |
| `default` | `webservice.Site` |
| `ech` | `webservice.ECHSettings` |
| `enable` | boolean |
| `error` | string |
| `firewall` | string |
| `firewallFailed` | boolean |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `key` | string |
| `listenIp` | string |
| `minTls` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `remark` | string |
| `running` | boolean |
| `siteCerts` | Map of Array of `webservice.SiteCert` |
| `sites` | Array of `webservice.Site` |
| `stats` | Map of Map of integer |
| `tls` | boolean |
| `upstreams` | Map of Array of `webservice.UpstreamStatus` |

### webservice.Location

| Field | Type |
| --- | --- |
| `action` | string |
| `cleanUrls` | boolean |
| `contentType` | string |
| `deny` | string |
| `keepPath` | boolean |
| `listDir` | boolean |
| `notFoundPage` | string |
| `panel` | string |
| `prefix` | string |
| `redirectCode` | integer |
| `redirectTo` | string |
| `requestHeaders` | Array of string |
| `root` | string |
| `spaFallback` | boolean |
| `statusCode` | integer |
| `stripPrefix` | boolean |
| `targets` | Array of string |
| `text` | string |
| `upstreamH2c` | boolean |

### webservice.LoginPage

| Field | Type |
| --- | --- |
| `background` | string |
| `bgDim` | integer |
| `color` | string |
| `css` | string |
| `hideBrand` | boolean |
| `logo` | string |
| `style` | string |
| `subtitle` | string |
| `title` | string |

### webservice.LoginPageView

| Field | Type |
| --- | --- |
| `loginPage` | `webservice.LoginPage` |
| `siteStyles` | Map of integer |
| `styles` | Array of string |

### webservice.LoginPreviewRequest

| Field | Type |
| --- | --- |
| `loginPage` | `webservice.LoginPage` |
| `state` | string |
| `styles` | Array of string |

### webservice.LoginStylePreview

| Field | Type |
| --- | --- |
| `html` | string |
| `id` | string |

### webservice.Maintenance

| Field | Type |
| --- | --- |
| `backends` | Array of string |
| `days` | Array of integer |
| `duration` | integer |
| `enable` | boolean |
| `end` | string |
| `force` | boolean |
| `key` | string |
| `kind` | string |
| `name` | string |
| `remark` | string |
| `sites` | Array of string |
| `start` | string |

### webservice.OIDCClient

| Field | Type |
| --- | --- |
| `allow` | Array of string |
| `id` | string |
| `name` | string |
| `public` | boolean |
| `redirectUris` | Array of string |
| `remark` | string |
| `secret` | string |

### webservice.OIDCSettings

| Field | Type |
| --- | --- |
| `clients` | Array of `webservice.OIDCClient` |
| `enable` | boolean |
| `issuer` | string |
| `signingKey` | string |

### webservice.Panel

| Field | Type |
| --- | --- |
| `altBadge` | boolean |
| `altClick` | string |
| `authGroups` | Array of string |
| `background` | string |
| `bgBlur` | integer |
| `bgDim` | integer |
| `cardStyle` | string |
| `columns` | integer |
| `defaultEngine` | integer |
| `description` | string |
| `enable` | boolean |
| `engines` | Array of `webservice.PanelEngine` |
| `favicon` | string |
| `foldNet` | boolean |
| `footer` | string |
| `footerUrl` | string |
| `gap` | integer |
| `group` | string |
| `groupCount` | boolean |
| `hideAppName` | boolean |
| `hideBrand` | boolean |
| `hideFooter` | boolean |
| `hideGo` | boolean |
| `hideLock` | boolean |
| `hideSkin` | boolean |
| `homeIcon` | string |
| `icon` | string |
| `iconSize` | integer |
| `key` | string |
| `lanCidrs` | Array of string |
| `links` | Array of `webservice.PanelLink` |
| `maxWidth` | integer |
| `mobileColumns` | integer |
| `name` | string |
| `remark` | string |
| `showLang` | boolean |
| `skin` | string |
| `subtitle` | string |
| `tabTitle` | string |
| `theme` | string |
| `title` | string |

### webservice.PanelAlt

| Field | Type |
| --- | --- |
| `name` | string |
| `url` | string |

### webservice.PanelEngine

| Field | Type |
| --- | --- |
| `authOnly` | boolean |
| `name` | string |
| `url` | string |

### webservice.PanelFaviconRequest

| Field | Type |
| --- | --- |
| `urls` | Array of string |

### webservice.PanelFaviconResult

| Field | Type |
| --- | --- |
| `from` | string |
| `icon` | string |
| `source` | string |

### webservice.PanelIconView

| Field | Type |
| --- | --- |
| `cat` | string |
| `color` | string |
| `id` | string |
| `name` | string |
| `src` | string |
| `srcDark` | string |

### webservice.PanelLink

| Field | Type |
| --- | --- |
| `alts` | Array of `webservice.PanelAlt` |
| `authOnly` | boolean |
| `color` | string |
| `description` | string |
| `group` | string |
| `hide` | boolean |
| `hideDesc` | boolean |
| `hideName` | boolean |
| `icon` | string |
| `lanUrl` | string |
| `mdns` | boolean |
| `name` | string |
| `sameTab` | boolean |
| `size` | string |
| `url` | string |

### webservice.PanelPreview

| Field | Type |
| --- | --- |
| `html` | string |

### webservice.PanelPreviewRequest

| Field | Type |
| --- | --- |
| `lan` | boolean |
| `panel` | `webservice.Panel` |

### webservice.PathRule

| Field | Type |
| --- | --- |
| `auth` | string |
| `ipList` | Array of string |
| `ipMode` | string |
| `ipSets` | Array of string |
| `prefix` | string |

### webservice.Point

| Field | Type |
| --- | --- |
| `bytes` | integer |
| `p50` | number |
| `p95` | number |
| `requests` | integer |
| `s4xx` | integer |
| `s5xx` | integer |
| `t` | integer |

### webservice.PreFilter

| Field | Type |
| --- | --- |
| `action` | string |
| `denyPaths` | Array of string |
| `denySubstrings` | Array of string |
| `denyUserAgents` | Array of string |
| `enable` | boolean |
| `headerRules` | Array of `webservice.HeaderCheckRule` |

### webservice.Rate

| Field | Type |
| --- | --- |
| `bps` | number |
| `qps` | number |
| `qps60` | number |
| `upBps` | number |

### webservice.RateLimit

| Field | Type |
| --- | --- |
| `burst` | integer |
| `enable` | boolean |
| `maxConns` | integer |
| `rate` | number |
| `rules` | Array of `webservice.RateLimitRule` |
| `rulesOff` | boolean |
| `siteOff` | boolean |

### webservice.RateLimitRule

| Field | Type |
| --- | --- |
| `burst` | integer |
| `keyBy` | string |
| `maxConns` | integer |
| `methods` | Array of string |
| `path` | string |
| `rate` | number |

### webservice.RatePoint

| Field | Type |
| --- | --- |
| `bytes` | integer |
| `requests` | integer |
| `t` | integer |
| `up` | integer |

### webservice.ReplayBucket

| Field | Type |
| --- | --- |
| `active` | integer |
| `bps` | number |
| `ips` | integer |
| `issue` | boolean |
| `qps` | number |
| `t` | integer |

### webservice.ReplayIndex

| Field | Type |
| --- | --- |
| `bucket` | integer |
| `buckets` | Array of `webservice.ReplayBucket` |
| `end` | integer |
| `frames` | integer |
| `from` | integer |
| `limit` | integer |
| `samples` | integer |
| `settings` | `webservice.ReplaySettings` |
| `start` | integer |
| `step` | integer |
| `to` | integer |
| `used` | integer |

### webservice.ReplayMeta

| Field | Type |
| --- | --- |
| `end` | integer |
| `frameEnd` | integer |
| `frameStart` | integer |
| `next` | integer |
| `prev` | integer |
| `start` | integer |
| `step` | integer |

### webservice.ReplaySettings

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `sizeMB` | integer |

### webservice.Rewrite

| Field | Type |
| --- | --- |
| `code` | integer |
| `pattern` | string |
| `redirect` | boolean |
| `to` | string |

### webservice.RouteMatchListener

| Field | Type |
| --- | --- |
| `cert` | `webservice.SiteCert` |
| `entry` | string |
| `error` | string |
| `listener` | string |
| `listenerName` | string |
| `location` | string |
| `outcome` | string |
| `port` | integer |
| `redirectTo` | string |
| `rule` | string |
| `running` | boolean |
| `site` | `webservice.RouteMatchSite` |
| `status` | integer |
| `steps` | Array of `webservice.RouteMatchStep` |

### webservice.RouteMatchResult

| Field | Type |
| --- | --- |
| `candidates` | Array of `webservice.RouteMatchListener` |
| `clientIp` | string |
| `host` | string |
| `method` | string |
| `path` | string |
| `port` | integer |
| `revision` | string |
| `scheme` | string |
| `url` | string |

### webservice.RouteMatchSite

| Field | Type |
| --- | --- |
| `default` | boolean |
| `domain` | string |
| `key` | string |
| `matchKind` | string |
| `name` | string |
| `type` | string |

### webservice.RouteMatchStep

| Field | Type |
| --- | --- |
| `code` | string |
| `params` | Map of string |
| `runtime` | boolean |
| `verdict` | string |

### webservice.Settings

| Field | Type |
| --- | --- |
| `authMarkerKey` | string |
| `authSecret` | string |
| `authUsers` | Array of `webservice.AuthUser` |
| `autoBanSeconds` | integer |
| `enable` | boolean |
| `lanCidrs` | Array of string |
| `logRequestHeaders` | Array of string |
| `oauthCallbackBase` | string |
| `oauthProviders` | Array of `thirdauth.Provider` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `realIPFrom` | Array of string |
| `realIPHeaders` | Array of string |
| `realPortHeader` | string |
| `selfServicePassword` | boolean |
| `ssoDomain` | string |
| `ssoDomains` | Array of string |
| `trustedProxies` | Array of string |

### webservice.ShareLink

| Field | Type |
| --- | --- |
| `expiresAt` | Time (RFC 3339) |
| `key` | string |
| `maxUses` | integer |
| `name` | string |
| `pathPrefix` | string |
| `token` | string |

### webservice.Site

| Field | Type |
| --- | --- |
| `accessLog` | boolean |
| `adminPass` | boolean |
| `asnMode` | string |
| `asns` | Array of integer |
| `authOptional` | boolean |
| `basicAuth` | boolean |
| `cache` | `webservice.CacheConfig` |
| `cleanUrls` | boolean |
| `clientTimeouts` | `webservice.ClientTimeouts` |
| `compress` | boolean |
| `contentType` | string |
| `cors` | boolean |
| `countries` | Array of string |
| `countryMode` | string |
| `denyClose` | boolean |
| `disableKeepAlives` | boolean |
| `domains` | Array of string |
| `enable` | boolean |
| `errorPage` | `webservice.ErrorPageOptions` |
| `favicon` | string |
| `forwardAdminCookies` | boolean |
| `forwardAuth` | `webservice.ForwardAuth` |
| `forwardedHeaders` | boolean |
| `group` | string |
| `health` | `webservice.HealthCheck` |
| `identityHeaders` | Array of `webservice.IdentityHeader` |
| `insecureSkipVerify` | boolean |
| `ipDenyList` | Array of string |
| `ipDenySets` | Array of string |
| `ipList` | Array of string |
| `ipMode` | string |
| `ipSets` | Array of string |
| `keepPath` | boolean |
| `key` | string |
| `knock` | string |
| `knockGrant` | `webservice.KnockGrant` |
| `knockLan` | boolean |
| `knockLanCidrs` | Array of string |
| `lbPolicy` | string |
| `listDir` | boolean |
| `locations` | Array of `webservice.Location` |
| `loginStyle` | string |
| `name` | string |
| `notFoundPage` | string |
| `oauthUsers` | Array of string |
| `panel` | string |
| `passAuthCookies` | boolean |
| `preFilter` | `webservice.PreFilter` |
| `rateLimit` | `webservice.RateLimit` |
| `redirectCode` | integer |
| `redirectTo` | string |
| `remark` | string |
| `requestHeaders` | Array of string |
| `responseHeaders` | Array of string |
| `rewrites` | Array of `webservice.Rewrite` |
| `robots` | string |
| `robotsText` | string |
| `root` | string |
| `rules` | Array of `webservice.PathRule` |
| `sendProxyProtocol` | boolean |
| `shareLinks` | Array of `webservice.ShareLink` |
| `sharedUsers` | boolean |
| `spaFallback` | boolean |
| `statusCode` | integer |
| `targets` | Array of string |
| `text` | string |
| `timeouts` | `webservice.BackendTimeouts` |
| `trustAuthUsers` | boolean |
| `trustBackendAuth` | boolean |
| `type` | string |
| `upstreamH2c` | boolean |
| `upstreamProxy` | string |
| `upstreamSniFromHost` | boolean |
| `useTargetHost` | boolean |
| `userHeader` | string |
| `userRoutes` | Array of `webservice.UserRoute` |
| `users` | Array of string |
| `waf` | string |
| `webAuth` | boolean |

### webservice.SiteBatchCountry

| Field | Type |
| --- | --- |
| `countries` | Array of string |
| `mode` | string |

### webservice.SiteBatchOptions

| Field | Type |
| --- | --- |
| `accessLog` | boolean |
| `compress` | boolean |
| `cors` | boolean |
| `country` | `webservice.SiteBatchCountry` |
| `denyClose` | boolean |
| `errorPage` | `webservice.ErrorPageStyle` |
| `forwardedHeaders` | boolean |
| `waf` | string |

### webservice.SiteBatchRequest

| Field | Type |
| --- | --- |
| `action` | string |
| `domains` | Array of string |
| `from` | string |
| `move` | `webservice.SiteMoveTarget` |
| `options` | `webservice.SiteBatchOptions` |
| `sites` | Array of `webservice.SiteRef` |
| `to` | string |

### webservice.SiteBatchResult

| Field | Type |
| --- | --- |
| `changed` | integer |
| `moved` | Array of `webservice.SiteMoved` |
| `unchanged` | integer |

### webservice.SiteCert

| Field | Type |
| --- | --- |
| `domain` | string |
| `name` | string |
| `notAfter` | Time (RFC 3339) |

### webservice.SiteMoveTarget

| Field | Type |
| --- | --- |
| `after` | string |
| `before` | string |
| `group` | string |
| `listener` | string |

### webservice.SiteMoved

| Field | Type |
| --- | --- |
| `from` | `webservice.SiteRef` |
| `to` | `webservice.SiteRef` |

### webservice.SiteRef

| Field | Type |
| --- | --- |
| `listener` | string |
| `site` | string |

### webservice.SiteSharedUsers

| Field | Type |
| --- | --- |
| `disableAuth` | boolean |
| `listener` | string |
| `sharedUsers` | boolean |
| `site` | string |

### webservice.SiteStatsView

| Field | Type |
| --- | --- |
| `blocked` | Map of integer |
| `bytesOut` | integer |
| `series` | Array of `webservice.Point` |
| `status` | Map of integer |
| `topCountries` | Array of `webservice.TopItem` |
| `topIps` | Array of `webservice.TopItem` |
| `upstreams` | Array of `webservice.UpstreamStatus` |

### webservice.SiteTemplateView

| Field | Type |
| --- | --- |
| `key` | string |
| `listener` | string |
| `listenerName` | string |
| `name` | string |
| `omitted` | Array of string |
| `site` | Map of Any |

### webservice.SunPanelIconStats

| Field | Type |
| --- | --- |
| `builtin` | integer |
| `fallback` | integer |
| `iconify` | integer |
| `inline` | integer |
| `remote` | integer |
| `text` | integer |

### webservice.SunPanelImportResult

| Field | Type |
| --- | --- |
| `appVersion` | string |
| `format` | string |
| `groups` | integer |
| `icons` | `webservice.SunPanelIconStats` |
| `links` | Array of `webservice.PanelLink` |
| `notes` | Array of `webservice.SunPanelNote` |
| `total` | integer |

### webservice.SunPanelNote

| Field | Type |
| --- | --- |
| `group` | string |
| `kind` | string |
| `name` | string |
| `value` | string |

### webservice.TopItem

| Field | Type |
| --- | --- |
| `count` | integer |
| `key` | string |

### webservice.TopoAction

| Field | Type |
| --- | --- |
| `id` | string |
| `kind` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |

### webservice.TopoIP

| Field | Type |
| --- | --- |
| `active` | integer |
| `activeAt` | Map of integer |
| `ip` | string |
| `last` | integer |
| `nodes` | Array of string |

### webservice.TopoListener

| Field | Type |
| --- | --- |
| `actions` | Array of `webservice.TopoAction` |
| `active` | integer |
| `enable` | boolean |
| `error` | string |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `id` | string |
| `key` | string |
| `listenIp` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `proxyProtocol` | boolean |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `running` | boolean |
| `sites` | Array of `webservice.TopoSite` |
| `tls` | boolean |

### webservice.TopoPath

| Field | Type |
| --- | --- |
| `active` | integer |
| `bytes` | integer |
| `id` | string |
| `kind` | string |
| `prefix` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `target` | string |

### webservice.TopoSite

| Field | Type |
| --- | --- |
| `accessLog` | boolean |
| `active` | integer |
| `blocked` | Map of integer |
| `closed` | integer |
| `default` | boolean |
| `domains` | Array of string |
| `enable` | boolean |
| `errors` | integer |
| `group` | string |
| `guards` | Array of string |
| `id` | string |
| `key` | string |
| `name` | string |
| `paths` | Array of `webservice.TopoPath` |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `running` | boolean |
| `status` | Map of integer |
| `target` | string |
| `type` | string |
| `upstreams` | Array of `webservice.TopoUpstream` |

### webservice.TopoUpstream

| Field | Type |
| --- | --- |
| `backup` | boolean |
| `bytes` | integer |
| `conns` | integer |
| `healthy` | boolean |
| `id` | string |
| `match` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `scope` | string |
| `url` | string |
| `weight` | integer |

### webservice.TopologyView

| Field | Type |
| --- | --- |
| `active` | integer |
| `enabled` | boolean |
| `focus` | string |
| `ipTotal` | integer |
| `ipTruncated` | boolean |
| `ips` | Array of `webservice.TopoIP` |
| `listeners` | Array of `webservice.TopoListener` |
| `rate` | `webservice.Rate` |
| `replay` | `webservice.ReplayMeta` |
| `requests` | integer |
| `series` | Array of `webservice.RatePoint` |
| `seriesStep` | integer |
| `time` | integer |
| `window` | integer |

### webservice.UpstreamStatus

| Field | Type |
| --- | --- |
| `backup` | boolean |
| `bytes` | integer |
| `conns` | integer |
| `healthy` | boolean |
| `match` | string |
| `requests` | integer |
| `scope` | string |
| `url` | string |
| `weight` | integer |

### webservice.UserRoute

| Field | Type |
| --- | --- |
| `targets` | Array of string |
| `users` | Array of string |

### webservice.UserSite

| Field | Type |
| --- | --- |
| `basicAuth` | boolean |
| `default` | boolean |
| `domains` | Array of string |
| `enable` | boolean |
| `forwardAuth` | boolean |
| `group` | string |
| `listener` | string |
| `listenerEnable` | boolean |
| `listenerName` | string |
| `name` | string |
| `otherAuth` | boolean |
| `port` | integer |
| `sharedUsers` | boolean |
| `site` | string |
| `tls` | boolean |
| `type` | string |
| `webAuth` | boolean |

### webservice.UsersRequest

| Field | Type |
| --- | --- |
| `authUsers` | Array of `webservice.AuthUser` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `selfServicePassword` | boolean |
| `sites` | Array of `webservice.SiteSharedUsers` |
| `ssoDomain` | string |
| `ssoDomains` | Array of string |

### webservice.UsersView

| Field | Type |
| --- | --- |
| `authUsers` | Array of `webservice.AuthUser` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `selfServicePassword` | boolean |
| `sites` | Array of `webservice.UserSite` |
| `ssoDomains` | Array of string |

### webservice.asnSearchResult

| Field | Type |
| --- | --- |
| `items` | Array of `geoip.ASNResult` |
| `loaded` | boolean |
| `total` | integer |

### webservice.banRequest

| Field | Type |
| --- | --- |
| `key` | string |
| `seconds` | integer |

### webservice.cachePurgeRequest

| Field | Type |
| --- | --- |
| `listener` | string |
| `path` | string |
| `site` | string |

### webservice.cachePurgeResult

| Field | Type |
| --- | --- |
| `bytes` | integer |
| `enabled` | boolean |
| `entries` | integer |
| `maxBytes` | integer |
| `removed` | integer |

### webservice.closeConnRequest

| Field | Type |
| --- | --- |
| `banSeconds` | integer |
| `id` | string |
| `listener` | string |
| `site` | string |

### webservice.closeConnResult

| Field | Type |
| --- | --- |
| `banKey` | string |
| `closed` | integer |

### webservice.diagnoseRequest

| Field | Type |
| --- | --- |
| `domain` | string |
| `listener` | string |
| `publicIps` | Array of string |
| `site` | string |

### webservice.geoipDownload

| Field | Type |
| --- | --- |
| `proxy` | string |
| `url` | string |

### webservice.totpRequest

| Field | Type |
| --- | --- |
| `name` | string |

### webservice.totpResponse

| Field | Type |
| --- | --- |
| `secret` | string |
| `url` | string |

### webterminal.Connection

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `local` | `webterminal.LocalConfig` |
| `name` | string |
| `quickAccessDirs` | Array of string |
| `remark` | string |
| `ssh` | `webterminal.SSHConfig` |
| `telnet` | `webterminal.TelnetConfig` |
| `type` | string |

### webterminal.Credential

| Field | Type |
| --- | --- |
| `authType` | string |
| `enable` | boolean |
| `key` | string |
| `keyFile` | string |
| `name` | string |
| `passphrase` | string |
| `password` | string |
| `privateKey` | string |
| `remark` | string |
| `username` | string |

### webterminal.LocalConfig

| Field | Type |
| --- | --- |
| `env` | Map of string |
| `shell` | string |
| `workDir` | string |

### webterminal.Proxy

| Field | Type |
| --- | --- |
| `enabled` | boolean |
| `host` | string |
| `password` | string |
| `port` | integer |
| `type` | string |
| `username` | string |

### webterminal.SSHConfig

| Field | Type |
| --- | --- |
| `authType` | string |
| `credentialKey` | string |
| `host` | string |
| `hostKey` | string |
| `hostKeyType` | string |
| `keepAlive` | integer |
| `keyFile` | string |
| `passphrase` | string |
| `password` | string |
| `port` | integer |
| `privateKey` | string |
| `proxy` | `webterminal.Proxy` |
| `timeout` | integer |
| `username` | string |
| `workDir` | string |

### webterminal.TelnetConfig

| Field | Type |
| --- | --- |
| `host` | string |
| `password` | string |
| `port` | integer |
| `proxy` | `webterminal.Proxy` |
| `timeout` | integer |
| `username` | string |

### wireguard.Instance

| Field | Type |
| --- | --- |
| `addresses` | string |
| `autoFirewall` | boolean |
| `driver` | string |
| `enable` | boolean |
| `forward` | boolean |
| `group` | string |
| `ifName` | string |
| `key` | string |
| `listenPort` | integer |
| `masquerade` | boolean |
| `mtu` | integer |
| `name` | string |
| `peers` | Array of `wireguard.Peer` |
| `privateKey` | string |
| `publicEndpoint` | string |
| `remark` | string |

### wireguard.KeyPair

| Field | Type |
| --- | --- |
| `privateKey` | string |
| `publicKey` | string |

### wireguard.Peer

| Field | Type |
| --- | --- |
| `allowedIPs` | string |
| `clientAllowedIPs` | string |
| `clientDNS` | string |
| `enable` | boolean |
| `endpoint` | string |
| `keepalive` | integer |
| `name` | string |
| `presharedKey` | string |
| `privateKey` | string |
| `publicKey` | string |
| `remark` | string |

### wireguard.PeerConfigView

| Field | Type |
| --- | --- |
| `config` | string |
| `name` | string |

### wireguard.PeerStatus

| Field | Type |
| --- | --- |
| `endpoint` | string |
| `lastHandshake` | Time (RFC 3339) |
| `name` | string |
| `online` | boolean |
| `publicKey` | string |
| `rx` | integer |
| `tx` | integer |

### wireguard.StatusView

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `error` | string |
| `iface` | string |
| `key` | string |
| `kind` | string |
| `listenPort` | integer |
| `name` | string |
| `notes` | Array of string |
| `online` | integer |
| `peers` | Array of `wireguard.PeerStatus` |
| `publicKey` | string |
| `status` | string |

### wol.AgentInfo

| Field | Type |
| --- | --- |
| `addr` | string |
| `host` | string |
| `lastSeen` | integer |
| `online` | boolean |
| `os` | string |
| `since` | integer |
| `version` | string |

### wol.BemfaSettings

| Field | Type |
| --- | --- |
| `enable` | boolean |
| `uid` | string |

### wol.BemfaStatus

| Field | Type |
| --- | --- |
| `connected` | boolean |
| `error` | string |
| `since` | integer |
| `topics` | integer |

### wol.Device

| Field | Type |
| --- | --- |
| `agentToken` | string |
| `bemfaTopic` | string |
| `broadcastIps` | Array of string |
| `checkAddr` | string |
| `checkMode` | string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `macs` | Array of string |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `repeat` | integer |
| `shutdownCommand` | string |
| `shutdownConn` | string |
| `shutdownHttp` | `wol.HTTPAction` |
| `shutdownMode` | string |

### wol.HTTPAction

| Field | Type |
| --- | --- |
| `body` | string |
| `headers` | Array of string |
| `insecure` | boolean |
| `method` | string |
| `url` | string |

### wol.SSHTarget

| Field | Type |
| --- | --- |
| `host` | string |
| `key` | string |
| `name` | string |
| `trusted` | boolean |

### wol.bemfaView

| Field | Type |
| --- | --- |
| `settings` | `wol.BemfaSettings` |
| `status` | `wol.BemfaStatus` |

### wol.powerRequest

| Field | Type |
| --- | --- |
| `action` | string |

### wol.shutdownResult

| Field | Type |
| --- | --- |
| `output` | string |


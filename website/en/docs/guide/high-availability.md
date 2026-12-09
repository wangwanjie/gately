# High Availability

Gately has no built-in clustering. To avoid a single point of failure, run two Gately machines in active/standby mode with [keepalived](https://www.keepalived.org/): keepalived floats a virtual IP (VIP) between the two machines, and the router's port mapping or DNS points to that VIP. When the primary node fails, the VIP moves to the standby node within seconds. You can also replace keepalived with an existing load balancer (HAProxy, a cloud load balancer, and so on).

The setup has three parts:

1. **Health check**: `/api/health` tells keepalived or the load balancer whether this machine can keep serving;
2. **Configuration sync**: the primary node periodically copies shared configuration such as sites and port forwarding to the standby node, which applies it on restart through [declarative configuration](/en/docs/guide/configuration#apply);
3. **Certificates**: the standby node [fetches certificates](/en/docs/modules/ssl#url) from the primary node, and only the primary node issues and renews them.

## Health check {#health}

`GET /api/health` needs no sign-in. When this machine is healthy it returns 200 with `{"status":"ok"}`; otherwise it returns 503 with `{"status":"unavailable"}`. The response contains nothing else.

- By default it checks the Web service, port forwarding and protocol routing (modules that are not enabled are skipped). If any module has a listener that failed to start (port in use, invalid certificate and so on), the result is unavailable, matching the red status on the overview page;
- `?modules=webservice,portforward` checks only the listed modules instead; a listed module that is not enabled or does not exist counts as unavailable. An empty `?modules=` only checks that the process and the admin UI respond. Without login only `webservice`, `portforward` and `protoroute` may be listed and other modules return 400; with any valid API token or a login session any module may be listed (e.g. `?modules=webservice,frp`);
- The endpoint is served on the admin port, so bans, LAN-only access and hidden admin port still apply. When a [Secure entry](/en/docs/guide/hardening) is set, the request must carry any valid [API token](/en/docs/reference/api) (`Authorization: Bearer gtl_xxxx`). Create a dedicated token with only the read permission of "Metrics (Prometheus)".

```bash
curl -fsS http://127.0.0.1:16680/api/health
```

In Docker Compose it can serve as the container health check (the image includes curl):

```yaml
services:
  gately:
    healthcheck:
      test: ["CMD", "curl", "-fsS", "-o", "/dev/null", "http://127.0.0.1:16680/api/health"]
      interval: 30s
      timeout: 5s
      retries: 3
```

Docker only marks the container as unhealthy and does not restart it; use a tool such as autoheal for automatic restarts.

## Deployment steps

The example below uses two LAN hosts: primary node `192.168.1.11`, standby node `192.168.1.12`, VIP `192.168.1.10`, NIC `eth0`, and the default admin port 16680.

### 1. Install Gately on both machines

Install Gately on each machine and complete the first sign-in. Administrator accounts, API tokens and global settings stay independent on each machine. For Docker, use `network_mode: host`, or at least map data-plane ports such as 80 and 443 to all addresses of the host.

Leave the Web service listen address empty (all addresses). Do not enter the VIP or the IP of one machine: the standby node must be able to listen successfully while it does not hold the VIP, otherwise its health check stays unavailable. Use site backend addresses that both machines can reach; `127.0.0.1` works only if the backend service runs on both machines.

### 2. Configuration sync

Change shared configuration only on the primary node. The script below runs on the primary node: it compares file contents, and when something changed it copies the files to the standby node's declarative configuration directory and restarts Gately there. The primary node needs SSH key access to the standby node, and both sides need rsync.

```bash
#!/bin/sh
# Run on the primary node: sync shared configuration to the standby node and restart Gately there when content changed
set -eu
SRC_DIR=/etc/gately                     # config directory on the primary node
PEER=root@192.168.1.12                  # SSH address of the standby node
APPLY_DIR=/etc/gately-shared            # declarative configuration directory on the standby node
FILES="webservice.json portforward.json protoroute.json waf.json"
RESTART="systemctl restart gately"      # for Docker use: docker restart gately

cd "${SRC_DIR}"
set --
for f in ${FILES}; do
  if [ -f "${f}" ]; then
    set -- "$@" "${f}"
  fi
done
if [ "$#" -eq 0 ]; then
  exit 0
fi
# -c compares by content, -i prints output only for changed files
changed=$(rsync -ci --chmod=F600 "$@" "${PEER}:${APPLY_DIR}/")
if [ -n "${changed}" ]; then
  ssh "${PEER}" "${RESTART}"
fi
```

Create the directory on the standby node first: `install -d -m 700 /etc/gately-shared`. Run the script every minute with cron or a systemd timer. Start the standby node with `-apply /etc/gately-shared` (for Docker, set the environment variable `GATELY_APPLY_DIR` and mount the directory). On every start Gately overwrites the config directory with the files in that directory, and the old content is kept in the config history. `APPLY_DIR` contains secrets like the config directory does, so keep its permissions at 0700.

Synced files:

| File | Content |
| --- | --- |
| `webservice.json` | Web service listeners, sites, access control, site users and navigation panels; it also holds the signing key of web authentication, so a visitor's site sign-in on the primary node stays valid after switching to the standby node |
| `portforward.json` | Port forwarding rules |
| `protoroute.json` | Protocol routing rules |
| `waf.json` | WAF instances and rules |

Sync these as needed: `guard.json` (intrusion protection rules), `knock.json` (port knocking), `fileusers.json` and the file service configuration. Keep the files below independent on each machine and do not sync them:

- `account.json`, `tokens.json`, `gately.json`: administrator account, tokens and global settings (including the admin port); `-apply` already refuses to overwrite the first two;
- `ssl.json`: certificates are issued by the primary node, and the standby node gets them as described in the next step;
- `ddns.json`, `stun.json`, `cron.json`, `backup.json`, `notify.json`: scheduled tasks and outbound actions would run twice if both machines ran them, so configure them only on the primary node;
- Networking configuration for Tailscale, NetBird, EasyTier, frp, cloudflared and similar: it contains node identities, and copying it makes the two machines conflict;
- Runtime data: logs, visitor audit, ban lists, traffic statistics, `fwopen-*.json` and so on.

Changes made to synced files on the standby node are overwritten at the next sync, so change them on the primary node and wait for the sync.

### 3. Certificates

The primary node issues and renews certificates as usual. DNS-01 validation is recommended, because HTTP-01 requires the VIP to be on the primary node at that moment. On the standby node, add a certificate with the "Fetch from URL" source for each certificate, using the primary node's addresses:

```text
http://192.168.1.11:16680/api/ssl/certs/<cert-key>/download?type=pem
http://192.168.1.11:16680/api/ssl/certs/<cert-key>/download?type=key
```

Set the request header to `Authorization: Bearer <API token on the primary node>`. The token needs write access to the certificate module (the download includes the private key). The standby node fetches every 30 minutes and keeps using the existing certificate while the primary node is offline. Sites match certificates by domain name, so the certificate keys on the two machines do not have to be the same. If the primary has [admin HTTPS](/en/docs/guide/hardening) enabled, use the `https://` address instead; the download contains the private key, so always use HTTPS when the two machines are not on a trusted LAN.

### 4. keepalived

Install keepalived on both machines (Debian/Ubuntu: `apt install keepalived`). `/etc/keepalived/keepalived.conf` on the primary node:

```text
global_defs {
    script_user root
    enable_script_security
}

vrrp_script chk_gately {
    script "/usr/bin/curl -fsS -o /dev/null --max-time 2 http://127.0.0.1:16680/api/health"
    interval 2
    fall 2
    rise 2
}

vrrp_instance gately {
    state MASTER
    interface eth0
    virtual_router_id 51
    priority 150
    advert_int 1
    authentication {
        auth_type PASS
        auth_pass change-me
    }
    virtual_ipaddress {
        192.168.1.10/24
    }
    track_script {
        chk_gately
    }
}
```

The standby node uses the same file with `state` set to `BACKUP` and `priority` set to `100`. When a "Secure entry" is set, add `-H 'Authorization: Bearer gtl_xxxx'` to the curl command. Without the token the health check keeps returning 404, so that node stays in FAULT and never takes over the VIP.

After the health check fails twice in a row (about 4 seconds), the primary node enters the FAULT state and releases the VIP, and the standby node takes over; when the primary node recovers, the VIP moves back automatically. Finally, point the router's port mapping, internal DNS or DDNS records to the VIP `192.168.1.10`.

### Using a load balancer

With an existing load balancer such as HAProxy, keepalived is not needed: use the two Gately machines as backends and the health check endpoint to decide whether each is available. Example with HTTPS terminated by Gately:

```text
backend gately_https
    mode tcp
    option httpchk GET /api/health
    http-check expect status 200
    server gately1 192.168.1.11:443 check port 16680 send-proxy-v2
    server gately2 192.168.1.12:443 check port 16680 send-proxy-v2 backup
```

`send-proxy-v2` passes the real visitor IP. Turn on "Accept PROXY protocol" on the Gately listener and add the load balancer to "Trusted PROXY sources". Removing `backup` sends traffic to both machines at once; in that case sign-in failure counts, bans, WAF counters and similar state are not shared between the two machines, so pin requests from the same visitor to one machine with session persistence.

## Impact of a switchover

- Established connections (downloads, WebSocket, TCP forwarding) are dropped, and clients reach the new node after reconnecting;
- Site web authentication sign-ins stay valid; admin UI sign-ins are independent on each machine, so manage each machine through its own address;
- While the standby node is in charge, features configured only on the primary node (DDNS, certificate issuance, scheduled tasks, notifications) do not run, and they resume as usual once the primary node recovers;
- Passwords that shared users change themselves and Passkeys they register on the standby node are stored locally there, and the first sync after the primary node recovers overwrites them;
- Visitor audit, logs and traffic statistics are recorded separately on each machine.

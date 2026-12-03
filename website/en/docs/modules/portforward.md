# Port Forwarding

Forward a port that Gately listens on to another device or service.

## Capabilities

- TCP and UDP;
- IPv4 and IPv6, with forwarding between v4 and v6;
- Port ranges and multiple ports;
- Multiple targets with failover;
- Connection limits;
- Traffic statistics and runtime logs;
- Sending the PROXY protocol (v1 / v2) to targets, passing the real client address downstream;
- Source IP access control (allowlist / blocklist), which can reference the subscribed IP lists of Web Services;
- To share one port such as 443 between services by domain or protocol, use [Protocol Routing](/en/docs/modules/protoroute).

## PROXY protocol

Port forwarding only relays TCP, so by default the downstream sees only Gately's own address. Set "PROXY protocol" to v1 or v2 in a rule, and Gately sends a PROXY header right after connecting to the target. The downstream then gets the real client address for logging, rate limiting and access control.

The target must enable the matching receive option, otherwise the connection is rejected. For example:

- haproxy: `bind 192.168.1.8:4434 accept-proxy`;
- nginx: `listen 4435 ssl proxy_protocol;`;
- Gately Web Services: enable "Accept PROXY protocol" on the listener, and add the source to the trusted PROXY sources.

This option applies to TCP only; UDP forwarding is unaffected.

## Connecting to targets through a proxy {#upstream-proxy}

When a target is only reachable through a proxy, enter the proxy address in the rule's "Connect to targets through a proxy" field: it accepts `http://`, `https://` and `socks5://` (`socks5h://`) addresses, optionally with `user:password@`; leave it empty to connect directly; enter `update` to use the update proxy from Settings. HTTP and HTTPS proxies use a CONNECT tunnel and the proxy resolves domain names. The password in the proxy address is masked in the UI and the API, and submitting the mask unchanged keeps the saved password.

The option only applies to TCP; UDP forwarding still connects to the target directly. When the proxy is unreachable or refuses the connection, the visitor's connection is closed and the reason is written to the log.

## Source IP access control

Each rule can use an allowlist or a blocklist that decides by source IP whether traffic is forwarded. The list is built from IPs / subnets typed in by hand and the subscribed IP lists of Web Services; matching any of them counts as being on the list. Subscribed lists are downloaded on schedule by the Web Services module, a refresh takes effect at once, and a list counts as empty until its first download succeeds. Each rule can also set an **Always-deny list** (`ipDenyList` / `ipDenySets`) that works independently of the allowlist or blocklist mode: a matching source is always rejected, checked before the allowlist and blocklist, and an address that is also on the allowlist is rejected too. It takes manual IPs or subnets and subscribed lists, for deny-first setups such as subscribing to a malicious-IP feed while only your own subnets are admitted.

- The check runs before the target is dialed: a TCP connection that fails it is closed, and UDP is checked per packet, so packets that fail are dropped and the packets clients send in existing sessions follow a changed list at once;
- Intrusion Prevention bans come first: a banned address is refused even inside an allowlisted subnet;
- Editing the list does not interrupt listening, and established TCP connections are unaffected;
- The rule card shows how many times sources were refused since Gately started (connections for TCP, packets for UDP), and the debug level of the run log records each refusal;
- When a reverse proxy or another forwarder sits in front of the rule, the source Gately sees is its address;
- You can also pick a port knocking rule as "Require knock": a source address must first knock successfully with fwknop before it can open new connections within the access duration; when set together with a list, both must be satisfied, and no firewall privileges are needed. See [Port Knocking](/en/docs/modules/knock#gately-entries).

When importing from Lucky, the rule's safe mode is converted as well: allowlist mode takes the IPs / subnets of the "whitelist" in Lucky's IP filter, and blocklist mode takes the "blacklist" and the "global blacklist". Upload `lucky_ipfilter.lkcf` (or a full backup) in the same import; IP database, auto-recorded and address range entries cannot be imported, and the import result says so. When the safe mode is off, no list is set; when it points to a custom IP filter rule, the rule's action decides: accept imports as an allowlist and deny as a blocklist (merged with the global blacklist as well).

## Typical scenarios

- Expose NAS service ports through a single entry point;
- Bridge IPv6 and IPv4 traffic;
- Configure a primary and a standby backend for one service.

When the rule list is empty, you can start from a common case: "SSH to a NAS", "Windows Remote Desktop" or "A device's web admin page", each of which opens a prefilled rule form.

## Open firewall port {#auto-firewall}

With "Open firewall port" turned on, Gately allows only the ports this rule is listening on in this host's firewall: consecutive ports are merged into one rule, TCP / UDP and IPv4 / IPv6 follow the rule's protocols, and with a listen address set only connections to that address are allowed. The rule is removed when it is disabled or deleted. See [Web Services · Open firewall port](/en/docs/modules/web#auto-firewall) for when to use it, supported firewalls and allowing ports by hand.

## Deployment tip

Port forwarding listens on host ports directly. For Docker deployments, `--network host` is recommended.

## Groups and sorting

You can give rules a "Group" (up to 64 characters). The list shows groups as collapsible sections: groups appear in the order they first occur, ungrouped rules come last, and the collapsed state is kept in the browser. The search box at the top of the page filters by name, group, listen port or target.

Click "Sort" to enter sort mode. Use the arrows to move rules up and down or to move whole groups. Check several rules and drag any one of them to move them together; dropping onto rules or the header of another group moves them into that group. The toolbar moves the checked rules into a group in one step, or out of their group when the name is left empty. Order and groups only affect the list, and changing them means forwarding is not restarted and open connections stay up.

Hover over a group header and click the pencil button to rename the group: everything in it moves to the new name and keeps its position and order. Choosing a name that is already in use merges the two groups after a confirmation.

## Connection limits and empty connections

Besides "Max connections", each TCP port limits the concurrent connections from a single source (an IPv4 address or an IPv6 /64): by default half of the max connections (128 for the default 256); set "Max connections per source" in a rule or change the default in the global settings. Loopback and private addresses are not limited. Connections over the limit are closed right away, and the run log records this at most once every 10 seconds. When a public relay or front proxy makes every visitor appear as the same source, add its address (IP or CIDR) to "Sources without per-source limit" in the global settings.

A TCP connection on which neither side sends any data within the "First data timeout" (global setting, 60 seconds by default) is closed, freeing slots held by empty connections; server-first protocols such as SSH, FTP and MySQL and client-first protocols such as HTTP and TLS send data immediately and are unaffected. Raise the value (up to 3600 seconds) for protocols where both sides stay silent for a long time after connecting.

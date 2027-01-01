# Tailscale / NetBird / EasyTier / WireGuard / frp / cloudflared

Tailscale, NetBird, EasyTier, frp and cloudflared integrate the official programs as managed processes: automatic restart, logs collected in the UI, and configuration done in the UI. Gately does not bundle these programs; you can install, update and roll them back online from the page. WireGuard is built into Gately and needs no external program; see [WireGuard](#wireguard).

## Online install, update and rollback {#install}

The frp, Cloudflare Tunnel, Tailscale, NetBird, EasyTier, [File Browser](/en/docs/modules/tools#filebrowser) and [rclone Mounts](/en/docs/modules/tools#rclone) pages each have an "online install" card at the bottom:

- **Download and install / Update to latest**: downloads the latest stable release from upstream, verifies it against the SHA-256 recorded upstream, checks that it runs on this machine, installs it into `bin/` under the configuration directory and then restarts the processes that use the program. Nothing is downloaded again when the latest version is already installed;
- **Check for updates**: only queries the latest stable upstream release without downloading; a "New version" tag appears next to the card title when one exists. With [automatic update checks](/en/docs/guide/install#update-check) on, Gately checks installed programs every 12 hours and publishes a `program.update` notification for a new version;
- **Install a version**: enter a version number (for example `v0.65.0` for frp, `2025.8.0` for cloudflared, `1.90.2` for Tailscale); this also works for downgrading;
- **Download proxy**: can be set per program, supports http, https and socks5, and is saved when an install starts; when empty, the update proxy from the About page is used;
- **Previous versions and rollback**: versions replaced by an update or rollback are kept in `bin/.versions/`, at most 3. If a new version has problems, click "Roll back" in the list to switch to an older one; the current version is kept as well, so you can switch back to it later;
- **Uninstall**: deletes the program installed in `bin/` and all previous versions; the module settings are kept. Processes using the program then restart and use a program of the same name in `PATH` if there is one; otherwise they cannot run.

| Program | Source | Installed files |
| --- | --- | --- |
| frp | GitHub fatedier/frp | `frpc`, `frps` |
| cloudflared | GitHub cloudflare/cloudflared | `cloudflared` |
| Tailscale | pkgs.tailscale.com static packages, Linux only | `tailscale`, `tailscaled` |
| NetBird | GitHub netbirdio/netbird, Linux, macOS and Windows | `netbird` |
| EasyTier | GitHub EasyTier/EasyTier, Linux (amd64, arm64, armv7, armhf, arm, mips, mipsel, riscv64, loongarch64), macOS, Windows and FreeBSD | `easytier-core`, `easytier-cli` (the zip from the release; the SHA-256 used for verification is the digest GitHub records) |
| FileBrowser Quantum | GitHub gtsteffaniak/filebrowser | `filebrowser` |

Tailscale has no ready-to-run packages for macOS and Windows; use the official installer and enter its path in the settings. The card tells you when the current platform is unsupported.

## Restore defaults {#reset}

"Restore defaults" in the page header is separate from uninstalling: it stops all processes of the module, resets the settings (including the program path and download proxy) to their defaults and deletes the files Gately generated for it. Installed programs are kept.

| Module | What is cleared |
| --- | --- |
| frp | All frpc / frps instances, proxies and program settings, plus the config files generated under `frp/` |
| Cloudflare Tunnel | All tunnels and program settings |
| Tailscale | All instances and program settings, and the login state in the default state directories; a running Gately-managed tailscaled that uses the default state directory logs out first. Custom state directories and an existing system tailscaled are left alone |
| NetBird | All instances and program settings, and the login state and keys in the default state directories; a running Gately-managed daemon that uses the default state directory logs out first, which removes this machine from the network. Custom state directories and an existing system NetBird service are left alone |
| EasyTier | All instances and program settings, including network secrets; EasyTier keeps no other state in the config directory |
| File Browser | All instances and program settings, plus each instance's users, share links and caches; files in the shared directories stay untouched |
| rclone Mounts | Unmounts all mount points first, then clears mount points, program settings and caches; files on the drive stay untouched |

The old settings are kept in the [config history](/en/docs/guide/audit), so you can restore them after a mistake. To remove a module completely, uninstall the program first, then restore defaults. The API endpoints are `DELETE /api/{module}/install` (uninstall) and `POST /api/{module}/reset` (restore defaults).

## Program location

Executables are looked up in this order:

1. The path set in the module settings;
2. The `bin/` subdirectory of the configuration directory (where online installs go);
3. `PATH`.

When a path is set, the online-installed version is not used, and the card points this out. You can also put the binary into the configuration directory yourself, for example `./gately-data/bin/frpc` in Docker deployments. Tailscale needs both `tailscale` and `tailscaled`; when you use an existing system tailscaled, keep the installed `tailscale` command at the same version as the daemon.

Tokens and keys are stored with 0600 permissions. The cloudflared token is passed through an environment variable, so it does not appear in the process list.

## Tailscale

Multiple instances are supported: each instance runs its own tailscaled (separate state directory, control socket, WireGuard port and process), so one machine can join different tailnets, for example a kernel TUN instance for a remote Headscale and a userspace instance for a local one.

- A new instance's state directory defaults to `tailscale/<instance key>` under the configuration directory; you can also enter an existing state directory (for example the one an earlier tailscale container mounted) to keep the node identity without registering again;
- At most one kernel-mode instance (managed, without userspace networking) can be enabled at a time: tailscaled uses a fixed routing table and firewall mark, so two kernel instances would overwrite each other. Control sockets, state directories and fixed WireGuard ports cannot be shared by two instances either; saving or enabling reports the conflict;
- Editing, enabling or disabling an instance restarts only its own tailscaled, and log sources carry the instance name (such as `tailscaled:home`);
- When upgrading from 0.6.4 or earlier, the old single configuration is migrated to an instance named `tailscale`, with the same state directory, control socket and command line;
- The program paths (tailscaled, tailscale) and the online install are shared by all instances.

Each instance supports:

- Manages `tailscaled` (userspace networking, container-friendly) or attaches to an existing system daemon;
- Auth key or login link, with Headscale supported;
- Subnet routes and exit nodes;
- Node list and SOCKS5 proxy. The proxy has no authentication, so the UI warns when its listen address reaches beyond this machine (such as `0.0.0.0` or a LAN IP); listening on `127.0.0.1` only is recommended;
- Fixed WireGuard UDP port, making it easy to allow direct connections through a firewall;
- **Auto firewall** (managed kernel-mode instances, on by default for new instances, Linux only): tailscaled keeps its own allow rules in a separate table, and firewalls such as OpenWrt fw4 still drop connections coming in on `tailscale0`, so other nodes cannot reach this machine's Tailscale IP or reach subnets through this machine. When on, Gately allows input from that interface and forwarding in and out through it (the interface name set with `--tun` in the extra tailscaled arguments is used when changed), and the fixed WireGuard UDP port as well when one is set. The rules work like EasyTier's auto firewall: restored within 30 seconds after a firewall reload, and removed when the instance is disabled or deleted or Gately exits. Userspace networking and instances that do not manage the daemon have no such switch;
- Extra tailscaled arguments and environment variables. If the host's iptables uses the nf_tables backend, add `TS_DEBUG_FIREWALL_MODE=nftables` to the environment variables, otherwise subnet forwarding will not work.

### Serve / Funnel {#tailscale-serve}

An enabled instance that is connected to the tailnet shows a "Serve / Funnel" rule list in its status card. It maps a local or LAN service to the node's HTTPS address `https://<node>.<tailnet>.ts.net`:

- A rule has a protocol, a port, a path (`/` by default) and a backend address. A bare port means this machine (for example `8080`), or write a full address such as `http://192.168.1.5:5000`; for a backend with a self-signed certificate use `https+insecure://host:port`;
- The protocol is HTTPS (default, port 443 by default) or HTTP (port 80 by default, tailnet only). HTTPS needs the control server to issue certificates; Headscale does not, so `tailscale serve --https` returns `501 Not Implemented` and the list suggests switching to HTTP. Rules answer on the node's MagicDNS name, and requests to the node IP get a 404, so use the address shown in the list;
- By default only devices inside the tailnet can reach it. Turning on **Expose to the internet (Funnel)** makes it reachable by anyone; Funnel only works on ports 443, 8443 and 10000, and all rules on one port must share the same setting;
- Rules are applied one by one in the background after saving, and the list shows whether each rule is active, its address (copyable) and any failure reason. While the instance is not signed in, rules are only saved and are applied once the login completes;
- The rule list is the single source of truth: applying first clears the node's existing Serve configuration and then adds the rules, so entries added by hand on the command line are overwritten (the page shows how many there are); deleting every rule, or disabling or deleting an instance that has rules, clears the configuration too (so with the system tailscaled a Funnel does not stay open outside Gately);
- Enable HTTPS certificates in the Tailscale admin console first; Funnel additionally needs the `funnel` attribute granted to the node in the access controls, and Headscale does not support Funnel. When the command times out waiting for authorization, the error message contains the link to enable it.

### Services: a hostname per app {#tailscale-services}

The "Services" list publishes [Tailscale Services](https://tailscale.com/docs/features/tailscale-services): each app gets its own name in the tailnet, such as `https://flowplan.<tailnet>.ts.net`, without telling apps apart by port or running a separate Tailscale instance for each one.

Steps:

1. Define a tag (for example `tag:server`) under `tagOwners` in the Tailscale access controls, then edit the instance and enter it in "Node tags". Only tagged nodes can host Services, and changing tags may require signing in again;
2. In "Services" on the instance card, add a Service with a name and one or more endpoints. `forgejo`, for example, can have both HTTPS 443 → `3000` and TCP 22 → `2222`;
3. On the Services page of the Tailscale admin console, define a Service with the same name and ports and approve this node, or approve it automatically with `autoApprovers.services` in the access controls. The state then changes from "Waiting for approval" to "Active".

Notes:

- Endpoints can be HTTPS, HTTP or TCP. TCP endpoints can send the PROXY protocol v1 / v2, so a backend that supports it sees the client's Tailscale address; HTTPS needs HTTPS certificates enabled for the tailnet;
- Saving applies only the endpoints that changed, so other Services are not interrupted. Disabling or deleting a Service, or disabling the instance, stops publishing it; Services come back automatically after Gately or the container restarts;
- Services published on the same node from the command line or by other tools are listed by name and left untouched, and they are kept when Serve / Funnel rules are applied;
- Tailscale 1.86 or later is required. Headscale does not support Services, and Tailscale does not support Funnel for a Service.

Creating definitions automatically: by default you define each Service by hand in the Tailscale admin console. Alternatively, create an OAuth client there with only the Services write permission and enter its Client ID and Client Secret under "Create Service definitions automatically" in the advanced settings of the instance:

- Missing definitions are created when you save a Service and updated when its ports or tags change; the comment, addresses and other content set in the console are kept. The ports in the definition always match Gately, because every node hosting a Service must configure all ports in its definition. When several nodes host the same Service, use the same ports on each;
- A Service can be given tags, so that `autoApprovers.services` approves it by tag, for example `"tag:web": ["tag:server"]`. Without such a policy the node still needs approval in the console. Tags you remove in Gately are removed from the definition; tags never entered in Gately are kept, shown grayed out in the list and the editor, and can only be removed in the console;
- If the credentials are invalid or the Tailscale API is unavailable, the list shows the reason; publishing and withdrawing on this machine carry on as usual;
- Deleting or renaming a Service also deletes its old definition from the tailnet; disabling a Service or deleting the whole instance keeps it. If the deletion fails, the list shows the reason and you can retry or keep the definition;
- Gately records which instance manages a definition in its `gately.cn/owners` annotation, and only changes or deletes definitions it manages. A definition with the same name created in the console, by another tool or by another Gately instance is marked as created elsewhere, and is managed by this instance only after you click "Take over". A definition this instance manages stays managed after you edit it in the console; one that was deleted and created again counts as created elsewhere;
- OAuth credentials cannot be used with Headscale or other self-hosted control servers.

## NetBird

Multiple instances are supported: each instance runs its own NetBird daemon (separate state directory, daemon address, WireGuard port and process), so one machine can join different NetBird networks, for example a kernel-mode instance for NetBird Cloud and a userspace instance for a self-hosted management server.

- A new instance's state directory defaults to `netbird/<instance key>` under the configuration directory, and its daemon address to `netbird.sock` in the state directory; you can also enter an existing state directory (for example `/var/lib/netbird` mounted by an earlier NetBird container) to keep the peer identity without registering again;
- At most one kernel-mode instance (managed, without userspace networking) can be enabled at a time: NetBird kernel mode uses a fixed routing table, firewall mark and nftables table, and the default interface name is always `wt0`, so two kernel instances would overwrite each other. State directories and daemon addresses cannot be shared by two instances; managed instances cannot use the same WireGuard port (0 counts as the default 51820, and NetBird silently switches to a random port when the port is taken); managed userspace instances cannot use the same SOCKS5 address (empty counts as `127.0.0.1:1080`). Saving, enabling, batch enabling and copying report the conflict, and in a hand-edited configuration with a conflict, the later conflicting instance does not start and shows the reason;
- The same limit applies to a NetBird service installed separately on the system: before enabling or starting a managed kernel-mode instance, Gately queries the enabled external instances and the system default daemon socket `/var/run/netbird.sock` (when present), and checks for an existing NetBird interface named `wt` plus a number that does not belong to a managed instance. When another connected kernel-mode NetBird is found, saving or enabling reports the conflict and the instance does not start and shows the reason; stop the other service or enable userspace networking for this instance, then restart it. A leftover interface can be removed with `ip link delete wt0`. An external service that uses a different interface name while its daemon socket is not visible (for example not mounted into Docker) cannot be detected, and that combination is not supported;
- Editing, enabling or disabling an instance restarts only its own daemon, and log sources carry the instance name (such as `daemon:home` and `netbird:home`); the login link, device code, peer list and log out are shown per instance too;
- Deleting a managed instance that uses the default state directory logs it out first and then deletes that directory; custom state directories and the migrated old directory are kept so a new instance can reuse them;
- When upgrading from 0.6.4 or earlier, the old single configuration is migrated to an instance named `netbird`, with the same state directory (`netbird` under the configuration directory), daemon address, command line and environment variables;
- The program path and the online install are shared by all instances.

Each instance supports:

- Join a NetBird network on NetBird Cloud or on your own management server (enter its URL);
- Authenticate with a setup key or a login link. On Linux the login link uses device code login and can be opened on any device; on macOS and Windows the login usually has to be completed in a browser on the machine running Gately, so use a setup key when managing it remotely. The link is renewed automatically when it expires;
- Managed `netbird` daemon (userspace networking, container-friendly) or attach to the NetBird service already installed on the system;
- With userspace networking, other peers can reach services on this machine by default (including services listening only on 127.0.0.1; the access policies of the management server still apply), and local programs reach devices in the network through a SOCKS5 proxy (default `127.0.0.1:1080`);
- The SOCKS5 proxy has no authentication, and the UI warns when its listen address reaches beyond this machine. NetBird older than 0.75 ignores the configured address in userspace mode and always serves an unauthenticated SOCKS5 proxy on `0.0.0.0`, through which other devices can reach the network; when Gately manages the daemon and detects such a version it logs a warning. Upgrade to 0.75 or later;
- Network routes, exit nodes and access policies are configured in the NetBird dashboard; in Gately you choose whether to accept routes, act as a routing peer, accept DNS and block inbound connections;
- Peer list with direct or relayed connections, latency and network routes;
- Fixed WireGuard port, extra daemon arguments and environment variables (the advanced `NB_` options in the NetBird docs);
- With userspace networking off, kernel WireGuard is used: it needs root and a TUN device, creates the `wt0` interface and adds its own firewall rules (it allows `wt0` in the input / forward chains of firewalls such as OpenWrt fw4 and puts the interface into the trusted zone on firewalld systems, so NetBird has no Auto firewall switch), and local services must listen on all addresses or on the NetBird address to be reachable from other peers;
- The `netbird` program is about 41 MB and uses about 60 MB of memory, and online install keeps up to 3 old versions in `bin/.versions/`. On routers with little flash, watch the free space: delete old versions in the install card, or put the program on external storage and enter its path in the settings;
- Restore defaults and `POST /api/netbird/instances/{key}/logout` deregister this machine from the management server and remove it from the network; joining again requires authenticating again.

## EasyTier

Multiple instances are supported: each instance runs its own `easytier-core` process, so one machine can join several different networks. Nodes with the same network name and network secret can reach each other. P2P hole punching is tried first; when it fails, traffic goes through a public node or a self-hosted node as relay. Connection protocols include tcp / udp / ws / wss / quic / wg.

- **Network secret**: passed to the process through the `ET_NETWORK_SECRET` environment variable, so it never appears on the command line and is masked in logs. The UI shows a password box with "show / hide", and lists and API responses return a masked value. Without a secret, anyone who knows the network name can join, so a secret is required when sharing a local subnet or allowing the node to act as an exit node; the secret cannot go in the extra arguments (they would appear in the process command line);
- **Peers**: one address per line, for example `tcp://public.easytier.cn:11010`;
- **Listeners**: must be written as `protocol://address:port`. Left empty, the instance listens on no port and only connects outward. When it acts as a relay or public node, these ports must be open in the firewall; with "Auto firewall" on, Gately opens them;
- **Virtual IP**: automatic assignment (DHCP) or a fixed IPv4 address. With neither, the node only forwards traffic and creates no network interface;
- **Running mode**: a TUN interface needs root and `/dev/net/tun`; in Docker it needs `NET_ADMIN` and `/dev/net/tun`. If creating it fails, the instance shows the reason and the process keeps running. "Userspace networking" needs no privileges and suits containers; services inside the network are reached through "port forwarding";
- **No SOCKS5 option**: EasyTier's SOCKS5 listens on all addresses and has no authentication. The bind address of a port forward is yours to fill in, and `127.0.0.1` is recommended; binding to a non-loopback address shows a warning in the UI (the forward entry has no authentication);
- **Other options**: subnet proxy (`proxyNetworks`, mappings such as `192.168.1.0/24->10.1.0.0/24` are allowed), exit nodes (act as an exit / use an exit), latency first, KCP / QUIC proxy (lower latency on networks with UDP packet loss), interface name, and extra arguments and environment variables (for `ET_` options see the EasyTier documentation; read-only accounts and read-only tokens see only the names of environment variables, never the extra arguments);
- **Management port**: Gately picks a random port on `127.0.0.1` for each instance and restricts it to local access. Status (local virtual IP, NAT type, public addresses, listeners, direct / relayed peers, latency, packet loss, traffic) is read through `easytier-cli`; `easytier-core` and `easytier-cli` are installed together;
- **Conflict checks**: instances that are enabled at the same time cannot listen on the same port (TCP and UDP are judged separately), cannot bind the same local forward port, and cannot share an interface name when using TUN; instance names must be unique. The checks run on save, enable and copy;
- Changing an instance restarts only that instance; changing only the group or the remark does not restart it;
- **Auto firewall** (on by default for new instances, Linux only): opens the listener ports (listeners on `127.0.0.1` only are skipped). With a TUN interface it also allows traffic coming in on that interface in the input chain and traffic forwarded through it in the forward chain, so other nodes in the network can reach this machine's virtual IP and the shared LAN subnets. Forwarded traffic going to the interface is limited to replies on established connections and connections started from private addresses (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`), so LAN devices can reach the network through this machine while connections from the WAN side of a router to the network subnets are not let through; when the iptables FORWARD chain jumps to Docker's `DOCKER-USER` or ufw's `ufw-before-forward`, the forwarding rules go after those jumps, so restrictions written there still apply to the interface. The rules carry a Gately marker and are inserted at the top of the existing chains of the system firewall (nftables or iptables of OpenWrt fw4 / fw3, ufw and so on; on firewalld systems `firewall-cmd` is used and the interface goes into the trusted zone), restored within 30 seconds after a firewall reload, and removed when the instance is disabled or deleted or Gately exits. So that the rules exist before the interface appears, Gately gives an instance with no interface name a fixed generated name (`et-` plus 8 hex digits, shown on the instance card), and instances never collide; a name you fill in is used as is. Without a network secret anyone who knows the network name can join, so only ports are opened and the interface is not, and the UI says so. Port forwards are mostly for reaching services in the network from this machine or the LAN and are not opened;
- **OpenWrt / iStoreOS / ImmortalWrt**: with Auto firewall on, there is no need to add the interface and a firewall zone by hand. With it off, the EasyTier TUN interface (default name `tun0`, can be pinned with the interface name option) belongs to no firewall zone, and the fw4 input policy drops by default, so other nodes cannot reach this machine's virtual IP (this machine reaching others works); add the interface to the lan zone by hand: `uci add_list firewall.@zone[0].device='tun0'`, `uci commit firewall`, `/etc/init.d/firewall reload` (`@zone[0]` is usually lan, adjust to the actual zone; use the new name if the interface name was changed). Stripped-down firmware such as ImmortalWrt also has no `/dev/net/tun` by default; install `kmod-tun` first (`apk add kmod-tun` or `opkg install kmod-tun`), otherwise `easytier-core` fails to start and is restarted repeatedly, with the reason shown on the instance; userspace networking is an alternative;
- **Windows**: online installation installs `easytier-core.exe` and `easytier-cli.exe` together with the dependencies in the same directory, `wintun.dll`, `Packet.dll` and `WinDivert64.sys` (the program cannot start without these DLLs); using a TUN interface requires running Gately as administrator (SYSTEM when running as a service);
- The program size depends on the platform: on Linux x86_64 `easytier-core` is about 7.5 MB and `easytier-cli` about 3 MB, on macOS arm64 about 21 MB and 9 MB respectively; the full Windows x86_64 release package (with dependency libraries) is about 32 MB.

On networks where UDP hole punching is difficult (a strict NAT type, or high UDP packet loss to the relay), compare the direct-connection results of EasyTier and Tailscale; EasyTier relay nodes can be chosen freely, including nodes in mainland China.

## WireGuard {#wireguard}

Create a WireGuard interface on this machine to join servers, VPSs, routers (such as MikroTik and OpenWrt) and internal networks into one private network. WireGuard is built into Gately, so no external program needs to be installed. Each instance is one interface and can act as a server (listens on a port and waits for peers to connect) and as a client (connects out to peers that have an address) at the same time, so a single Gately can be the hub of a multi-site network.

- **Interface and driver**: on Linux a kernel WireGuard interface is created first, which gives the best performance and only needs the `NET_ADMIN` capability (included in the official Docker deployment); when the kernel has no WireGuard module, the embedded userspace implementation (wireguard-go) is used automatically, which needs `/dev/net/tun` (add `--device /dev/net/tun` in Docker). The driver can also be pinned under "Advanced". macOS has userspace only, the system assigns the interface name (`utunN`), and Gately must run as root. Windows and FreeBSD are not supported yet. Both drivers expose the same control interface as the official tools, so `wg show` on the host lists the interfaces Gately creates;
- **Interface addresses**: this machine's addresses in the tunnel, for example `10.8.0.1/24`; IPv6 can be added as well (such as `fd08::1/64`), and the prefix length sets the tunnel subnet;
- **Private key**: leave it empty when adding and Gately generates one; the public key is shown in the list and can be copied to the peer in one click; the private key is masked in the UI and the API;
- **Listen port**: as a server, enter a fixed UDP port (`51820` is common) and open it on the router or in the cloud security group; use 0 (random port) if this machine only connects out to peers;
- **Peers**: each peer takes a public key and AllowedIPs, plus an optional preshared key, peer address and keepalive interval:
  - **AllowedIPs** are the addresses sent to and received from that peer: the peer's tunnel address (such as `10.8.0.2/32`) and the LAN subnets behind it (such as `192.168.2.0/24`). One subnet cannot belong to two enabled peers. Gately adds routes through this interface for these subnets but adds no default route (`0.0.0.0/0`, `::/0`, or split forms such as `0.0.0.0/1` + `128.0.0.0/1` with prefixes shorter than /8, or /7 for IPv6): taking over the default route of this machine would send all of its traffic, including the management UI, into the tunnel. Subnets that conflict with existing system routes (for example the LAN this machine is on, entered by mistake) are not added either, and the runtime status says so;
  - **Peer address**: leave it empty to wait for the peer to connect (server use); enter `host:port` and this machine connects out to the peer (client use). A domain name is re-resolved when the handshake has not been refreshed for about 2 minutes, which suits peers that use DDNS;
  - **Keepalive interval**: enter 25 when this machine is behind NAT and the peer needs to reach it at any time;
- **Generate peer config**: "Add peer" generates a key pair and assigns the next free address in the interface subnet. For a peer whose key pair was generated by Gately, after saving you can click "Config" next to the peer to see its wg-quick style config file and a QR code: scan the QR code with the WireGuard app on a phone, or download the `.conf` file to import on a computer or router. The exported config has this machine as the `[Peer]`, takes `Endpoint` from "Public address of this machine" (a DDNS domain works), and uses the interface subnet as the default `AllowedIPs`; it can be changed per peer to `0.0.0.0/0, ::/0` to send all of the peer's traffic through this machine (forwarding and source NAT must be on), and DNS can be written in as well. For a peer that generates its own keys, just enter its public key; the config of such a peer cannot be exported;
- **Allow forwarding** (Linux only): peers can reach the LAN or other networks this machine is on. Gately turns on kernel IP forwarding, allows forwarding for the interface in its own nftables table, and inserts a Gately-marked allow rule at the top of the existing forward chains of the system firewall (OpenWrt fw4, firewalld and so on); iptables is used when nftables is missing. The `ip filter FORWARD` chain managed by iptables-nft (as used by Docker) is written with the iptables command, after Docker's `DOCKER-USER` and ufw's `ufw-before-forward` jumps, so restrictions placed there still apply to WireGuard peers. Before IPv6 forwarding is turned on, interfaces with `accept_ra` set to 1 are switched to 2, so the host keeps getting its IPv6 default route from router advertisements. Rules removed by a firewall reload or `nft flush ruleset` are restored within about 1 minute. When `/proc/sys` is read-only inside a container and the host has IP forwarding off, the runtime status asks you to run `sysctl -w net.ipv4.ip_forward=1` on the host; IP forwarding is not turned off when the instance is disabled (it is a global switch that other programs may depend on);
- **Source NAT (masquerade)**: can be turned on after forwarding is on. When peers reach other networks through this machine, the source address is rewritten to this machine's address (masquerade), so devices on the LAN need no route back to the tunnel subnet;
- **Open firewall port** (Linux only): opens the listen port (UDP) and inbound traffic on this interface;
- **Changes apply at once**: changing only keys, the port or peers updates the interface in place and the connections of other peers are not interrupted; changing the interface name, driver, MTU or addresses recreates the interface. Instances enabled at the same time cannot share an interface name or listen port;
- **Existing system interfaces are left alone**: when an interface with the same name exists and was not created by Gately (for example a `wg0` configured with UCI on OpenWrt), the instance does not start and asks you to choose another interface name. When Gately stops, it deletes the interfaces and rules it created; a kernel interface left behind by an abnormal exit is cleaned up at the next start;
- **Runtime status**: for each peer, whether it is online (a handshake within 3 minutes), its current address, the latest handshake and the traffic in both directions.

### Example: one VPS connecting two internal networks {#wireguard-example}

1. In Gately on the VPS, add an interface: address `10.8.0.1/24`, listen port `51820`, "Public address of this machine" `vps.example.com:51820`, and turn on "Allow forwarding";
2. Add the peer "Home router" with AllowedIPs `10.8.0.2/32, 192.168.1.0/24` (the home LAN), and the peer "Office" with AllowedIPs `10.8.0.3/32, 192.168.2.0/24`;
3. After saving, click "Config" next to each peer and import the config into the routers at both sites (native WireGuard on MikroTik, OpenWrt and others works; if Gately also runs at those sites, add an interface there and enter the private key, address and the VPS public key). Change the exported `AllowedIPs` to `10.8.0.0/24, 192.168.1.0/24, 192.168.2.0/24` as needed, and the two internal networks can reach each other through the VPS;
4. The routers at both sites must send traffic for the other site's subnet to the WireGuard interface and allow forwarding; to avoid adding routes at both sites, turn on source NAT on the VPS.

## frp

- **frpc client**: add as many frpc instances as you need; each connects to one frps and runs, starts, stops and restarts on its own. Proxies belong to an instance and support tcp / udp / http / https / stcp / xtcp; changing a proxy restarts only its instance;
- **Proxy access address**: frpc does not know the HTTP / HTTPS ports and subdomain host of frps, so fill them in under **Access address** on the frpc instance (one click fills them from a local frps instance; if a reverse proxy or CDN sits in front of frps, use the scheme and port visitors actually use). The domains of http / https proxies, including the full name built from a subdomain, then open on click and their full URLs can be copied; without it they stay plain text. The access address only shapes the links, and changing it does not restart frpc. Custom domains are stored lowercase and in punycode like in Web Services, and values with a port or path are rejected; a subdomain must be a single label such as `nas`, as frps requires;
- **frps server**: add several frps instances on different ports, each with a port allowlist, subdomains and a dashboard;
- **Upgrading from older versions**: the single frpc / frps settings of 0.5.9 and earlier are migrated automatically to instances named `frpc` / `frps`; existing proxies belong to that frpc instance, and the program paths move to the "Programs" card at the bottom of the page;
- **frps listen addresses**: "Bind address" sets where the frpc connection port listens, and "Proxy bind address" sets where the HTTP / HTTPS ports and the remote ports of tcp / udp proxies listen; leave either empty to listen on all addresses. To put frps behind a reverse proxy such as Gately, set the bind address to `127.0.0.1`, reverse proxy a site in Web Service to `127.0.0.1:<bind port>`, and set the frpc transport protocol to websocket or wss pointing at that site; leave the proxy bind address empty so the remote ports of tcp proxies stay reachable from outside. When importing a frps config without `proxyBindAddr`, it follows `bindAddr`, just like frps does;
- **frps KCP / QUIC ports**: a frps instance can also have a "KCP port (UDP)" and a "QUIC port (UDP)" (`kcpBindPort` / `quicBindPort`, 0 disables each). When frpc uses the kcp or quic transport protocol, set its server port to the matching port. The KCP port may equal the bind port; the KCP and QUIC ports must differ. Both ports are read when importing frps configs and when migrating from Lucky;
- **QUIC tuning**: frpc (when its protocol is quic) and frps (when a QUIC port is set) each have a QUIC keepalive period, idle timeout and maximum concurrent streams; 0 keeps the frp defaults (10 s, 30 s and 100000). The keepalive period must be shorter than the idle timeout, and streams are capped at 1000000;
- **frps automatic firewall opening**: with "Open firewall port" on, Gately opens the instance's connection port (TCP), its KCP / QUIC UDP ports and its HTTP / HTTPS ports in the local firewall (nftables / iptables, fnOS system firewall) while the instance runs. A bind address limits the rule to that address, and a port bound only to `127.0.0.1` is not opened. The rules are removed when the instance stops, is disabled or deleted, and when Gately exits. Proxy remote ports requested by frpc are dynamic and not covered; open them in the firewall yourself if needed;
- **frps source IP access control**: each frps instance can use an allowlist or a blocklist to decide by source IP whether frpc may log in (connect to the bind port). The list combines IPs / subnets typed in by hand with subscribed IP lists from Web Service; matching any of them counts as being on the list. Subscribed lists are downloaded on schedule by the Web Service module and take effect as soon as they refresh, with frps kept running; until the first download succeeds a list counts as empty. The check runs before frps verifies the token: Gately opens a check endpoint on the loopback address and appends `[[httpPlugins]]` (`ops = ["Login"]`) to the generated frps config, so it applies to frpc logins only, while the remote ports of tcp / udp proxies and the HTTP / HTTPS ports stay open as before. Intrusion Prevention bans take priority: a banned address cannot log in even inside an allowlisted subnet, and instances without access control also honour the ban list, whether or not firewall sync is on. A rejected frpc gets an error such as `gately: client address ... is not in the allowlist`, and the instance card shows how many logins were rejected since Gately started. The list is checked when frpc logs in and covers frpc connections to the frps bind port: after the list is tightened or an address is banned, an frpc that is already logged in stays connected and is rejected at its next login, so restart that frps instance when the change must apply at once; stcp / xtcp visitor connections do not go through the login check, so use the firewall sync of [Intrusion Prevention](/en/docs/modules/guard) to restrict them. When frps sits behind a reverse proxy (bind address `127.0.0.1`), the source frps sees is the proxy's address, so do the IP access control on the Web Service site instead; behind Protocol Routing or Port Forwarding, frps sees a local address and the list cannot tell visitors apart, so set source IP access control on the routing or forwarding rule;
- **frps always-deny list**: each frps instance can also set an **Always-deny list** (`ipDenyList` / `ipDenySets`) that works independently of the allowlist or blocklist mode: a matching source is always rejected, checked before the allowlist and blocklist, and an address that is also on the allowlist is rejected too. It takes manual IPs or subnets and subscribed lists, is checked at the same moment and with the same limits as above, and the rejection reason is `client address ... is in the deny list`;
- **Import existing config**: "Import config" in the page header supports legacy `frpc.ini` / `frps.ini` (including the `[common]` section) and frp 0.52+ `toml`. You can choose a file or paste the content, and import into an existing instance or a new one. Preview the parsed result and the ignored fields first, then confirm the import. When importing into an existing frpc instance you can append (proxies with the same name stay unchanged) or replace all proxies of that instance. Importing into an existing instance keeps its enabled state, and new instances are created disabled. It can also be called through the API at `POST /api/frp/import`. When migrating from Lucky, every frpc / frps instance in Lucky is imported as a Gately instance.
- **Encryption and compression**: each frpc proxy has "Encrypt traffic" and "Compress traffic" switches, written as `transport.useEncryption` / `transport.useCompression` in the generated frpc config; importing frpc `toml` (`transport.*`) and legacy INI (`use_encryption` / `use_compression`) reads them. Encryption needs no matching setting on frps; compression trades CPU for bandwidth.

### Status {#frp-status}

- **frpc proxy status**: each proxy card shows the status its frpc reports (running, start failed, waiting, health check failed). When a proxy fails to start, the card shows the reason from frpc, for example a remote port outside the range frps allows (`port not allowed`) or a port already in use; the frpc instance card sums up how many proxies are running. The [network self-check](/en/docs/modules/nettools) also lists proxies that failed to start.
- **frps status**: the frps instance card shows online clients, online proxies and current connections. **Status** opens the details: a chart of new connections per minute over the last 60 minutes; a proxy list with status, remote port or domains, current connections, connections this minute and in the last hour, today's traffic, online time and visitor sources (source IP, location and connection count), searchable by proxy name, port, domain or source IP; and a client list with hostname, source IP, user, version and connection time (frps 0.65 or later). On phones the lists are shown as cards.
- **Where the data comes from**: the status is read from frp's built-in webServer API. When the frps has no dashboard configured, or the frpc extra config does not set `webServer.port`, Gately enables it on a random loopback port with user `gately` and a password generated on every run, written only to the 0600 config file; when a dashboard is configured, its address and account are used. When the webServer uses HTTPS (`webServer.tls.certFile` in the extra config), the certificate is not verified for loopback addresses and addresses of this machine's interfaces, so self-signed certificates work; other addresses are verified as usual and a failed verification shows its reason in the status. Visitor sources are counted by Gately from the frps connection log, for tcp proxies only, and kept in memory (the latest 64 sources per proxy and per-minute counts for the last 60 minutes), cleared when Gately restarts; there are no source data when the frps log level is above info.

### Extra config {#frp-extra}

The form offers the common parameters only. **Extra config** in the frpc and frps instance edit dialogs accepts the remaining parameters, pasted in the TOML format of the frp config file, for example connection pool and heartbeat settings that improve connection stability:

```toml
transport.poolCount = 5
transport.tcpMux = true
transport.tcpMuxKeepaliveInterval = 20
transport.heartbeatInterval = 20
transport.heartbeatTimeout = 90
transport.dialServerTimeout = 15
transport.dialServerKeepalive = 30
```

- Both the dotted form and a `[transport]` section work; see [frpc configuration](https://gofrp.org/en/docs/reference/client-configures/) and [frps configuration](https://gofrp.org/en/docs/reference/server-configures/) for parameter names and values. A single table cannot use both forms at once (frp rejects that as well).
- On save, the extra config is merged layer by layer into the config Gately generates, and a parameter with the same name takes the value from the extra config (for example `loginFailExit`). When the frpc / frps program is present on the machine, the merged config is also checked with `frpc verify` / `frps verify`, so a misspelled parameter name is reported on save; running tunnels are unaffected.
- Parameters that already exist in the form cannot go in the extra config; save lists the conflicting names, and you set them in the form: for frpc, the server address and port, user name, token, transport protocol and QUIC tuning; for frps, the listen address and ports, proxy bind address, subdomain host, token, port allowlist, QUIC tuning and the dashboard address, port, user name and password. `proxies` (generated from the proxy list), `includes` / `start` / `visitors` (they read other files or start only some proxies) and frps `httpPlugins` (Gately uses it for source-IP access control) cannot be written either. Without a token, you can use another authentication method such as `auth.method = "oidc"` in the extra config.
- When importing frp 0.52+ `toml`, fields without a form counterpart go into the extra config automatically, and the import preview lists them.
- Extra config may contain secrets; read-only accounts and read-only tokens cannot see its content.

## Cloudflare Tunnel

- Token tunnels and temporary trycloudflare tunnels;
- Multiple tunnels with automatic restart;
- Shows the public address;
- Extra arguments: **Extra arguments** in the tunnel edit dialog are appended after `cloudflared tunnel` and before `run` (`--url` for a temporary tunnel), for example `--retries 10 --grace-period 60s --edge-bind-address 192.168.1.2`; quotes are supported, and the available parameters are in the [cloudflared run parameters](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/configure-tunnels/run-parameters/). The token, local service address, `--config` and credentials file, protocol, edge IP version, log level and auto-update are managed by Gately and cannot be written here; read-only accounts and read-only tokens cannot see the extra arguments.

### Routes {#cloudflared-ingress}

The public hostnames and origin services (routes) of a token tunnel are stored on Cloudflare, and running cloudflared fetches them automatically. Fill in the optional **API token** in the tunnel settings and the Routes button on the card lets you edit them directly:

- The token needs the Cloudflare Tunnel: Edit permission, plus DNS: Edit on the zones to create DNS records automatically. The account and tunnel ID are read from the tunnel token.
- Each rule has a hostname, an optional path regex and a service (such as `http://localhost:8080`, `ssh://localhost:22` or `http_status:404`). Rules are matched in order and the first match wins. You can turn on Skip origin TLS verification and set the origin Host header; other origin settings are kept. The catch-all service handles requests that match no rule and defaults to `http_status:404`.
- Changes apply as soon as you save, with no tunnel restart. If the routes were changed in the Cloudflare dashboard or elsewhere in the meantime, saving says so and shows Reload, so their changes are kept. HTTP services cannot have a path: a lone trailing `/` (such as `http://nas:5000/`) is removed on save, since cloudflared would reject the whole config.
- When the tunnel is managed by a local config file (the dialog notes that remote routes do not apply), saving asks for confirmation once more: after the remote config is written, the tunnel is managed remotely and the routes in the local config file stop applying.
- With Sync DNS on, each hostname gets a proxied CNAME record pointing to `<tunnel ID>.cfargotunnel.com`; hostnames that already have other records, or a CNAME to the tunnel that is not proxied (traffic then does not enter the tunnel), keep them and are listed in the result. Zones are looked up only in the tunnel's account. Deleting a rule keeps its DNS record; remove it in Cloudflare if needed.

## How to choose

| Scenario | Recommendation |
| --- | --- |
| Build a private network across multiple devices | Tailscale |
| A private network where both the client and the management server are open source and self-hostable | NetBird |
| A network where UDP hole punching is difficult, or where you want to pick your own relay nodes | EasyTier |
| Connect servers, routers and multi-site internal networks with standard WireGuard, without a third-party coordination service | WireGuard |
| You own a public server and want to map internal services out through it | frp |
| No public IP and no server, and you want to expose a web service quickly | Cloudflare Tunnel |
| Your ISP provides a NAT that allows hole punching | [STUN Traversal](/en/docs/modules/stun) |

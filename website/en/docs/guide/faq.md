# FAQ

## Does it need to connect to the project's servers?

No. Gately does not connect to any project servers and does not report device information; by default it anonymously queries GitHub for releases and security advisories, which can be turned off, see [Automatic update checks](/en/docs/guide/install#update-check). Outbound addresses such as public IP lookup use third-party public services and can be changed in the corresponding tasks.

## What are the default username and password?

The default account is `admin` and the default password is `gately.cn`. The default password is public: signing in with it opens a password change dialog, and you can continue only after setting a new password that meets the password rules (at least 10 characters, not a common weak password, and so on). If the `GATELY_INITIAL_PASSWORD` environment variable was set at deployment, that password applies instead; if it is shorter than 10 characters or too weak, the first sign-in also asks you to change it.

## What if I forget the administrator password?

Run `gately reset-password` on the server (`docker exec -it gately gately reset-password` for Docker) and type `yes` to confirm. The password is reset to the default `gately.cn`, and a running instance picks it up within seconds. See [Reset password and two-factor authentication](/en/docs/guide/install#reset).

## What if I lose my two-factor authenticator?

Run `gately reset-totp` on the server (`docker exec -it gately gately reset-totp` for Docker) and confirm. Two-factor authentication is turned off; sign in with your password and enable it again.

## Does it support fnOS?

Yes. Every release ships offline fnOS packages (`.fpk`) that you install manually from the App Center. Gately plugs into the fnOS unified gateway, so it opens from the desktop icon and also works over your remote fnOS domain. Turn on "Sign in with fnOS" under "Settings → Admin Access" and fnOS administrators who are signed in go straight in, without a password or two-step code. See [fnOS native app](/en/docs/guide/install#fnos).

## Does it support OpenWrt / iStoreOS?

Yes. Every release ships OpenWrt packages: the `.ipk` for OpenWrt 24.10 and earlier (including iStoreOS), installed with `opkg install`, and the `.apk` for OpenWrt 25.12 and later, installed with `apk add --allow-untrusted`. The service starts right after install and keeps its config in `/etc/gately`; to upgrade, install the newer package. The binary is about 32 MB, so a soft router with ample storage is a good fit. See [OpenWrt](/en/docs/guide/install#openwrt).

## Can I install the admin UI as an app on my phone or computer?

Yes. The admin UI is a PWA: choose **Install app** from the user menu in the top-right corner. Chrome, Edge and similar browsers show their install prompt directly; on iPhone/iPad follow the hint to choose "Add to Home Screen" from Safari's Share menu, and on macOS Safari use File → Add to Dock. The installed app opens from your desktop or home screen in its own window with static files cached on the device; if Gately can't be reached (offline, restarting) a notice page is shown and returns to the original page once it's back.

Browsers only allow HTTPS pages to be installed (`localhost` excepted). If you access it over HTTP, configure an HTTPS listener in Settings or use an HTTPS reverse proxy first. With a security entrance enabled, the installed app starts from the entrance, so it works even though iOS home-screen apps don't share cookies with Safari; reinstall after changing the entrance.

## I have several Gately instances open. How do I tell the browser tabs apart?

The tab title has the form “Page name - Server name - Gately”. Set the server name at the top of the **Overview** page; it falls back to the hostname and is truncated when too long. The sign-in page does not show the server name. Give each instance a recognizable name (such as `home-nas` or `vps-hk`) and tabs of the same page are easy to tell apart.

## What does “Data delayed” on the Overview page mean?

The Overview refreshes every 3 seconds. When no refresh has succeeded for more than two refresh cycles, “Data delayed” appears next to “Updated”, the indicator dot stops blinking, and hovering shows the time of the last successful refresh; while the browser is offline it shows “Offline”. When the network is back the page refreshes immediately and the tag disappears. While the tag is shown, the numbers on the page stay at the last successful refresh, so check the network and whether Gately is running.

## Why is `--network host` recommended?

Port forwarding, STUN and web services listen directly on host ports. With bridge networking you have to publish every port in use yourself.

## Where do the Tailscale, frp and cloudflared programs come from?

These modules supervise the official external programs, which Gately does not bundle. The "online install" card on each module page downloads the latest version or a specific version, can use its own download proxy, and lets you roll back to an older version if an upgrade has problems, uninstall the program or restore default settings; see [Online install, update and rollback](/en/docs/modules/tunnels#install). Tailscale online install is available on Linux only. You can also place the programs yourself; see [Configuration & Runtime Options](/en/docs/guide/configuration) for where.

## My STUN rule is enabled but I still cannot connect from outside

If your router's WAN interface sits behind carrier-grade NAT (100.64.0.0/10), outside hosts cannot reach the traversed port. This is a limit of the network itself. Use [Tailscale / frp / Cloudflare Tunnel](/en/docs/modules/tunnels) instead.

## How do I report issues or contribute?

Open an issue on [GitHub Issues](https://github.com/wangwanjie/gately/issues). Development conventions are in [Contributing](/en/docs/guide/contributing).

Ask usage questions in [GitHub Discussions Q&A](https://github.com/wangwanjie/gately/discussions/categories/q-a) so the answers stay searchable; for instant chat, join the Telegram group [t.me/gately_chat](https://t.me/gately_chat).

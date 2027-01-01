# SSL Certificates

Issue and renew certificates automatically for use by [Web Services](/en/docs/modules/web), or export them to other software.

When several certificates cover the same domain, the one that expires last is used; the order and groups of the certificate list only affect how it is displayed.

## Capabilities

- **ACME DNS-01** automatic issuance and renewal, reusing the DNS providers from [Dynamic DNS](/en/docs/modules/ddns), with no need to open ports 80 / 443;
- **ACME HTTP-01**: needs no DNS provider, but port 80 of each domain must be reachable from the internet; wildcards are not supported;
- Wildcard certificates and EAB (for example ZeroSSL);
- **Short-lived and IP address certificates**: choose the Let's Encrypt short-lived profile (valid for about 6 days) to issue certificates for public IP addresses;
- Upload an existing certificate, or read it from files;
- **fnOS system certificates**: use a certificate requested or imported in fnOS and follow its renewals;
- Map to a directory: after a certificate changes, the files are written to the specified directory and a script runs, so other services can reload;
- Auto deploy: after a certificate changes, copy it to several local directories, push it to other hosts over SSH and run a command, write it to a storage mount (such as WebDAV), or restart the Docker containers that use it.

## fnOS system certificates {#fnos}

When Gately runs on fnOS, choose "fnOS system certificate" as the certificate source and pick a certificate from fnOS Settings → Security → Certificates. fnOS registers its certificates in `/usr/trim/etc/network_cert_all.conf` and puts each renewal in a new directory, so Gately looks up the current files by domain every 30 minutes, loads the certificate when it changes, and runs mapping and automatic deployment as usual. The full chain is used when fnOS registers one.

- **fnOS app (fpk)**: runs as root and reads the certificate files directly, unaffected by the ACLs fnOS enables by default; nothing else to set up;
- **Docker**: mount both paths read-only at the same paths in the container, for example add `/usr/trim/etc/network_cert_all.conf:/usr/trim/etc/network_cert_all.conf:ro` and `/usr/trim/var/trim_connect/ssls:/usr/trim/var/trim_connect/ssls:ro` to `volumes` in compose. The certificate files belong to root with mode 0660, so the container must run as root (the default for the official image).

The option is hidden when Gately is not on fnOS or the files are not mounted. If the certificate is deleted in fnOS, Gately keeps the last loaded certificate and shows the error in its status.

## Fetch from URL {#url}

For downstream devices that pull certificates from an upstream server that issues them centrally: choose **Fetch from URL** as the source and enter the download URLs of the certificate and private key. Gately downloads them every 30 minutes and replaces the local certificate only when the key matches and the certificate has not expired; certificate mapping and automatic deployment then run as usual. While the upstream is offline the existing certificate stays in use and the status shows the error. The upstream can be another Gately (URLs like `https://upstream/api/ssl/certs/<cert-key>/download?type=pem` and `?type=key`, with the header `Authorization: Bearer <API token>`; the download includes the private key, so the token needs write access to the certificate module), WebDAV, or an OpenList download link (signature parameters go in the URL). Put one header per line; they are hidden after saving. A separate outbound proxy can be set for the download.

Request headers and passwords in the URL are sent only to the host you entered: they are dropped when a redirect goes to another host, and redirects from https down to http are not followed. With headers or a password, `http://` is allowed only for LAN addresses (loopback and private IPs, and LAN names such as `.lan` or `.local`); public hosts need `https://`. After changing the scheme or host of a download URL, enter the headers again.

## DNS-01 validation

Choose DNS-01 as the certificate's "Method" and pick a DNS provider. During issuance, Gately adds the `_acme-challenge` TXT record through the provider's API and deletes it after validation.

The DNS provider credentials can come from a [saved credential](./ddns#saved-credentials): several certificates and DDNS tasks share one, and an edit takes effect at the next issuance.

"Root domain" is the DNS zone that holds the record. When it is left empty, Gately looks up the authoritative zone of the validation record with an SOA query, so a subdomain delegated to another DNS provider (for example `web.example.com` hosted apart from `example.com`) and multi-level suffixes such as `example.com.cn` are detected correctly. If the lookup fails, the zone is inferred from the domain name and the reason is logged. You can also fill in the root domain yourself, for example `web.example.com`.

DuckDNS keeps only one TXT record per domain, and a new value replaces the old one. When a certificate covers several names (for example `example.duckdns.org` and `*.example.duckdns.org`), Gately validates them one by one and waits 60 seconds in between for the cached value to expire, so issuance takes longer. Leave "Root domain" empty.

When `_acme-challenge` has a CNAME, Gately follows it by default and writes the TXT record at the name it points to, so validation can be delegated to another domain. A CNAME that comes from a wildcard record (for example `*.example.com` pointing to `example.com`) is detected automatically: such a CNAME is only a side effect of the wildcard, so Gately does not follow it and writes the TXT record at `_acme-challenge.example.com`, noting this in the log. To always write the record at `_acme-challenge` itself, check "Do not follow the CNAME of _acme-challenge" under "CNAME".

## Issuance network

The certificate's "Network" option restricts the outbound network used during issuance: "Auto" leaves the choice to the system, and "IPv4 only" or "IPv6 only" makes reaching the CA, calling the DNS provider API and checking that the TXT record has propagated all use only that address family. When the host has an IPv6 address but IPv6 does not actually work, the propagation check in auto mode may time out while querying the authoritative DNS servers; choose "IPv4 only" in that case.

## HTTP-01 validation

Choose HTTP-01 as the certificate's "Method". During issuance, the CA requests `http://<domain>/.well-known/acme-challenge/<token>`:

- If [Web Services](/en/docs/modules/web) already listens on port 80, it answers directly without affecting existing sites;
- If port 80 is free, Gately listens on it temporarily during issuance and closes it right after;
- If your router forwards public port 80 to another local port, enter that port in "Temporary port".

Many residential ISPs (for example in mainland China) block inbound port 80; use DNS-01 in that case.

## Short-lived and IP address certificates

"Certificate profile" corresponds to the ACME profile:

- **Default**: chosen by the CA; 90 days for Let's Encrypt;
- **Short-lived (IP certificate)**: the Let's Encrypt `shortlived` profile, valid for about 6 days. Gately renews it automatically before expiry according to "Short-lived certificate lead hours" in "Renewal settings" (24 hours by default), and retries every hour after a failure;
- You can also enter another profile name supported by the CA.

Enter a public IP address (IPv4 or IPv6, for example `203.0.113.10` or `2001:db8::1`) in the domains to request an IP address certificate; IP addresses and domains can share one certificate. Requirements:

- Use Let's Encrypt, choose the short-lived profile and choose HTTP-01 as the "Method". The CA requests `http://<IP>/.well-known/acme-challenge/<token>`, so port 80 of that IP must be reachable from the internet. The editor shows a hint once you enter an IP; click "Set up automatically" to apply these settings;
- Private addresses, loopback addresses and `100.64.0.0/10` cannot pass validation by a public CA; a custom CA (such as a self-hosted ACME server on your LAN) has none of these restrictions;
- ZeroSSL and Google Trust Services do not issue IP address certificates over ACME.

When HTTPS is accessed by IP address, the browser sends no domain name (SNI), so Gately picks the IP certificate that matches the local address of the connection; behind NAT or port forwarding, where the local address differs from the public IP in the certificate, the IP certificate that expires last is used.

After you switch the profile of an issued certificate between default and short-lived, it is reissued right away with the new profile. For short-lived certificates, an expiry reminder is sent only when the remaining time drops below half the lead hours, which means renewal has failed several times.

## Certificate mapping

Once a certificate is enabled, Gately writes `.crt`, `.key`, `.pem` and `_issuerCertificate.crt` into the mapping directory and runs the change script.

A certificate has two names, both optional. **Display name** accepts any characters (up to 64) and is shown in the certificate list, logs and notifications. **File name** accepts only letters, digits and `. _ - * @` and is used when writing to a directory or deploying. Without a display name, the file name is shown. Certificate mapping requires a file name.

**Run test** below the mapping directory runs the script once with the same environment variables used after the certificate files are updated (`$certName`, `$certDir`, `$certFile`, `$keyFile` and their upper-case `GATELY_` forms) and shows the exit code and output, without saving first; while the certificate files haven't been written to the directory yet, `$certFile` and `$keyFile` are marked as samples. The script really runs, so it asks for confirmation first.

## Auto deploy

Under the certificate's "Auto deploy" you can add several deployment targets, which run automatically after the certificate is issued, renewed or updated:

- **Copy to local directory**: write the certificate to a directory on this machine, then run the "Run after copying" command locally. You can add several directories, each with a different command. If the certificate files in a directory are deleted or changed, the next check copies them again. When Gately runs in Docker, the directory and command are inside the container;
- **Upload to SSH host**: pick an existing SSH connection from [Web Terminal](/en/docs/modules/terminal) to reuse its address, authentication and proxy. The certificate files (`<file name>.crt`, `.key`, `.pem` and `_issuerCertificate.crt`, the same as certificate mapping, so the certificate's **File name** is required) are written to the remote directory, then the "Run after upload" command runs on the remote host, for example `systemctl reload nginx`. The command can use `$certName`, `$certDir`, `$certFile` and `$keyFile`. Files are first written to temporary files with their permissions set and then renamed into place; the private key gets permission 0600;
- **Restart local containers**: after the certificate changes, the selected Docker containers are restarted in turn. Use this for containers that mount the mapping directory and need a restart to load the new certificate.
- **Write to a storage mount**: write the certificate to a mount in Storage (local directory, WebDAV, etc.). The directory is relative to the mount and is created if missing. Use it to sync certificates between several Gately instances: deploy to a WebDAV share from the instance that obtains the certificate and read it from the same storage on the others. The private key is written to the storage in plain text, so make sure the storage and the accounts that can reach it are trusted, and use WebDAV over HTTPS.

"Copy to local directory" and "Upload to SSH host" accept file names for the certificate (full chain) and the private key, such as `fullchain.pem` and `privkey.pem`. With both set, only those two files are written and the certificate's **File name** may be empty; left empty, the certificate mapping file names are used. `$certFile` and `$keyFile` in the command point to the files actually written.

Auto deploy never trusts an unknown host: connect to the selected SSH connection once in Web Terminal to record its host key before anything is pushed. Failed deployments are retried every hour and raise a "Certificate: deployment failed" event, which you can subscribe to in the [Notification Center](/en/docs/modules/notify). "Deploy now" on the certificate card ignores the retry interval, deploys to all enabled targets right away and shows the result for each target.

When you edit a certificate, deployments whose target settings did not change are not run again; changing the remote directory, command or containers triggers one new deployment.

## Impact before deleting or disabling a certificate {#impact}

Before deleting or disabling a certificate (the web service module must be enabled), the confirmation dialog lists the site domains that currently get HTTPS from this certificate, and the certificate the handshake will use instead once it is gone. Domains without a replacement certificate are marked, and those domains will no longer be able to establish HTTPS connections. The replacement is computed with the same rules as the handshake: an exact domain wins, then the wildcard certificate one level up, and when several certificates cover the same domain the one expiring latest is chosen. When disabling, the dialog appears only if there are references. The references are checked once more on confirmation; if the configuration changed in between, the list is refreshed and a second confirmation is required. The endpoint is `GET /api/webservice/cert-impact?cert=<cert key>`.

## Security note

Private keys are stored in `ssl.json` in the configuration directory. Keep that file safe, and make sure the repository is private if you put it under version control.

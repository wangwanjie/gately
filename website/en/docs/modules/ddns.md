# Dynamic DNS (DDNS)

The public IP of a home broadband connection changes over time. DDNS updates your DNS records automatically after an IP change, so your domain always points to your current address.

## Supported providers

Alibaba Cloud, Cloudflare, Tencent Cloud, DNSPod, Huawei Cloud, GoDaddy, Porkbun, dynv6, DuckDNS, Amazon Route 53, OVHcloud, Gandi, NS1, Bunny DNS, Namecheap, DynDNS2, Tencent Cloud EdgeOne, Alibaba Cloud ESA, Baidu AI Cloud, Volcano Engine, DNS.LA, Rainyun, Now.cn, Eranet, Tnet.hk, HiPM DNSMgr, Vercel, NameSilo, Dynadot, Spaceship, Name.com, Gcore, ClouDNS, deSEC, and a custom callback (for providers that are not built in, or for self-hosted endpoints).

| Provider | Credentials | Usable for certificate DNS validation |
| --- | --- | --- |
| DuckDNS | Token | Yes |
| Amazon Route 53 | Access Key ID / Secret Access Key, optional hosted zone ID | Yes |
| OVHcloud | Application Key / Secret and Consumer Key; endpoint ovh-eu / ovh-ca / ovh-us | Yes |
| Gandi | Personal Access Token | Yes |
| NS1 | API Key | Yes |
| Bunny DNS | Account API Key | Yes |
| Tencent Cloud EdgeOne | SecretId / SecretKey | Yes |
| Alibaba Cloud ESA | AccessKey ID / AccessKey Secret | Yes |
| Baidu AI Cloud | AccessKey ID / SecretAccessKey | Yes |
| Volcano Engine | Access Key ID / Secret Access Key | Yes |
| DNS.LA | APIID / APISecret | Yes |
| Rainyun | API Key | Yes |
| Now.cn | AccessInstanceID / AccessKeySecret | Yes |
| Eranet | AccessInstanceID / AccessKeySecret | Yes |
| Tnet.hk | AccessInstanceID / AccessKeySecret | Yes |
| HiPM DNSMgr | Base URL / API Token | Yes |
| Vercel | Access Token | Yes |
| NameSilo | API Key | Yes |
| Dynadot | Dynamic DNS password | No |
| Spaceship | API Key / API Secret | Yes |
| Name.com | Username / API Token | Yes |
| Gcore | Permanent API Token | Yes |
| ClouDNS | Auth ID / Auth Password | Yes |
| deSEC | API Token | Yes |
| Namecheap | The domain's Dynamic DNS password (A records only) | No |
| DynDNS2 | Username, password and update URL; for No-IP, Dynu and other services compatible with the dyndns2 protocol | No |

## Saved credentials {#saved-credentials}

Save DNS provider credentials once and reuse them in DDNS tasks, certificates and Quick site. Add them under "More → DNS credentials" on the Dynamic DNS page or "DNS credentials" on the SSL certificates page, with a name, the provider and the API credentials.

- When editing a DDNS task or certificate, set "Credential" to "Saved credential" and pick one; the provider follows the chosen credential. "Enter manually" keeps the fields in the form, as before.
- Once credentials exist, new tasks, certificates and Quick site preselect the first usable one. Certificates and Quick site list only providers that support DNS validation.
- In manual mode, "Save as credential" stores what you entered (including an already saved secret) as a credential and switches the form to it.
- After a credential is edited, DDNS tasks that use it resync with it right away, and certificates use it at their next issuance or renewal. The task-level Cloudflare "Proxy status" is stored in the credential too.
- The credential list shows how many tasks or certificates use each credential. A credential in use cannot be deleted or switched to another provider.
- Credentials are stored in `dnscreds.json` in the configuration directory and are included in configuration backups. API tokens need the `dnscreds` scope to read or change them; revealing a secret needs write access.

## TTL, Cloudflare proxy status and custom callback {#ttl}

- **TTL**: with TTL 0, new records get the provider's default (it differs per provider, for example 1, meaning "Auto", on Cloudflare), and updates keep the existing TTL or use the default depending on the provider's API; with TTL 0, a record whose value has not changed is not rewritten just because its TTL differs at the provider.
- **Cloudflare proxy status**: with Cloudflare as the provider, "Proxy status" on the Basic tab offers "Don't change", "Proxied (orange cloud)" and "DNS only (grey cloud)". Proxied or DNS only sets existing records to that status on each sync; "Don't change" leaves the proxy status of existing records alone, and new records are created unproxied. On the Records tab each A, AAAA or CNAME record can also be set to Proxied or DNS only, overriding the task setting; the default is "Task default". With the proxy on, visitors reach Cloudflare and only the common HTTP/HTTPS ports work; a personal NAS usually wants DNS only. After changing the proxy status and saving, the next check syncs it again. Proxied records always use TTL 1 (Auto).
- **Custom callback**: the callback URL, headers and body can use the variables `{ip}`, `{domain}` (full domain), `{subDomain}` (host record), `{zone}` (root domain), `{recordType}`, `{ttl}` (600 when the TTL is 0) and `{timestamp}` (current Unix time in seconds); values placed in the URL are URL-encoded.

## How the IP is obtained

- **URL**: request a public-IP lookup address (replace it with any service you like, or host your own);
- **Network interface**: read the address of a specific network interface directly, suited to devices that hold a public IP;
- **Command**: run a command and use its output, suited to unusual network setups;
- **DHCPv6 lease** (IPv6 only): when Gately runs on an OpenWrt router, take a LAN device's current IPv6 address from odhcpd's DHCPv6 leases by DUID, so LAN devices can get AAAA records. When editing the task, pick the device from the lease list (showing hostname, DUID and current address), or enter the DUID directly if the device is offline. Leases are read with `ubus call dhcp ipv6leases` first and fall back to odhcpd's lease file (`dhcp.odhcpd.leasefile`, `/tmp/odhcpd.leases` by default). With the filter regex empty only public addresses are used; pick a ULA (`fd00::/8`) or link-local address explicitly with a regex such as `^fd`. When the device has several addresses, the one with the longest remaining lifetime wins.

Both IPv4 and IPv6 are supported.

## Record value variables {#record-vars}

Record values can use these variables, replaced with current values on every sync:

- `{ipv4Addr}`, `{ipv6Addr}`: the IPv4 and IPv6 addresses this task obtains (used by default when an A or AAAA record value is left empty);
- `{STUN_rule name_PORT}`, `{STUN_rule name_IP}`, `{STUN_rule name_ADDR}`: a STUN rule's current public port, IP and IP:port; the rule name may contain underscores. For example a TXT record of `port={STUN_ssh_PORT}`, or an A record of `{STUN_ssh_IP}`.

When a STUN rule's public address changes, tasks that reference it sync right away instead of waiting for the next check. While the rule is disabled or has not traversed yet, the record is skipped for that round and the record status shows why. STUN variables can also be used in the task's Webhook. When they appear only in the Webhook, the Webhook is still called once after the address changes. The rule key can be used instead of the rule name.

## Bulk adding records {#batch}

On the Records tab of the task editor, click **Bulk add** and enter one domain per line:

- Use a full domain, or just a host (such as `emby`), which is added under the **Default zone**;
- Full domains are split by the default zone and the zones of existing records first, otherwise by the public suffix (such as `example.com.cn`); check the split in the preview;
- A type and value may follow the domain. Without a type, one record is added for each checked type (A, AAAA) with the value `{ipv4Addr}` or `{ipv6Addr}`; a bare IP address is added as A or AAAA based on the address;
- TTL, line and remark apply to all records added this time. Blank lines and lines starting with `#` are ignored, and a pasted `https://`, port or path is stripped.

```text
www.example.com
nas.example.com
emby
v6.example.com AAAA
cdn.example.com CNAME target.example.net
_ssh.example.com TXT port={STUN_ssh_PORT}
fix.example.com 203.0.113.10
```

Lines that duplicate existing records are skipped. Invalid lines are listed with their line numbers and must be fixed before adding. The records appear in the editor table and take effect after you save the task.

## Notifications

A Webhook can be called when the IP changes or a sync fails. When the callback URL is unreachable directly, choose the global update proxy under the Webhook's "Proxy" or enter a `http://`, `https://` or `socks5://` proxy address; STUN rules and the HTTP requests of scheduled tasks offer the same option.

**Send test** under the Webhook tab calls it once with what is filled in now (no need to save or enable it first): IPv4 / IPv6 are fetched from the task's IP sources, and domain variables such as `{successDomains}` use the task's enabled records as samples. The result window lists each variable's value (values that can't be obtained yet are marked "Sample"), the request actually sent (URL, headers and body after substitution) and the response, and points out misspelled variable names and referenced STUN rules that have no public address yet.

The sync-failure notification (`ddns.failed`) is sent only after 3 consecutive failed rounds, or 2 failed rounds spanning more than 5 minutes, and only once per failure streak; a successful sync resets the count. The log still records every failure. DNS provider API calls that fail with HTTP 5xx, timeouts or connection errors are retried in place up to 2 times with a short backoff; 4xx is not retried.

## Remarks {#remark}

Records can have a remark, which is written to the DNS provider when syncing so you can see it in the provider's record list. An empty record remark uses the task remark; when both are empty the existing remark at the provider is left unchanged. Changing only the remark also triggers a sync. Anything past 100 characters is not written (the Cloudflare free plan limit). Alibaba Cloud remarks are limited to 50 characters of Chinese, English letters, digits and `_ - , . ，。`; spaces and other symbols become underscores.

Providers that receive remarks: Alibaba Cloud, Cloudflare, Tencent Cloud, DNSPod (China and international), Huawei Cloud. For other providers the remark is only stored in Gately.

## Deleting records and tasks {#delete}

When you delete a record (the delete icon at the right of a record in the list, or removing a saved record in the editor and saving) or a task, a confirmation dialog lets you tick "Also delete from the DNS provider":

- When ticked, the DNS records at the provider are deleted first, and the Gately configuration is deleted only if all of them succeed; if any fails, the reason is shown and the Gately configuration stays unchanged, so you can retry or untick the option;
- Only the record synced by Gately is deleted: the one with the same name and type (and line) whose value matches Gately's last sync;
- Nothing is deleted, and the reason is shown, when Gately has not synced the record yet (its value is unknown), when the value at the provider differs from the last sync (for example after an edit in the provider's console), or when a provider that manages record sets (Huawei Cloud, Route 53, Gandi, NS1, GoDaddy) still has other values in the set; sync once first or handle it in the provider's console;
- A record that no longer exists at the provider counts as success;
- When you remove a record while editing a task and tick the option, the configuration about to be saved is validated first, and the records at the provider are not deleted if validation fails;
- DuckDNS can only clear A and AAAA together. When just one of them is deleted, Gately writes the other address back right after clearing, so the domain briefly has no records. The current address is checked against DuckDNS's authoritative DNS first; if the local network intercepts outbound DNS and it cannot be checked, nothing is deleted;
- Namecheap, DynDNS2 and the custom callback have no delete API, so the option is not shown and the record at the provider has to be deleted by hand.

The default state of the checkbox is set in Global settings.

## Global settings {#settings}

"Global settings" in the "More" menu of the page header contains:

- **Enable module**: while disabled, no IP checks run and no DNS records are updated;
- **Also delete at the provider**: default state of the "Also delete from the DNS provider" checkbox when deleting a record or task. It is off by default and can still be changed each time.

## Recommendations

- Create a sub-account key limited to DNS record editing for your DNS provider. Avoid using the main account key;
- After creating a task, click "Force sync" to confirm that the record has been updated;
- To drop a record you no longer need, click the delete icon at the right of that record in the list, without opening the editor; a task keeps at least one record, and whether the DNS record at the provider is deleted too is described in [Deleting records and tasks](#delete);
- When the task list is empty, you can start from a common case: "Cloudflare, home IPv4", "Alibaba Cloud, IPv4 + IPv6" or "DNSPod, IPv6 only", each of which opens a prefilled task form;
- Host records are stored and sent to providers in lower case (older configs included); A / AAAA values are compared as addresses, so an IPv6 address returned in expanded or upper-case form is not treated as a change;
- The public-IP lookup address no longer depends on any service operated by the project, and you can change it in a task at any time.

## Groups and sorting

You can give tasks a "Group" (up to 64 characters). The list shows groups as collapsible sections: groups appear in the order they first occur, ungrouped tasks come last, and the collapsed state is kept in the browser. The search box at the top of the page filters tasks and records: when a task's name, group, remark or provider matches, all its records are shown; otherwise only records whose domain, type, group, remark or current value matches are listed. Collapsed task cards and record groups expand automatically while searching.

Click "Sort" to enter sort mode. Use the arrows to move tasks up and down or to move whole groups. Check several tasks and drag any one of them to move them together; dropping onto tasks or the header of another group moves them into that group. The toolbar moves the checked tasks into a group in one step, or out of their group when the name is left empty. Order and groups only affect the list, and changing them means tasks are not restarted.

Hover over a group header and click the pencil button to rename the group: everything in it moves to the new name and keeps its position and order. Choosing a name that is already in use merges the two groups after a confirmation.

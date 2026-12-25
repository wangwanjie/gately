# Incident Timeline & Saved Instances

## Incident timeline {#timeline}

When something breaks, the first question is what happened to that object before. The incident timeline merges the sources below into one chronological record per object. It lives in the sidebar under "Monitoring & Diagnostics → Logs", on the "Incident timeline" tab (route `/logs/timeline`):

| Source | Content |
| --- | --- |
| Config changes | The object, the action (created, modified, deleted, enabled, disabled) and the names of the changed fields |
| Alert events | Events published by modules, such as performance alerts, certificate and DDNS failures, intrusion-protection bans |
| Audit | Sign-ins, changes and sensitive access, see [Audit Log & Config History](/en/docs/guide/audit) |
| Runtime logs | The runtime log of the selected module when one is chosen; merged across every module you have permission for when none is chosen |
| Uptime monitoring | Down and recovery of monitors, see [Uptime Monitoring](/en/docs/modules/uptime) |

### Object identifiers

Objects are identified by a "list name/stable key" path. For example, a site under a Web service listener is `listeners/<listener key>/sites/<site key>`. Sites with the same name in two listeners stay distinguishable: the UI shows the parent name and the ID. Deleted objects can still be selected to view their history.

### What is recorded

- A config change stores only the object, the action and the names of the modified fields, never field values, so passwords and tokens do not enter the timeline;
- Fields in events that look like credentials are removed;
- High-frequency events such as WAF blocks are recorded at most 30 times per kind per minute; the excess is only counted.

Times are shown in the instance time zone, which the page displays.

### How runtime logs are merged

Runtime logs default to warning and above; the filter can explicitly change this to "info and above" or "debug and above". When a module is selected, at most 200 entries are taken for it; when none is selected, at most 50 are taken from each module you have read permission for. A banner above the timeline reports how many modules were actually searched, the minimum level, the per-module cap, and whether it was reached, so an empty result isn't mistaken for nothing being wrong. Web service listeners and sites are matched exactly by listener; other objects are matched by the stable ID carried in the logs, with older logs that lack an ID associated by source name instead, and the UI points this out. Every runtime log, change and event entry can open "Raw records" for that module's original logs from 2 minutes before to 2 minutes after (absolute time, in the same time zone as this page); a config change can also open "Matching config version" to jump to Config History at the nearest version. Audit and runtime logs are merged at query time and not stored twice.

### Permissions

| Identity | Visible content |
| --- | --- |
| Administrator | Everything, including audit records and the operator and source IP of changes |
| Read-only account | Changes and events, without audit records or operators |
| API token | Needs `logs:read` and sees only the modules it may read |

Admin sign-in failures, bans and other authentication events carry the source IP and the attempted user name, so only admins see them; file service (WebDAV, FTP, SMB) sign-in failures belong to shared users and follow that module's read permission.

### Retention

Change and event records are stored in `timeline/` under the config directory, sharded by day, for at most 30 days and 32 MiB in total.

### Endpoints

| Endpoint | Description |
| --- | --- |
| `GET /api/logs/timeline` | Query the timeline of an object |
| `GET /api/logs/timeline/objects` | List selectable objects |

## Saved instances {#instances}

When you run several Gately instances, "Monitoring & Diagnostics → Saved instances" (route `/instances`) stores their admin addresses together with an alias, a group and a note. Search and press Enter to open one in a new tab.

- By default only the address and alias are stored. Linking the status also stores a read-only token, which no endpoint ever returns;
- The address must be http or https and cannot contain a username, password or query parameters, which keeps tokens out of the config;
- Data lives in the local config file `instances.json`, up to 100 entries;
- Read-only accounts and read tokens see only the scheme and host of each address; the path (which may be the other instance's secure entrance) is replaced by a mask;
- Endpoint: `GET/PUT /api/instances`, `GET /api/instances/status`, `PUT/DELETE /api/instances/{key}/binding`.

### Status summary {#instance-status}

Once a read-only token is linked, the card shows the other instance's CPU, memory, disk, network rates, version, modules with errors, and whether EasyTier and Tailscale are running with their peer counts.

1. On the other instance's "API Tokens" page, create a token with read permission for "System status". To see mesh networks, add read permission for EasyTier and Tailscale.
2. Back on this machine, click "Link status" on the card and enter the token. Tokens with write permission are rejected.

- The connection is one-way: this machine reads every 10 seconds while the page is open, and the other instance stores neither its address nor its credentials;
- An address inside a mesh network such as Tailscale or EasyTier is recommended. Public addresses need confirmation and must use HTTPS with a valid certificate; verification can be skipped only for private addresses;
- System proxies are not used and redirects are not followed, so the token only goes to the linked address. Changing the scheme, host or port unlinks the instance;
- The token is stored in plain text in `instances.json` and is included in config backups. Delete it on the other instance when it is no longer needed;
- One-way linking does not change network reachability. Keep using Tailscale ACLs or a firewall to stop public servers from reaching devices at home;
- Older versions cannot list a token's permissions; you are asked to check them yourself after linking;
- The page only reads status and offers no remote operations. For offline alerts, add the other instance's address to uptime monitoring.

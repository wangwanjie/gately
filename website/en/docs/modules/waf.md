# WAF Firewall

A web application firewall based on [Coraza](https://coraza.io/) and OWASP CRS v4, which can be attached to sites in [Web Services](/en/docs/modules/web).

## Capabilities

- Built-in OWASP CRS v4 rule set, enable only the selected rule files, or exclude a few and keep all the others;
- Custom SecLang rules; official builds leave out the `@validateSchema` operator to save size, and a rule that uses it is reported so you can remove or rewrite it;
- Rule groups can be reordered; match logs record the client IP, domain, path and rule ID, and can be filtered by domain, IP or keywords;
- Blocking mode and detection-only mode;
- Adjustable request body inspection limit: over the limit, reject the request or inspect only the first part; request body inspection can be skipped by path;
- WebDAV compatibility mode: allows the methods, headers and any upload content type used by cloud drives and WebDAV;
- Can use a self-hosted SafeLine detection engine, alone or together with rule groups;
- Multiple instances, referenced by sites as needed.

## References before deleting or disabling an instance

Before deleting or disabling a WAF instance, the confirmation dialog lists the sites that reference it (including default sites, with an indication of whether the site and its listener are enabled). When the instance does not exist or is disabled, requests to those sites pass straight through without any inspection. When disabling, the dialog appears only if there are references. The references are checked once more on confirmation; if the configuration changed in between, the list is refreshed and a second confirmation is required. Read-only accounts can view the references through `GET /api/system/refs/waf/<instance key>`.

## Recommendations

1. For a new site, start with "Detect only" and watch the logs for a while to confirm there are no false positives;
2. For false positives, exclude rule files or add custom exceptions: if a whole category misfires (such as SQL injection), switch the rule group to "All except selected" and select its file (`REQUEST-942-APPLICATION-ATTACK-SQLI.conf`); if only single rules misfire, take the rule ID from the log and add a "Custom SecLang" rule group after the CRS group with `SecRuleRemoveById 942100`, which keeps the other checks active;
3. Then switch to "Block".

## Regex pre-filter

Each instance has a "Regex pre-filter" switch, on by default (instances that existed before the upgrade count as on). When on, the WAF first uses literal keywords from the rules to skip regular expressions that cannot match, cutting detection CPU by about 16%.

## Admin UI requests

When the admin UI is reverse proxied through a site with WAF, requests carrying a valid administrator session of this instance skip the WAF (SafeLine included). Saved configurations often contain file paths (such as the remarks written by the nginx import), HTML (custom error pages) and scripts (certificate deployment), which CRS path traversal, XSS and command injection rules would block with 403. The session is signed by the server and only the administrator role counts; requests from read-only accounts, visitors and other instances' admin UIs are still checked.

## Signed-in users

When a site enables "Trust signed-in users" (see [Web service](./web)), visitors authenticated by that site's Gately authentication (web authentication, third-party login identities listed one by one in the allow list, shared-user single sign-on, administrators let in by admin sign-in bypass, verified basic authentication) skip the WAF. Visitors who are not signed in, requests to the login page itself, third-party login identities allowed through a wildcard such as `github:*`, forward authentication and share links are still checked.

With two-tier Gately (the outer instance only runs the WAF, the inner one handles sign-in), once the outer site enables "Trust backend auth marker" and both use the same auth marker key, users confirmed as signed in by the inner instance also skip the WAF on the outer one; see [Web service](./web).

## Rule group order

The rule groups of an instance load from top to bottom; use the move up and move down buttons to reorder them. Within the same phase, earlier rules run first:

- Blocking rules (deny and the like) work in any position;
- Rules with the `drop` action also block the request: the site answers according to its own deny mode (403, or closing the connection when "close connection on deny" is on), and the block is counted as a WAF block and written to the access log;
- Runtime allow or exclusion rules (`allow`, `ctl:ruleRemoveById`, `ctl:ruleRemoveTargetById`, etc.) must sit above the OWASP CRS group, or CRS may block the request first;
- Configuration-time directives such as `SecRuleRemoveById` and `SecRuleUpdateTargetById` only affect rules that are already loaded, so they must sit below the CRS group; above it they have no effect.

In custom rules, `REQUEST_URI` is the address after one round of percent-decoding, so `/%61dmin` matches as `/admin`. To match the encoded text itself (such as `%2e%2e`), use `REQUEST_URI_RAW`.

## Sites that take large uploads

By default the WAF inspects request bodies of up to 12.5 MB and rejects larger requests (413), so cloud drives, WebDAV and file managers cannot upload big files. Adjust this in the instance's "Request body inspection":

- **Inspection limit**: 0 means the default 12.5 MB, up to 1024 MB;
- **Over the limit**: "Reject the request" keeps the previous behavior; "Inspect the first part only" inspects only the part within the limit and passes the rest to the backend unchanged, which suits sites that take big uploads;
- **WebDAV and upload compatible**: by default OWASP CRS only allows GET, HEAD, POST and OPTIONS, and blocks the `Lock-Token`, `If` and `Content-Range` headers and content types outside its allow list, so WebDAV clients cannot list folders, upload or lock files. When enabled, PUT, DELETE, PROPFIND, PROPPATCH, MKCOL, COPY, MOVE, LOCK, UNLOCK and similar methods and these headers are allowed, and upload content types are no longer restricted; request bodies of PUT and `application/octet-stream` are treated as file content and no longer inspected as form parameters. Checks for injection, path traversal and other attacks still apply;
- **Paths without body inspection**: one path prefix per line (such as `/api/upload` or `/remote.php/dav/`). Matching requests skip body inspection; headers, URL and query parameters are still inspected.

We recommend a separate instance for cloud drive and WebDAV sites: turn on "WebDAV and upload compatible" and choose "Inspect the first part only", add the upload endpoints to the skipped paths if needed, and let other sites keep the defaults.

curl, rclone and similar clients send an `Expect: 100-continue` header when uploading larger content, which CRS 4 blocks by default. All Gately instances allow this header (Gately handles 100-continue itself), so no extra setting is needed.

Each request may carry up to 5000 arguments (query parameters, form fields, or values in JSON and XML) and 1000 uploaded files; beyond that the WAF answers 400. If an endpoint such as a bulk import needs more, add a custom SecLang rule group containing `SecArgumentsLimit 10000` (`SecUploadFileLimit` for the number of files), or add its path to the paths that skip body inspection. Inspection time grows with the number of arguments, so raise the limit only as far as you need.

## Using SafeLine

[SafeLine](https://waf.chaitin.com/) is a web application firewall by Chaitin Tech that detects attacks with a semantic analysis engine and produces few false positives. Gately can send requests to your self-hosted SafeLine detection engine (safeline-detector) and allow or block them based on the result; entry points, certificates, authentication and bans stay in Gately, so SafeLine no longer needs to be an extra reverse proxy layer.

1. Install SafeLine Community Edition following its official documentation; the default installation directory is `/data/safeline`.
2. Choose how to connect to the detection engine:
   - **Unix socket** (Gately and SafeLine on the same machine): the engine listens on `/data/safeline/resources/detector/snserver.sock` by default, so use the address `unix:/data/safeline/resources/detector/snserver.sock`. When Gately runs in Docker, mount the `/data/safeline/resources/detector` directory into the Gately container and use the path inside the container.
   - **TCP**: add the two lines below to `/data/safeline/resources/detector/detector.yml`, then run `docker restart safeline-detector`. After switching to TCP the engine no longer listens on the Unix socket.

     ```yaml
     bind_addr: 0.0.0.0
     listen_port: 8000
     ```

     Use the IP and port of the safeline-detector container as the address, for example `172.22.222.5:8000`; `docker inspect safeline-detector | grep IPAddress` shows the container IP. When Gately runs on a Docker bridge network, join it to SafeLine's network with `docker network connect safeline-ce <Gately container name>`. The detection engine has no authentication, so do not expose port 8000 to the internet.
3. In the WAF instance, turn on "Use SafeLine", enter the address and click "Test connection". Gately sends a heartbeat and then a sample SQL injection request for inspection; "the sample attack was detected" means the engine works. This sample attack shows up in the SafeLine console's attack records with source 127.0.0.1 and domain gately-test.invalid.
4. Reference the instance from a Web Service site.

Notes:

- With SafeLine connected, rule groups can be left empty; if you keep them, requests are checked by SafeLine first and then by the rule groups. In "Detect only" mode, attacks detected by SafeLine are only logged and the request goes through.
- Blocked requests: browsers see a block page with the event ID, other clients get the same JSON as SafeLine's official plugins (including `event_id`). The status code is the one suggested by the engine, usually 403. Blocks are counted in access logs (`deny=waf`), site statistics and WAF block events, and the "WAF blocks" preset of Intrusion Guard applies as well.
- Attacks are also recorded in the SafeLine console and can be looked up by event ID; these records do not belong to any SafeLine site.
- Up to 1024 KB of the request body is sent for inspection by default; the rest is not inspected and is forwarded to the backend unchanged. "Paths without body inspection" and "WebDAV and upload compatible" apply to SafeLine too; gRPC request bodies of unknown length over HTTP/2 are not inspected.
- The detection timeout defaults to 1 second. When the engine is unavailable (connection failure or timeout), requests are allowed by default, the instance shows "SafeLine down" and an error is logged; with "Reject requests" such requests get 503. Right after the engine starts it may return unrecognized results for a few seconds, which are treated the same way.
- Only requests are inspected; responses are not sent to SafeLine.

## Testing

The WAF is tested with real attack payloads, covering blocking of path traversal and similar attacks.

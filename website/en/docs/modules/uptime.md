# Uptime Monitoring

Uptime monitoring periodically checks HTTP/HTTPS addresses, TCP ports and ICMP reachability of hosts, records every result and a 24-hour availability figure, and sends notices through the [Notification Center](/en/docs/modules/notify) when a target goes down or recovers. The admin UI page is in the sidebar under "Monitoring & Diagnostics" → "Uptime Monitoring". Custom builds can leave the module out (tag `no_uptime`, see [Custom builds](/en/docs/modules/#custom-build)).

The module is off by default. Sampling starts after you turn on the "Enable" switch at the top of the page.

## Monitor types

| Type | What is checked |
| --- | --- |
| HTTP / HTTPS | Sends a GET or HEAD request; a status code inside the expected range (for example `200-399`) counts as success. An optional body keyword must appear in the response body (GET only), and certificate verification can be skipped |
| TCP | A successful connection to `host:port` counts as success |
| ICMP | Pings the host. Sending ICMP needs system permission; without it the check fails and the reason is shown |

## Check parameters

| Field | Description |
| --- | --- |
| Interval | 10 seconds to 1 day, default 60 seconds |
| Timeout | 1 to 60 seconds, default 10 seconds, must be smaller than the interval |
| Consecutive failures | Default 2. The target is declared down only after this many failures in a row; a single success recovers it |

Checks of the same monitor never overlap. "Check now" runs a monitor immediately. While editing, "Test" runs the current form once (the check-now and test endpoints accept logged-in sessions only; API tokens cannot call them). For the same reason, API tokens cannot create or copy monitors, or change the type, target, request method, expected status codes, keyword or certificate check of a monitor. Other settings such as name, interval and notifications, as well as enabling, disabling and deleting, still work.

## Global settings

| Setting | Default | Maximum |
| --- | --- | --- |
| Concurrent checks | 4 | 32 |
| Sample retention (days) | 7 | 90 |
| Storage limit | 64 MB | 1024 MB |

Up to 200 monitors and 100 maintenance windows are allowed. Samples are stored in `uptime/` under the config directory. After a restart the latest state is restored, and targets that are still down do not trigger a second alert.

## Alerts

State changes publish the events `uptime.down` and `uptime.up`, which the Notification Center pushes according to its rules: tick both events in a notification rule. Notifications can be switched off per monitor, in which case state changes are only recorded.

When the Notification Center is not compiled in or is disabled, the page shows a hint and state changes appear only in the [incident timeline](/en/docs/guide/timeline).

## Maintenance windows

Maintenance windows cover planned downtime and can target a subset of monitors. Three schedules exist:

- One-time: a start and an end time;
- Daily: a start time `HH:MM` (in the instance time zone) and a duration in minutes;
- Weekly: the daily settings plus the weekdays.

Sampling and recording continue during a window. Samples are marked as under maintenance, excluded from the 24-hour availability and no alert is sent. When the window ends, a notice is sent if the monitor's state differs from the last notified state (for example it is still down).

## Link to the incident timeline

A monitor's details link to its entries in the [incident timeline](/en/docs/guide/timeline), and its down and recovery events are merged into the timeline of the matching object.

## API

The endpoints for reading and changing monitors and maintenance windows are listed in the [API reference](/en/docs/reference/api-reference).

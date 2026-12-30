# Docker

Manage containers, Compose projects, images, networks and volumes on the host through the Docker socket. The entry point is "Hosts → Docker Management" in the sidebar, and the page is split into six tabs: "Containers", "Compose", "Images", "Networks", "Volumes" and "System". When Docker cannot be reached, the top of the page shows the error details and a shortcut button to open the settings.

## Enabling

When Gately runs in a container, mount the host's Docker socket:

```bash
-v /var/run/docker.sock:/var/run/docker.sock
```

The Docker address defaults to `unix:///var/run/docker.sock` and can be changed in the settings on the "System" tab.

::: warning Security note
Mounting `docker.sock` is equivalent to granting root-level access to the host. If you do not need Docker management, remove the mount and protect the management UI (two-factor authentication, security entrance, LAN-only access).
:::

## Containers

- The list can be filtered by "All", "Running", "Stopped" and "Problem". "Problem" covers containers that are restarting, exited with a non-zero code or failing their health check, counted the same way as the Docker row on the overview page; a container failing its health check still counts as running and its badge reads "Unhealthy". Cards show the image, network, ports, mounts and update status;
- Actions: start, stop, restart, pause, resume, force kill, rename, delete (optionally with anonymous volumes), commit as image. The cards and the "More" menu offer only the actions that fit the container's current state: a running container shows Logs, Terminal and Restart directly, a paused one shows "Resume", and a stopped or created one shows "Start" with a marker for a non-zero exit code; restarting asks for confirmation naming the target, and restarting a Compose project lists the affected services;
- The page header has a single "Refresh", and "New" creates a container, Compose project, image pull, network or volume depending on the current tab; the batch action bar appears only after you tick items or turn on multi-select (on phones "Check all for updates", grouping by project and multi-select are in "More"). When Docker cannot be reached, the page shows the reason, "Retry", "Open settings" and copyable redacted details; a list read earlier is kept with the time of the last successful read, and write operations are paused meanwhile;
- A published port opens a popover to copy the mapping or open it over HTTP/HTTPS, and explains whether the host comes from the remote Docker engine, the port's bind address or the current admin address; UDP and unpublished ports can only be copied;
- **Self-protection**: Gately recognizes its own container and Compose project, and rejects operations that would cut off access to itself: stopping, force-killing, pausing or deleting its container, and running `down` on its project. Edit-and-recreate, and running `up` or deleting its project, all have to stop the old container first; the Gately process would exit along with it and could not finish the recreation, so these are rejected too, and the corresponding buttons are grayed out in the interface. The protection also applies when the API is called with a container name or ID prefix.
- **Upgrading Gately itself**: when you upgrade Gately's own container, Gately pulls the new image first and, only if there is a new version, creates a temporary helper container from its current image (`<container name>-upgrade-<time>`). The helper stops the old container, creates and starts the new one with the same configuration and removes the old one, restoring the old container if the new one fails to start. Meanwhile the interface shows a waiting screen and reloads once Gately is back; the new Gately writes the helper's output to the Docker log and removes the helper. Batch upgrades handle Gately last and leave it alone when another container failed. The helper reaches the Docker socket through the same mount as Gately (such as `/var/run/docker.sock:/var/run/docker.sock`); without that mount the upgrade is rejected. Do not recreate Gately with `docker compose up -d`, `docker restart` and similar commands in the local shell of the Web Terminal: in a Docker deployment that shell runs inside the Gately container, so the command is killed together with Gately and leaves the stopped old container next to a new one with a temporary name (`<ID prefix>_<container name>`). If that happens, run `docker compose up -d` once more in the Compose directory on the host to recover. Upgrading on the host with `docker compose pull && docker compose up -d` keeps working as before.
- **Sensitive information**: when a read-only account or an API token with only `docker:read` views a container, environment variables show only their names, and the values, Command, Entrypoint, startup arguments and the command arguments in the process list are shown as `********`. Image details likewise hide environment variables, Cmd, Entrypoint and build history commands (committing a container as an image writes these settings into the image as they are). Administrators with write access get the plain text automatically when they open the edit form.
- **Create and edit**: the form covers name, image (can be pulled before creation), start after creation, command and Entrypoint, environment variables, port mappings (TCP/UDP, with an optional host IP), mounts (directory bind and volume, optionally read-only), primary network and extra networks, fixed IP, aliases, restart policy (`no`, `always`, `unless-stopped`, `on-failure` with a maximum retry count), privileged mode, adding or dropping capabilities, device mappings, user, working directory, hostname, DNS, labels, memory limit (MB), CPU count, TTY and keep stdin open. Editing recreates the container based on its original configuration; settings the form does not cover keep their original values, and a failed recreation rolls back automatically;
- **Change summary before recreating**: before an edit is saved, the changes that will happen are listed, grouped by image, ports, mounts, network, permissions, resource limits, environment variables, command and entrypoint, labels, restart policy and other, each marked as added, removed or changed; environment variables show only their keys, and the values of command, entrypoint and labels are not shown. When the container belongs to a Compose project, a note warns that changing it alone may be overwritten by the next deployment of the project, with "Edit project configuration";
- Click a container name to open its detail page (Enter/Space also work); detail page tabs:
  - Overview: status, exit code, restart count, health status, network details, mounts, and the Compose project and service it belongs to; the top summarizes problems by health status, restart count and exit code (exit code 137 is explained as force-killed, such as SIGKILL or exceeding the memory limit) with "View logs"; clicking the project name returns to the Compose tab filtered to that project;
  - Logs: shows the most recent 100 to 5000 lines, one entry per line, with standard error lines in red and labeled "stderr". You can show only standard output or only standard error, filter by keyword, toggle timestamps and wrapping, auto refresh, copy and download as TXT. When the container has exited, a banner at the top gives the exit time, the exit code, whether it was killed for running out of memory and the restart count, followed by the last lines before it exited. ANSI colors and bold in the program output are rendered as styles and other control sequences are dropped; JSON lines expand into formatted content with "JSON". The matching API is `GET /api/docker/containers/{id}/logs?format=lines` (without `format` the whole text is still returned);
  - Terminal: open an interactive terminal inside a running container (`/bin/sh` by default; command and user can be specified; colors and font size follow the Web terminal preference); on desktop you can search, change the font size and go full screen, and on phones the same key bar and paste sheet as the Web terminal are available; closing asks first because it disconnects running interactive programs, and once the container stops or is recreated the terminal input freezes with an explanation;
  - Files: browse files in the container, edit text online (up to 1 MiB), upload, download (directories are packed as tar.gz), rename, create directories, delete. Deletion runs `rm -rf` inside the container, so the container must be running;
  - Monitoring: samples of CPU, memory, network and disk I/O, and process count, plus the list of processes inside the container.

  While the detail view stays open, switching tabs keeps each tab's state (the log keyword, line count and reading position, and the terminal connection). Containers, Compose services, volume users and network members all open the same container detail; before switching to another container you are asked first if there are unsaved files or a terminal in use, and closing the detail returns to the original tab, filter and scroll position.

## Compose

Compose projects are aggregated from container labels such as `com.docker.compose.project`. They show a status (running, partially running, stopped) and their services.

- Start, stop, restart, pause, resume, `down` (optionally with named volumes), and view combined logs: lines of all services are merged by time and labeled with the service name, one service can be selected, and the other features match container logs (output stream filter, keyword, timestamps, ANSI colors, JSON expansion, copy and download);
- Create a project: paste the compose content, and Gately writes it to `compose/<name>/compose.yaml` in the configuration directory and runs up. Such projects are marked "managed"; you can edit the Compose file, save and apply it, or delete the whole project;
- Project directory: when creating, you can enter an absolute path on the host; `compose.yaml` and relative bind mounts starting with `./` (such as `./data:/data`) then live in that directory. When empty, the project lives in `compose/<name>/` under the configuration directory. If Gately runs in a container, mount that directory into the Gately container at the same path. Projects with a custom directory are not marked "managed" and cannot be deleted from Gately;
- For existing projects, the first compose file can be edited online (the file must be writable), with an option to run up immediately after writing it back; clicking the project name opens the editor directly without saving or deploying;
- The editor shows the target file, an "Unsaved changes" marker and the cursor line and column, inserts spaces for the Tab key and runs basic checks (empty content, lines indented with tabs, missing top-level `services`); the result notes that it has not been validated by `docker compose`. Saving and applying are reported separately: "Saved", "Saved, applying", "Saved but not applied", "Saved but applying failed" and "Not saved"; when a network interruption leaves the outcome unknown, the file is read again to check. After a failed apply you can "Re-apply the saved version" (it only runs up and no longer rewrites the `.bak` backup); a failed apply does not restore the file automatically and does not roll back container data. The matching `PUT` project configuration response carries the `saved` and `phase` fields;
- Clicking a service name opens the logs of that instance directly, and with several replicas a short ID tells them apart;
- `up`, image pulls, builds and file reads and writes depend on the `docker compose` command line and access to the compose file path. When unavailable, the UI shows "docker compose command not found".

## Images

- The list shows tags, size, creation time, the number of containers referencing each image and dangling status. Details include layer history, environment variables, exposed ports and more;
- **Pull**: authenticates with the registry accounts in the "System" settings. If a direct pull fails and mirror addresses are configured, they are tried in order and the image is re-tagged with its original name. Docker Hub search is supported;
- **Network proxy**: with `proxy` set, Gately downloads images through the proxy when pulling and upgrading, then imports them into the Docker daemon, so the daemon needs no proxy setup. Update checks query the registry through the proxy too. If the proxy fails, it falls back to a direct daemon pull, then to the mirror addresses. Only tagged references are supported, not `@sha256` digests;
- Push, add tag, delete (optionally forced), build (inline Dockerfile or Git URL, with build arguments), and import and export tar (`docker save` format);
- **Update check**: check a single container or use "Check all updates"; results are marked on each container; progress of the check and of batch upgrades appears in a banner above the list, and each container row shows waiting, upgrading, updated or failed; the "Upgradable" filter shows only containers with a new version, "Upgrade all" on the banner upgrades them in one click, and failures can be retried with "Retry failed"; a check only reads the image manifest from the registry and compares it with the local image, without downloading or importing anything; images are downloaded when you upgrade. Several containers are checked at once, each image waits about 40 seconds at most, and a failed query does not hold up the others;
- **Local images and pinned digests**: a container whose image was built locally (not in any registry, no repository digest) or whose reference is pinned by an `@sha256` digest cannot be compared with a newer version. Its badge shows "local image, cannot check" or "pinned digest, cannot check" (hover for details), and the check result and task log count it as skipped, neither "up to date" nor "check failed";
- **One-click upgrade**: pulls the new image and recreates the container with its existing configuration; a failed upgrade rolls back to the original container automatically. Multi-select for batch upgrades is supported. In a batch, images are pulled in parallel (3 at once by default, 1 to 10 in the Docker settings under System) and containers are recreated one at a time in order; the banner shows a status tile per container (waiting, pulling with the downloaded size, ready to switch, recreating, updated), expanding a row shows the new container ID and its log, and a failed container can be retried on its own;
- "Clean dangling" removes all untagged, unused images in one click.

## Networks and volumes

- Networks: the list shows driver, scope, subnet, gateway and attached containers (with their Compose project; click to open the container detail). You can create (driver, subnet, gateway, internal network, IPv6) and delete networks, and connect or disconnect containers. Built-in networks are protected;
- Volumes: shows driver, mount point, size, reference count and the containers using each volume (with their Compose project; click to open the container detail). You can create, delete (optionally forced), export as tar.gz, and import from tar.gz. Export and import use a temporary alpine helper container, and the image is pulled automatically if missing;
- "Prune unused" for volumes is not a global prune: it lists the volumes no container currently references, notes that unreferenced does not mean empty, and lets you export each volume first; references are checked once more before deleting, only the volumes you ticked and confirmed are deleted, and the result lists the deleted volumes, the estimated space freed, skipped volumes with the reason and failures.

## System

The "System" tab contains:

- Host and Docker info: version, API version, OS and architecture, kernel, CPU and memory, storage driver, data directory, container and image counts, Compose CLI version;
- Space breakdown: used and total size of the partition holding Docker's data directory (shown when Docker runs locally), plus count, size, reclaimable share and reclaimable space for images, containers, volumes and build cache. Sizes use decimal units like `docker system df`, shared build cache layers are counted once, and the reclaimable space at the top excludes volumes;
- Cleanup: stopped containers, dangling images, all unused images, unused networks, build cache. Cleanups of dangling images, networks and similar state that they are engine-wide, beyond the objects visible on this page, and give an estimated count and size from the current list. Volumes may hold real data and are not part of one-click cleanup: use "Review one by one…" on the volumes row to pick unused volumes by name and size (none selected by default; Docker refuses to delete volumes that are still in use);
- Settings:

| Field | Description |
| --- | --- |
| `host` | Docker address, default `unix:///var/run/docker.sock` |
| `mirrors` | List of mirror addresses, tried in order when a direct pull fails. Independent of `registry-mirrors` in `/etc/docker/daemon.json`, which Docker uses automatically and the settings page shows read-only as "Daemon mirrors" |
| `proxy` | Network proxy; empty means off. `direct` connects directly, `update` reuses the global update proxy, or enter an `http://`, `https://` or `socks5://` address. When set, pulls and upgrades download through the proxy and import into the daemon, and update checks query through it. Tagged references only (no `@sha256` digests) |
| `registries` | Private registry credentials (`server`, `username`, `password`); the password is masked in the UI |
| `autoCheckHours` | When greater than 0, container image updates are checked automatically at this interval in hours; 0 turns it off; newer images publish a `docker.update` event, once per new image |
| `pullConcurrency` | Number of images pulled at once in a batch upgrade, 1 to 10, default 3; stopping and recreating always happen one at a time |

## Background tasks

Long-running operations such as pull, push, build, batch check, batch upgrade and Compose up run as background tasks. The task panel at the bottom of the page shows live output and status (running, done, error, partly done, stop requested, stopped), and tasks that are still running are restored after a page refresh. The "Tasks" button next to "Refresh" in the page header shows the number of tasks in progress and of unseen failed or partly done ones; it opens a task history drawer that expands one task at a time and can clear finished tasks. A batch upgrade with failed or skipped containers can be retried with "Retry", and the targets are re-checked by their original IDs before retrying. Read-only accounts see no retry, stop or clear.

A batch upgrade (selected containers, all updatable ones or a retry) first opens a confirmation dialog that states the scope (including how many are outside the current filter) and lists each target by project with its short ID, whether it is Gately itself, whether it is busy and the reason from the previous run; before submitting, the latest container list is checked once more, and if the list changed (a container disappeared, is busy or was recreated with a new ID) you return to the confirmation dialog. Changing the keyword or status filter clears the selection and shows a notice once.

A running task can be stopped with "Stop" in the task panel or under "System → Task history". After you confirm:

- Pulling, pushing, building images and checking for updates stop immediately, and Docker also aborts the corresponding download or build, so no half-pulled image is left behind;
- Compose commands first receive an interrupt signal (the same as pressing Ctrl+C in a terminal) and wrap up on their own; they are killed only if they have not exited within 30 seconds;
- A batch upgrade stops once the current container has been handled, and the remaining containers are not upgraded. A container that is being recreated (stopping the old container, creating and starting the new one) ignores the interruption and finishes the recreation; if that fails, the original container is restored as usual, so nothing stops halfway.

After an interruption the task status is "Stopped" and the run log records "Task stopped: …"; a task that had already finished when you interrupted keeps its actual result. A stuck task can be cleaned up with "Clear finished" once it is stopped. The matching API is `POST /api/docker/tasks/{id}/cancel`.

## Event notifications

Gately subscribes to the Docker event stream and publishes a `docker.exited` event when a container exits abnormally (non-zero exit code) or is killed by the OOM killer. You can configure receiving channels in the [Notification Center](/en/docs/modules/notify). A normal stop with exit code 0 does not trigger a notification. When Docker is temporarily unavailable, the subscription is retried every 30 seconds.

## API

See the [Docker API](/en/docs/reference/docker-api) for the complete API reference.

# How Tailtomy Browser works and what it shares

[README](../README.en.md) · [日本語](security-design.md) · [Settings and commands](../SETTINGS.md) · [Report a vulnerability](../SECURITY.md)

This guide covers **v0.2.0-beta.1** on Windows 11 (WSL 2) and Linux (rootless Docker).

**Your phone sees a virtual display running a dedicated browser.** Your everyday desktop stays off the stream. The browser keeps running on your PC when you close the player. Dialogs on the virtual display are visible too. A separate display does not guarantee file isolation.

**All running profiles share the same access policy.** Anyone who can use the player can switch between them. Use the host dashboard or local CLI to stop profiles you do not want to share. Keep `control.key` private. Removing a registration leaves the browser data and records on disk.

## Before you share

1. **Check which devices can connect.** With the default Tailscale-only setting, every device allowed to reach TCP port 18081 on this PC can control the player without an extra password. Scanning the QR code does not limit access to that phone. If you are unsure who has access, keep the stream local.
2. **We recommend enabling a password in Stream settings.** Set a dedicated user ID and a unique password. Restrict devices in Tailscale too, especially on a shared network. Automatic sharing is off by default. Enabling it skips subsequent sharing prompts.
3. **Try the clock page first.** Avoid using a PC or browser containing sensitive information. Anyone connected can use signed-in accounts, edit saved records and change the notification subscription. Kiosk mode hides browser controls. It does not restrict permissions.

If you suspect unwanted access, stop sharing from the PC. Quit the app to stop the local stream too. Review device permissions and revoke sessions on the affected sites if needed. Closing the tab on your phone leaves sharing active.

From a terminal, use `auth set` while the app is stopped to set a password. During a session, `share stop` stops sharing and `stop` quits the app. See [commands for both platforms](../SETTINGS.md).

## Who connects where

```mermaid
flowchart TD
  Phone["Authorized device"] <-->|"Tailscale / HTTPS 18081"| Serve["Tailscale Serve on the host PC"]
  Serve <--> Player["Player and gateway 127.0.0.1:18770"]
  PC["Browser on the host PC"] <--> Player
  PC --> Admin["Dashboard 127.0.0.1:18769"]
  Player <-->|"Video and input"| Stream["Selkies and virtual display"]
  Stream <--> Browser["Dedicated Chrome / Chromium"]
  Browser -->|"When online browsing is enabled"| Site["Website"]
```

- **Tailscale** encrypts traffic between devices and applies network access rules. [Serve](https://tailscale.com/kb/1312/serve) terminates HTTPS and forwards requests to the local player. No router port forwarding or Funnel is needed. [Certificate issuance](https://tailscale.com/kb/1153/enabling-https) puts the PC’s full DNS name in public certificate logs.
- **Tailtomy** checks the active sharing URL and the local proxy connection. Windows checks the connection owner against the Tailscale service and its child process. Linux checks for a root-owned loopback connection. The Linux check alone cannot identify a particular program or end user. You must trust the host and its administrators.
- **The dashboard is outside the sharing path.** Dashboard APIs use a launch key. Console commands use a separate control key. With console `start`, port 18769 only serves the control API. Keep the dashboard link and `open.html` private. Local player access and password sessions use a separate cookie. Password verification uses a salted Argon2id hash.
- **The streaming backend** is an authenticated Selkies service inside WSL at 127.0.0.1:18768 on Windows. On Linux, Docker exec connects to 127.0.0.1:3000 inside the container without publishing a container port on the host. Do not forward ports 18768–18770 to other devices.

[Gateway and authentication](../deploy/client/gateway.go) · [Windows peer check](../deploy/client/peer_windows.go) · [Linux peer check](../deploy/client/platform_linux.go) · [Credentials](../deploy/client/credentials.go) · [Dashboard API](../deploy/client/main.go) · [Console controls](../deploy/client/console.go)

## Isolation and limits by platform

| Area | Windows | Linux |
| --- | --- | --- |
| Runtime | Chrome runs as a regular Ubuntu user in WSL 2 on a dedicated Xvfb display | Chromium runs in a dedicated rootless Docker container. Startup checks renderer protections |
| Files | Chrome and Selkies share a private view of the WSL filesystem. Only the streaming directory is carried over from the standard home directory | A writable profile volume and read-only mounts for the start page, configuration and extension. GPU mode also passes a render device. The host home directory and Docker socket are not mounted |
| Selkies | [Shared restrictions](../deploy/client/stream_policy.go) apply at launch | Same restrictions plus the image’s desktop hardening |
| Saved browser data | The launcher does not apply the Linux browser policy | Policy disables password saving, card autofill, browser sign-in and sync. Website login cookies can persist |

### What changed in beta.3

Stop the old stream and start the new version. Existing sessions do not change in place. Your authentication mode and browser profile remain in use.

- **Both platforms** disable Selkies file uploads and downloads, remote file dialogs, clipboard sync, command execution, microphone and webcam forwarding, printing, gamepads and extra Selkies sharing links. Touch, keyboard input and optional audio output remain available. These settings do not disable website uploads or downloads within the browser.
- **Windows** starts the stream in private mount and process namespaces. The [launcher](../deploy/client/windows_files.py) detaches detected Windows drives, masks the usual drive and WSL interop paths, and replaces `/home`, `/run` and `/tmp` with temporary filesystems. It binds back `~/.local/share/remote-browser-trial` for the profile and runtime. Supplementary groups are limited to existing video and render memberships. No global WSL automount or interop setting changes. If isolation fails, startup stops. Nonstandard home or resolver paths can prevent startup.
- **Limits**. The URL field accepting only web addresses does not determine which files the browser can read. Files available to the session may still appear in website file pickers. The WSL system, dedicated data and graphics devices are not fully isolated. Use a dedicated distribution and avoid storing unrelated files in the streaming directory.

### When you enable online browsing

The default is `Online: false`. When enabled, network rules in the stream environment block private IPv4 ranges, Tailscale’s 100.64.0.0/10 range and detected directly connected IPv4 networks, among others. They also restrict outbound IPv6. Internal loopback remains available. Windows allows port 53 to a dedicated DNS forwarder. Restart the stream after changing networks.

Public IPv4 access is not limited to specific domains or HTTPS. Publicly exposed administration sites may still be reachable. These rules do not cover file access, separate host requests or vulnerabilities in the browser or operating system.

[Windows launcher](../deploy/client/runtime_windows.go) · [WSL isolation](../deploy/client/windows_net.py) · [Selkies launch options](../deploy/client/session.py) · [Linux mounts](../deploy/client/runtime_linux.go) · [Linux networking](../deploy/client/egress_linux.go) · [Shared network rules](../deploy/client/network_rules.go) · [Chromium protections](../deploy/client/security/README.md)

## What leaves the PC

Streaming uses no Tailtomy account or Tailtomy-operated video relay. Turning off online browsing still allows separate requests by the host app and other services.

| Action | Data handling |
| --- | --- |
| Visit a site | The dedicated browser contacts the site. The site handles what you enter, including login details. Information shown on screen is visible in the player. |
| Open or read a URL | The [browser extension](../deploy/client/tab-reader/worker.js) controls the active tab. The address display requests only the hostname. Fetching the current page for a bookmark also returns the query and fragment. Avoid saving or sharing URLs containing sign-in codes. |
| Preview and monitoring | The app [captures a selected region](../deploy/client/watch.py) and [compares changes on the host](../deploy/client/monitor.go). The preview refreshes even with monitoring off. The latest preview stays in memory. Selecting a region does not mask the live stream. |
| Alerts and templates | Optional Web Push sends notification text through Apple’s push service without a screenshot. Fetching or automatically updating an [online template](../deploy/client/player.go) contacts GitHub’s raw content service from the PC. Review links before applying a template. |

## Installation and removal

Downloads are unsigned. Compare SHA-256 values with the [release](https://github.com/Tailtomy/tailtomy-browser/releases) and keep OS protections enabled. A matching checksum alone does not verify the publisher’s identity.

- **Windows** — Installing WSL may prompt for administrator approval. Setup can use an existing Ubuntu 24.04 distribution or create a dedicated `remote-browser` distribution. WSL root installs dependencies and Chrome, prepares temporary mounts and sets network rules. Selkies runs from a virtual environment. [Setup guide](../deploy/windows/README.en.txt) · [Provisioning code](../deploy/client/provision_windows.go)
- **Linux** — Installing Docker or Tailscale may require administrator privileges. Run the app as a regular user. With online browsing enabled, only a temporary setup container gets `NET_ADMIN` inside the dedicated network namespace. Granting Tailscale operator privileges also allows changes beyond sharing. [Setup guide](../deploy/linux/README.en.txt) · [Ubuntu script](../deploy/linux/setup-ubuntu.sh)

Back up your records, stop sharing and quit the app before removal. Deleting the extracted folder leaves installed dependencies and these data locations in place.

| OS | Settings, records and push keys | Browser storage |
| --- | --- | --- |
| Windows | `%APPDATA%\remote-browser` | `~/.local/share/remote-browser-trial/profile` in Ubuntu. Its parent also contains the streaming environment |
| Linux | `~/.config/remote-browser-linux-trial` or under `XDG_CONFIG_HOME` if set | Rootless Docker volume `remote-browser-linux-trial-profile-v10` |

Record backups include URLs and notes. Do not rely on them to restore browser sign-ins. To erase saved data, check ownership and remove only the dedicated storage you intend to discard. Keep existing Ubuntu distributions and shared Docker or Tailscale installations.

## What was checked

- **Windows beta.3** — Cross-compilation and automated checks covered drive detection, group selection and rejecting startup outside the expected PID namespace. On Windows with an existing Ubuntu 24.04 installation, both Chrome and Selkies ran in separate PID and mount namespaces from the regular WSL shell, with a temporary home filesystem. The check found no Windows drive mount as seen in beta.2, no standard C drive path, and no usual WSL interop socket directory or executable helper. Chrome had a separate network namespace and no sandbox-disabling flag. The Selkies process received the shared restrictions in its environment.
- **Linux beta.3** — A separate offline rootless Docker test with a fresh volume confirmed renderer protections, GPU device use, updated clock previews, scrolling and reload. Unauthenticated local access returned 403, authorized requests returned 200 and WebSocket upgrade returned 101. The [settings check](../deploy/client/policy_check_test.py) confirmed empty file transfer directions and disabled clipboard, commands, microphone, webcam, printing, gamepads and view-only sharing.
- **Earlier Windows checks** — In one test setup the phone could connect with Tailscale on the intended network, but not with Tailscale off or with a different account. The streamed browser could not open the tested router or dashboard addresses. These checks predate beta.2.
- **Limits** — These checks did not establish identical behavior in a fresh WSL distribution, clipboard or transfer behavior on every device, or blocking of every possible LAN route. They are configuration and runtime checks, not an independent security audit.

## Application updates

Updates require a manual request from the PC dashboard or the same OS user's CLI. The phone player has no update controls. The host contacts GitHub on request even if external networking for the streaming browser is disabled. Protect the dashboard URL and `control.key`, which authorizes update requests.

The updater uses the official repository's releases, checks the archive against GitHub's SHA-256 metadata over HTTPS, and extracts only the expected executable names. It then runs the staged binaries to check their versions. This trusts GitHub and the publisher. No independent signature protects against a compromised release source. Run without elevated privileges in a private writable directory. [Recovery and precautions](../SETTINGS.md#app-updates)

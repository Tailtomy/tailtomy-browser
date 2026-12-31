Tailtomy Browser Linux v0.2.0-beta.1

The streamed browser defaults to kiosk mode. To access tabs or the address bar, select Standard fullscreen (F11) under Stream settings → Display mode or set BrowserMode to "fullscreen" in stream.json, then restart the stream. To type an address, first leave fullscreen with F11 and check that the address bar is focused before pasting. Press F11 again to return.

New installations default to Tailscale only. Review access to TCP 18081 before sharing. For password mode, set credentials once in Stream settings or run auth set while stopped. See SETTINGS.md.

Use Stream settings or stream.json for automatic streaming, automatic sharing, dashboard launch and internet access. Both platforms default to offline browsing. See SETTINGS.md.

The dashboard and player default to Japanese for Japanese browsers and English otherwise. Use the header button to switch. Each browser origin remembers the choice. The clock has its own switch. Third-party and remote web pages keep their own language.

This is an unofficial app for personal use. It is not provided or endorsed by the services you access or Tailscale. Check applicable service terms before using remote input or screen monitoring. Do not display secrets or share with untrusted people.

Before you begin

Tailtomy Browser is open-source software provided free of charge.

We cannot guarantee that it will always work correctly or be secure. Please use it at your own discretion and risk.

Before setup or streaming, accept this notice in the dashboard or an interactive terminal. Acceptance is stored per user on this PC and is required again if the notice changes.

Without a graphical desktop (run in the extracted folder as the same regular user)
1. ./tailtomy-browser consent
   Review the notice and type y to agree. Enter alone does not accept.
2. ./tailtomy-browser setup
   Review installation prompts separately. After any manual steps, run setup again.
3. ./tailtomy-browser start --share
   Prepare Tailscale first, then confirm sharing. Keep this terminal open. Ctrl+C stops the app. For local use set AutoShare to false and run start. See SETTINGS.md.

If --headless is waiting for consent, run ./tailtomy-browser consent in another terminal as the same user. Keep open.html private.

Before phone sharing, open the included tailscale-guide.en.html. This package targets Linux x86-64. We recommend Ubuntu 24.04. Other distributions have not been verified. The binary is unsigned. Do not disable OS security features.

1. Extract the tar.gz and run `tailtomy-browser` as a regular user. From a terminal, run `./tailtomy-browser`.
2. Follow diagnostics and instructions in the dashboard. Downloading dependencies may require internet access. Review each change and do not approve changes you do not understand.
3. Start streaming and open the player. We recommend checking the clock and touch controls on first use. To open public websites, enable “Allow the streamed browser to access public websites” in Stream settings, save and restart the stream.
4. Phone sharing is optional. Connect the PC and phone to a Tailscale network you control. Check which devices are allowed and review the sharing scope before starting share. HTTPS certificate setup may be needed. Certificate issuance can publish the PC's full DNS name in public certificate logs. Read the included guide first.
5. Stop sharing ends phone access. Exit app also stops the stream. Closing the dashboard does not stop the app.

A shared user can control the dedicated browser. Treat the browser profile, cookies, settings, records, and backups as sensitive. See SECURITY.md.

Fresh Ubuntu Desktop 24.04 x86-64
For an isolated setup, you can use another PC or a new VM with a snapshot. Use software rendering if the VM lacks GPU access.
Open a terminal in the extracted folder and run ./tailtomy-browser. Review the terms. Run the suggested commands in a second terminal tab and recheck after each step.
If Docker is missing, run bash ./setup-ubuntu.sh docker to add the official APT repository and packages. System Docker may also start and add network rules. If an existing installation is detected, review the official instructions without removing it.
When prompted, run dockerd-rootless-setuptool.sh install without sudo. This sets up a user service and changes the default Docker context.
Approve the browser image download, then follow step 3. Package and image downloads require internet access. Local use does not require Tailscale.
For phone access, read the included guide. Only if missing, install Tailscale with bash ./setup-ubuntu.sh tailscale. Login and permission changes are separate.

Requirements and recovery
• Target environment: Ubuntu 24.04 x86-64 with rootless Docker running as your regular user. The app uses /usr/bin/docker and /run/user/<UID>/docker.sock. System Docker and sudo are not supported. See https://docs.docker.com/engine/security/rootless/ for prerequisites.
• Approve the pinned LinuxServer Chromium image download on first use. Try ./tailtomy-browser --software if the GPU is unavailable. Use --gpu /dev/dri/renderD128 to select an accessible render node or --headless to skip browser launch.
• The dashboard uses 127.0.0.1:18769, the player uses 18770. Reopen ~/.config/remote-browser-linux-trial/open.html locally if needed. This file grants management access. Never share it.
• The browser is offline by default. To reach public websites, enable and save internet access in Stream settings. A temporary container with NET_ADMIN sets LAN, host and Tailscale restrictions in the dedicated network namespace. The host firewall is unchanged. Restart the stream if your network changes. Notifications and template updates run separately on the host.
• Optional sharing requires /usr/bin/tailscale on the host with Serve permission. Existing Serve settings are not replaced. Use password authentication on shared networks. Tailscale-only mode allows all devices permitted on TCP 18081 to control the stream and data.
• Back up via More → Backup. Exit before upgrading or removing the extracted directory. Run only one version at a time. Settings, records and notification keys stay in $XDG_CONFIG_HOME/remote-browser-linux-trial (normally ~/.config/remote-browser-linux-trial). The rootless Docker volume remote-browser-linux-trial-profile-v10 retains the browser profile. Keep both private. Never delete an existing container or volume to resolve a startup conflict without identifying its owner and backing up.
• Upgrading from beta.3 keeps existing settings and saved data. While the app is running, use `./tailtomy-browser profile list` to check profile status and `./tailtomy-browser profile help` for profile commands. See SETTINGS.md for details.

Player
• The home icon returns to the player. Use the star to save the active URL and the menu to open a URL or move or hide the toolbar. Do not save authentication codes or private URLs.
• Included templates can manage names, home screens, shortcuts, monitoring settings, and related preferences. Review and apply templates manually.
• For Web Push, add the shared /play/ page to the iPhone Home Screen in Safari, open the icon, go to More → Alerts and allow notifications. Only the last registered device is used. By default, the full screen is sampled every five seconds for the preview, even with monitoring off. A notification indicates little change across four samples after activity. It does not infer what happened on the page. Stop sharing does not stop monitoring.

Layout templates • See TEMPLATES.md and layout.yaml.

Browser audio is on by default. Use the speaker next to the monitor in the Selkies sidebar to stop or resume reception. Audio preference is saved in the device's browser separately for each profile. The first use carries forward the previous shared preference, and defaults to on when none exists. An existing Audio: false in stream.json keeps audio off. The microphone stays disabled.

Application updates (from v0.2.0-beta.1)
On the PC dashboard, choose Check for updates, then Update and restart.
Applying ends all streams and sharing. For console mode, run start again.
Back up data first. See SETTINGS.md for recovery instructions.
  ./tailtomy-browser update check
  ./tailtomy-browser update apply --yes

Tailtomy Browser Windows v0.2.0-beta.1

The streamed browser defaults to kiosk mode. To access tabs or the address bar, select Standard fullscreen (F11) under Stream settings → Display mode or set BrowserMode to "fullscreen" in stream.json, then restart the stream. To type an address, first leave fullscreen with F11 and check that the address bar is focused before pasting. Press F11 again to return.

New installations default to Tailscale only. Review access to TCP 18081 before sharing. For password mode, set credentials once in Stream settings or run auth set while stopped. See SETTINGS.md.

Use Stream settings or stream.json for automatic streaming, automatic sharing, dashboard launch and internet access. Both platforms default to offline browsing. See SETTINGS.md.

The dashboard and player default to Japanese for Japanese browsers and English otherwise. Use the header button to switch. Each browser origin remembers the choice. The clock has its own switch. Third-party and remote web pages keep their own language.

This is an unofficial app for personal use. It is not provided or endorsed by the services you access or Tailscale. Check applicable service terms before using remote input or screen monitoring. Do not use it for secrets or share with untrusted people.

Before you begin

Tailtomy Browser is open-source software provided free of charge.

We cannot guarantee that it will always work correctly or be secure. Please use it at your own discretion and risk.

Before setup or streaming, accept this notice in the dashboard or an interactive terminal. Acceptance is stored per user on this PC and is required again if the notice changes.

Without a graphical desktop (run in the extracted folder as the same regular user)
1. .\TailtomyBrowser-cli.exe consent
   Review the notice and type y to agree. Enter alone does not accept.
2. .\TailtomyBrowser-cli.exe setup
   Review installation prompts separately. After any manual steps, run setup again.
3. .\TailtomyBrowser-cli.exe start --share
   Prepare Tailscale first, then confirm sharing. Keep this terminal open. Ctrl+C stops the app. For local use set AutoShare to false and run start. See SETTINGS.md.

Before phone sharing, open the included tailscale-guide.en.html. The app's Tailscale diagnostics show setup status. This package targets Windows 11 x64. Virtualization, internet access, administrator approval, and a reboot may be required. The app is unsigned. Do not disable Windows security features.

Back up your data from More → Backup before upgrading. The QR code is generated locally and does not contain service or Tailscale credentials.

1. Extract the ZIP and run TailtomyBrowser.exe.
2. In the dashboard, run PC diagnostics. An existing Ubuntu-24.04 WSL environment may be used after inspection. If WSL or Ubuntu is missing, follow the on-screen consent and Windows prompts. Installing or preparing Ubuntu may require internet access and a restart. Do not approve changes you do not understand.
3. Choose optional password protection in Stream settings. Do not reuse a password for another service or account. Tailscale-only mode lets every tailnet device permitted to reach this PC's TCP 18081 control the browser. Use it only after checking the access policy.
4. Select Start stream on this PC, then Open player → Stream. We recommend checking the clock and touch controls on first use. To open public websites, enable “Allow the streamed browser to access public websites” in Stream settings, save and restart the stream.
5. Tailscale is optional for local use. For phone access, install and connect Tailscale on the PC and phone using an account you control. Review the sharing scope before starting share, then scan the QR code from the phone. HTTPS certificate setup may be required. Read the guide before enabling it because certificate issuance can publish the PC's full DNS name in public certificate logs.
6. Stop sharing ends phone access while leaving the local stream running. Exit app stops the stream too. Closing the dashboard tab does not stop the app.

Use the tray icon to reopen the dashboard or exit the app. Keep the PC awake while streaming. See SECURITY.md for data handling and network limits.

Setup and recovery
• Start the exe as a standard Windows user. The dashboard may offer WSL installation. If prompted, restart Windows and reopen the same exe. This will not register the app for automatic startup.
• An existing WSL 2 Ubuntu-24.04 takes precedence. Setup may install missing packages there with Ubuntu root privileges and add the Google update repository. If missing, you can create a separate Ubuntu instance called remote-browser with the standard user rbr. Keep its %USERPROFILE%\.cloud-init\remote-browser.user-data file. The installer does not convert WSL 1.
• The default streaming ID is rbr. Use 1–64 ASCII letters, digits or . _ @ - for the ID. Choose a new streaming password of 12–128 printable ASCII characters without spaces. The app stores the ID and mode, never the password.
• Streaming FPS is shared by all profiles. Choose a codec supported by the device under Video settings while streaming. New settings use automatic encoding (GPU when available, otherwise CPU). Existing CPU settings are kept.
• Resolution follows the player viewport by default. To lock it, quit the app and set FixedResolution for that profile in %APPDATA%\remote-browser\profiles.json. See SETTINGS.md for details.
• While the app is running, use `.\TailtomyBrowser-cli.exe profile list` to check profile status and `.\TailtomyBrowser-cli.exe profile help` for profile commands. See SETTINGS.md for details.
• Upgrading from beta.3 keeps existing settings and saved data. Stream settings are in %APPDATA%\remote-browser\stream.json. Passwords are not stored.
• Public websites are accessible. The dedicated Chrome network blocks LAN, host, Tailscale internal addresses and outbound IPv6. Local file access and app connections such as Web Push and template downloads are separate. Restart streaming after changing networks.
• Local ports 18768–18770 must stay private. Use Windows Tailscale at its standard location. No need to install it inside WSL. Ask the network administrator about TCP 18081 only if existing policy blocks your phone. Never reset other Serve settings.
• Back up player records under More → Backup, then exit and privately copy %APPDATA%\remote-browser before upgrading. It contains stream.json, player.sqlite and notification keys. The browser profile and Selkies stay in Ubuntu under ~/.local/share/remote-browser-trial. JSON backups contain URLs and notes but not login cookies or notification keys.
• Run only one version at a time. Extract updates separately. To revert, exit, preserve current data, then reopen the previous version. Reverting the exe does not undo changes to records. Restore the saved folder only when stopped. To stop using the app, exit and remove the extracted directory. This keeps saved data and installed dependencies. Do not remove shared software or an existing Ubuntu instance.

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
  .\TailtomyBrowser-cli.exe update check
  .\TailtomyBrowser-cli.exe update apply --yes

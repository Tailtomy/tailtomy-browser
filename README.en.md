<img src="deploy/client/play/tailtomy.svg" width="96" alt="Tailtomy">

# Tailtomy Browser

Run a dedicated browser on your Windows or Linux PC and control it from a phone or another computer. As long as the host keeps the session running, you can close the player and reconnect to the same screen.

**[Official website](https://tailtomy.com/en/browser/) · [Template library](https://tailtomy.com/en/browser/templates/)**

**v0.2.0-beta.1** · Windows 11 x64 / Linux x86-64 · [日本語](README.md) · [Windows setup](deploy/windows/README.en.txt) · [Linux setup](deploy/linux/README.en.txt) · [Build](BUILD.md) · [Security](SECURITY.md) · [Stream layouts](TEMPLATES.md)

<p align="center">
  <a href="docs/images/home-en.png"><img src="docs/images/home-en.png" width="31%" alt="Home with a stream preview and monitoring status"></a>
  <a href="docs/images/stream-en.png"><img src="docs/images/stream-en.png" width="31%" alt="Remote browser with navigation controls"></a>
  <a href="docs/images/tasks-en.png"><img src="docs/images/tasks-en.png" width="31%" alt="Tasks with progress counters"></a>
</p>

Preview the session on the home screen, tap to take control, and track tasks in the same player. Screenshots use a demo page and sample data.

**Before sharing** — Your regular desktop stays off the stream, but connected users can operate signed-in accounts. Cookies and downloads may persist in dedicated storage. [See how access works and what to check before sharing](docs/security-design.en.md).

**[Download for Windows or Linux](https://github.com/Tailtomy/tailtomy-browser/releases)**

The streamed browser now defaults to kiosk mode. Choose standard fullscreen under **Stream settings → Display mode** on the host PC or in [stream.json](SETTINGS.md).

## Multiple browsers

Add a profile under **Manage profiles** on the host PC. When two or more profiles are running, tap the name on the home screen or ⇄ in the stream to switch. The previous browser keeps running on the host. Anyone with player access can use every running profile. [Startup and storage](SETTINGS.md#profiles)

## Before you begin

Tailtomy Browser is open-source software provided free of charge.

We cannot guarantee that it will always work correctly or be secure. Please use it at your own discretion and risk.

Before setup or streaming, accept this notice in the dashboard or an interactive terminal. Acceptance is stored per user on this PC and is required again if the notice changes.

Without a display, run `.\TailtomyBrowser-cli.exe setup` on Windows or `./tailtomy-browser setup` on Linux. Review the notice and enter `y` if you agree.

After setup, replace `setup` in the same command with the option for your connection. These steps assume automatic sharing is off (the default). If you enable `AutoShare`, `start` also starts sharing.

- **To connect from your phone**, set up Tailscale on both devices and check who can connect as described in “First connection” below. Run `start --share` and confirm to share just this session.
- **To use the player only on this PC**, run `auth set` first to set a streaming username and password, then run `start`.

Keep the terminal open while streaming. Press `Ctrl+C` to stop. See [settings and commands](SETTINGS.md) for details.

## Downloads

Open **Assets** for `v0.2.0-beta.1` on [GitHub Releases](https://github.com/Tailtomy/tailtomy-browser/releases) and choose the file for your OS. GitHub’s “Source code” archives do not include the executables.

- Windows: `tailtomy-browser-v0.2.0-beta.1-windows-x64.zip`
- Linux: `tailtomy-browser-v0.2.0-beta.1-linux-x64.tar.gz`

Start with `README.txt` or `README.en.txt` in the extracted archive. The app selects a language from your browser settings and provides a manual language switch. Japanese and English Tailscale guides are included.

## Application updates

From v0.2.0-beta.1, choose **Check for updates** on the PC dashboard to review and install releases. The CLI supports `update check` and `update apply --yes`. Applying ends all streams and sharing. [Backup and recovery](SETTINGS.md#app-updates)

## Upgrading from v0.1.0-beta.3

Export your records under **More → Backup**, quit the old app and back up the settings directory. Extract the new build into a separate folder and run it as the same OS user. **Main** keeps the existing browser and progress. Keep your existing settings files when upgrading.

Existing audio-off and CPU-only settings are preserved. To enable audio, quit the app and set `Audio` to `true` in `stream.json`. See [host CLI and configuration examples](SETTINGS.md#profile-cli).

## First connection

1. **Start the host app.** On Windows, unzip the archive and open `TailtomyBrowser.exe`. If you already have a WSL 2 distribution named `Ubuntu-24.04`, setup installs missing packages there with your consent. On Linux, follow the [Ubuntu 24.04 guide](deploy/linux/README.en.txt) and run `./tailtomy-browser` as a regular user in the extracted directory.
2. **Start streaming on the PC.** Choose **Open player → Stream**. We recommend checking the clock and tap counter on first use. Local use does not require Tailscale.
3. **Enable internet access if needed.** The streamed browser starts offline by default. To open public websites, select **Allow the streamed browser to access public websites** in **Stream settings** on the PC, save and restart the stream. The corresponding [configuration setting](SETTINGS.md) is `Online`.
4. **Connect your phone.** Sign in to Tailscale on both devices with the same account. Enable HTTPS Certificates in [DNS settings](https://login.tailscale.com/admin/dns) if needed. Certificate issuance records your PC’s full DNS name in public logs.

**Before sharing**, check which devices can reach TCP 18081 on this PC. In the default Tailscale-only mode, every permitted device can control the browser without a password. Enable password protection if others use your network. Then start sharing and scan the player QR code with your phone.

Use the English / 日本語 button in the header. Each browser origin remembers its selection. The clock has a separate switch and the Windows tray follows the OS language. Remote sites and existing records keep their own language.

## Features

- Add, remove and reorder pages in a template. Use the same feature for separate lists such as daily and weekly tasks. [Example](deploy/client/play/pages.en.yaml)
- Browser audio is on by default. Use the speaker next to the monitor in the Selkies sidebar to stop or resume reception. Your browser remembers this choice separately for each profile until you clear site data. Each profile starts with your previous shared preference, or with audio on if none was saved. The microphone stays disabled. An existing "Audio": false in stream.json keeps audio off. To enable it, stop the app, set Audio to true and restart.
- Use **More → Stream settings** to save separate portrait and landscape controls. With rotation lock off, turn your device to switch resolution and toolbar layout automatically. For a fixed resolution, edit [profiles.json](SETTINGS.md). Use **…** for toolbar position and **☆** for bookmarks and shortcuts.
- Choose and reorder up to three pages in **More → Bottom bar settings**. Your choices carry over when a template update keeps the same page IDs.
- View and manually control a dedicated browser, with navigation and bookmarks
- Templates for browser names, home screens, shortcuts, and monitoring settings
- Screen previews, stillness detection, and optional Web Push notifications on iPhone after adding the player to the Home Screen

Stillness detection observes screen changes and does not infer what happened on the page. All browser input is initiated manually by the user.

## Limits and safety

This unofficial project is not affiliated with the services you access or Tailscale. Check the applicable service terms before using remote input or screen monitoring. Behavior, performance, and setup vary by environment. Compatibility with every PC or phone is not guaranteed.

Release binaries are unsigned. Keep OS security features enabled, verify the download source and hash, and review OS warnings. Share only with trusted devices. See [SECURITY.md](SECURITY.md).

Original work is under the [MIT License](LICENSE). Third-party software remains subject to its own terms. See the included `licenses/` directory.

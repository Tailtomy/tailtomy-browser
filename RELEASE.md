Tailtomy Browser v0.1.0-beta.2 — Windows / Linux · 日本語 / English

## 日本語

### beta.1 からの変更点

- Windows・Linuxとも、配信ブラウザはキオスクモードで起動します。意図せずタブやアドレスバーが出て、配信の表示領域が変わるのを抑えるためです。
- 従来の表示を使う場合は、PCの「配信設定 → 表示モード」で「通常の全画面（F11）」を選んで保存してください。スマホのプレイヤーからは変更できません。
- アプリを終了してから `stream.json` に `"BrowserMode": "fullscreen"` を指定することもできます。省略時または `"kiosk"` でキオスクになります。変更は次の配信開始時に反映されます。

### 更新する方へ

旧版を終了し、設定をバックアップしてから、新しい配布物を別のフォルダーに展開してください。同じOSユーザーで起動すれば既存の設定・プロファイルが使われます。サインインなどでアドレスバーが必要なときは通常の全画面に切り替え、配信ブラウザでF11を押してください。旧版に戻す場合は更新前の設定を復元してください。

### はじめて使う方へ

自宅のPCで動かす専用ブラウザを別端末から手動操作できるベータ版です。ブックマーク、テンプレートによる名称・ホーム・ショートカット・監視設定の管理、プレビュー、静止検知と任意のWeb Pushを利用できます。

「その他」→「テンプレート」から同梱の `pages.yaml` を取り込むと、日課と週課など、同じ機能を複数のページで使えます。「その他」→「フッター設定」で最大3ページを選んで並べ替えられます。

新規導入時は「Tailscaleのみ」です。共有前にTCP 18081の許可範囲を確認してください。パスワード併用は「配信設定」または停止中の auth set で登録します。操作手順は SETTINGS.md を参照してください。

アプリ起動時の配信開始、配信開始時の自動共有、管理画面の自動表示、外部通信は「配信設定」または stream.json で変更できます。両OSとも外部通信は初期値オフです。詳細は SETTINGS.md を参照してください。

同梱の TEMPLATES.md に JSON・YAML の例があります。監視・通知から判定範囲と一致率を変更できます。

- **Windows 11 x64** は `tailtomy-browser-v0.1.0-beta.2-windows-x64.zip` を展開し、`TailtomyBrowser.exe` でWSL 2とUbuntu 24.04の診断を開始します。
- **Ubuntu 24.04 x86-64** では、`tailtomy-browser-v0.1.0-beta.2-linux-x64.tar.gz` を展開します。一般ユーザーで `./tailtomy-browser` を起動します。初回診断で rootless Docker の準備を案内します。配信ブラウザは初期状態ではオフラインです。

同梱の `README.txt` に沿って、初回は時計の表示とタップ操作の確認をおすすめします。管理画面とブラウザ画面はブラウザの言語に合わせて表示され、上部のボタンで切り替えられます。

スマホ共有には両端末のTailscaleとHTTPSが必要です。共有前にTCP 18081に接続できる端末を確認してください。証明書発行時にPCのDNS名が公開記録に残ります。

### ご利用にあたって

Tailtomy Browser は無償で提供されるオープンソースソフトウェアです。

動作の完全性や安全性を保証するものではありません。ご利用にあたっては、ご自身の判断と責任のもとでお使いください。

初回起動時と案内の改定後は、管理画面または対話端末で同意するまで、アプリの導入処理や配信を開始できません。同意した版はこのPCのユーザーごとに保存されます。

画面がない場合は Windows で `.\TailtomyBrowser-cli.exe setup`、Linux で `./tailtomy-browser setup` を実行し、案内を確認して同意する場合は `y` を入力します。配信は同じコマンドの `setup` を `start` に変更して開始します。詳細は SETTINGS.md を参照してください。

配布物は未署名です。この版ではWindowsの新規導入からiPhone操作・通知受信までの一連の動作は実機で未確認です。リモート入力や画面監視の前に利用先の規約を確認してください。

## English

### Changes since beta.1

- Streams on Windows and Linux now open the browser in kiosk mode to reduce accidental changes to the viewport when tabs or the address bar appear.
- To keep the previous behavior, select **Stream settings → Display mode → Standard fullscreen (F11)** on the host PC and save. This setting is unavailable in the remote player.
- Alternatively, quit the app and set `"BrowserMode": "fullscreen"` in `stream.json`. Set it to `"kiosk"` or omit it for the default. Changes take effect the next time the stream starts.

### Upgrading

Quit the old version, back up your settings and extract the new build into a separate folder. Launch it as the same OS user to reuse your settings and browser profile. If you need the address bar for sign-in, use standard fullscreen and press F11 in the streamed browser. Restore the previous settings if you roll back.

### Getting started

This beta lets you manually control a dedicated browser on your home PC from another device. It includes bookmarks, templates for names, home screens, shortcuts and monitoring settings, previews, stillness detection and optional Web Push.

Import and apply `pages.en.yaml` under **More → Templates** to create separate daily and weekly lists. Choose and reorder up to three pages under **More → Bottom bar settings**.

New installations default to Tailscale only. Review access to TCP 18081 before sharing. For password mode, set credentials once in Stream settings or run auth set while stopped. See SETTINGS.md.

Use Stream settings or stream.json for automatic streaming, automatic sharing, dashboard launch and internet access. Both platforms default to offline browsing. See SETTINGS.md.

See TEMPLATES.md for JSON and YAML examples. Choose a region and match percentage in Alerts.

- **Windows 11 x64** — Extract `tailtomy-browser-v0.1.0-beta.2-windows-x64.zip` and start `TailtomyBrowser.exe` to check WSL 2 and Ubuntu 24.04.
- **Ubuntu 24.04 x86-64** — The dashboard guides you through rootless Docker setup. Extract `tailtomy-browser-v0.1.0-beta.2-linux-x64.tar.gz` and run `./tailtomy-browser` as a regular user. The browser starts offline by default.

Follow the included `README.en.txt`. We recommend checking the clock and tap counter on first use. The dashboard and browser screen follow your browser language. Use the header button to switch languages.

Phone sharing requires Tailscale on both devices and HTTPS. Check which devices can reach TCP 18081 before sharing. Certificate issuance records the PC’s DNS name in public logs.

### Before you begin

Tailtomy Browser is open-source software provided free of charge.

We cannot guarantee that it will always work correctly or be secure. Please use it at your own discretion and risk.

Before setup or streaming, accept this notice in the dashboard or an interactive terminal. Acceptance is stored per user on this PC and is required again if the notice changes.

Without a display, run `.\TailtomyBrowser-cli.exe setup` on Windows or `./tailtomy-browser setup` on Linux. Review the notice and enter `y` if you agree. Replace `setup` with `start` to stream. See SETTINGS.md.

These builds are unsigned. The full path from a clean Windows setup to iPhone control and push delivery has not been tested on physical devices for this build. Check applicable service terms before using remote input or screen monitoring.

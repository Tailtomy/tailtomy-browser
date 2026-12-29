# 配信設定 / Stream settings

管理画面の「配信設定」で保存できます。ファイルを直接編集する場合は、先にアプリを終了してください。管理画面を閉じるだけでは終了しません。ファイルがなければ同梱の `stream.example.json` をコピーして stream.json に改名します。UTF-8（BOMなし）で保存し、既存の項目を残します。設定ファイルは実行ユーザーだけが変更できるようにしてください。

- Windows　`%APPDATA%\remote-browser\stream.json`
- Linux　`~/.config/remote-browser-linux-trial/stream.json`（XDG_CONFIG_HOME 指定時はその配下）

| 項目 | 初期値 | 動作 |
| --- | --- | --- |
| BrowserMode | `"kiosk"` | 配信ブラウザの表示モード。省略時もキオスク。`"fullscreen"` でF11で解除できる通常の全画面表示。次の配信開始時に反映。 |
| AutoStart | false | アプリを起動したら初回同意と環境チェックの後に配信を開始。OSのスタートアップ登録は行いません。パスワード併用時は設定済みの認証情報が必要です。 |
| AutoShare | false | 手動・自動どちらの配信開始時にも、Tailscale Serve で HTTPS 18081 の共有を一度試みます。 |
| OpenDashboard | true | 起動時にPCの管理画面を開きます。初回の利用条件確認は優先します。 |
| Online | false | true のときだけ配信ブラウザが公開サイトに接続できます。LAN隔離は継続。通知・テンプレート更新は別通信です。 |

自動共有を有効にすると、共有ごとの確認を省きます。証明書の発行時にPCのTailscale名が公開ログに残ります。共有する前にTCP 18081にアクセスできる端末を確認してください。接続準備ができない場合はPC内配信を継続します。手動で共有を停止した場合、自動で再開するのは次の配信開始時です。

画面なしで使う場合は、まず下記の setup と start --share で試します。通常起動での自動運用には AutoStart と AutoShare を true、OpenDashboard を false にします。Tailscale のみの場合は許可した端末がパスワードなしで操作できます。管理画面を再表示するにはWindowsのトレイ、Linuxの設定フォルダー内の open.html を使います。管理用ファイルを第三者に渡さないでください。

更新前に設定ファイルをバックアップしてください。新しい項目がないときは上の初期値が使われます。Windowsでも外部通信は初期状態でオフです。オフのときは起動URLにかかわらず時計が開きます。時計で戻る先がない場合などは履歴移動できません。独自テンプレートや操作バーの非表示設定は引き続き優先されます。パスワードや認証コードをファイルに書かないでください。

## English

Use Stream settings, or edit the file at the path above without concurrent dashboard edits. Back up the existing file. For a new file, copy stream.example.json as stream.json (UTF-8 without BOM). Keep all fields and restrict write access to the app user. Do not store passwords or login codes.

- BrowserMode defaults to `"kiosk"` even when omitted. Set it to `"fullscreen"` for standard fullscreen with F11 toggling. Restart the stream to apply.
- AutoStart (false) starts a stream after consent and setup when you launch the app. It does not register an OS startup task. Password mode requires saved credentials.
- AutoShare (false) attempts Tailscale Serve once when a manual or automatic stream begins. Enabling it skips future sharing prompts. Review access to TCP 18081 first. Certificate issuance can publish the PC’s Tailscale name. Failed checks leave the stream local. Stopping sharing prevents automatic retries for this session.
- OpenDashboard (true) opens the dashboard on launch. Initial terms still take priority. Reopen from the Windows tray or the private Linux open.html in the settings folder.
- Online (false) permits public websites only when enabled. LAN isolation remains active. Push and template updates use separate connections. Offline starts on the clock, even with a startup URL.

Test with setup and start --share first. For unattended use on normal launch, set AutoStart and AutoShare to true and OpenDashboard to false. In Tailscale-only mode all authorized devices can control the player without a password. Missing fields use the defaults above, including offline browsing on Windows after upgrading. Custom layouts still control toolbar visibility.

## 認証とコンソール操作 / Authentication and console

新規導入時は Tailscale のみです。共有先は TCP 18081 を許可された全端末です。複数人で使うネットワークではパスワードを併用してください。

PC の「配信設定」で「パスワード併用」を選び、ID と専用パスワードを2回入力して保存します。ID は半角英数字と . _ @ - の1〜64文字、パスワードは空白を除く半角英数字・記号12〜128文字です。パスワードの変更がなければ両欄を空にします。配信中の認証変更は確認後にアプリを終了します。再度起動してください。

実行ファイルのあるフォルダーから同じOSユーザーで実行します。Windows は PowerShell、Linux は端末を使います。

初回は同じOSユーザーでブラウザまたは端末のどちらか一方で同意します。setup と start は未同意なら最初に同じ案内を表示します。対話端末で y または Y を入力した場合だけ同意します。空入力、パイプ入力、--yes による同意はできません。auth set と config apply も事前の同意が必要です。パッケージ追加や共有には別の確認があります。Windows の管理者確認、OS再起動、Tailscale ログインなどは自動承認しません。

start は管理画面を起動せず、AutoStart にかかわらず端末を開いている間だけ配信します。AutoShare が true なら保存した設定で自動共有します。false の場合は start --share で今回だけ共有できます。共有時は接続先を対話端末に表示します。管理画面を使わずPC内だけでプレイヤーに接続する場合は、事前に auth set でパスワード併用に設定してください。終了は Ctrl+C または別端末の stop。通常のアプリや setup と同時には起動できません。

Accept once per notice version and OS user, in the dashboard or console. Both setup and start prompt first if necessary. Only y or Y in an interactive terminal accepts. Blank responses, piped input and --yes cannot grant consent. Accept before auth set or config apply. Installations and sharing have separate prompts. Windows elevation, OS restarts and Tailscale login remain separate steps.

start streams in the foreground without a dashboard regardless of AutoStart. It honors AutoShare. When AutoShare is false, start --share asks to share just this session. The player URL is displayed in an interactive terminal when shared. For local-only player access without the dashboard, use auth set first. Stop with Ctrl+C or stop from a second terminal. Do not run alongside setup or the regular app.

| Windows | Linux | 動作 / Action |
| --- | --- | --- |
| `.\TailtomyBrowser-cli.exe consent` | `./tailtomy-browser consent` | 利用案内の確認と同意 / Review and accept the notice |
| `.\TailtomyBrowser-cli.exe setup` | `./tailtomy-browser setup` | 初回診断と導入 / Check and prepare dependencies |
| `.\TailtomyBrowser-cli.exe start` | `./tailtomy-browser start` | 管理画面なしで配信 / Stream without the dashboard |
| `.\TailtomyBrowser-cli.exe start --share` | `./tailtomy-browser start --share` | 今回のみ共有を要求 / Request sharing for this run |
| `.\TailtomyBrowser-cli.exe auth set` | `./tailtomy-browser auth set` | 停止中に登録・再設定し併用に切替 / Set or reset credentials while stopped and enable password mode |
| `.\TailtomyBrowser-cli.exe status` | `./tailtomy-browser status` | 状態確認 / Show state |
| `.\TailtomyBrowser-cli.exe share stop` | `./tailtomy-browser share stop` | 共有のみ停止 / Stop sharing, keep local stream |
| `.\TailtomyBrowser-cli.exe stop` | `./tailtomy-browser stop` | 配信・共有を終了しアプリを停止 / Quit the app and stop both services |
| `.\TailtomyBrowser-cli.exe config apply --yes` | `./tailtomy-browser config apply --yes` | 保存設定を確認し起動中のアプリを再起動 / Validate saved settings and restart the running app |

config apply は配信を切断します。再起動後は AutoStart と AutoShare の設定に従います。AutoStart が false なら手動開始を待ちます。再起動の表示後に status で確認してください。setup は手動開始待ち、local はPC内配信、shared は共有中です。停止中は通常起動で反映します。管理画面を開き直す場合は新しい管理用リンクを使用してください。

パスワードは引数や stream.json に書かないでください。credentials.json にはIDとランダムなソルト、Argon2id の照合値を保存します。Tailscale のみに戻してもこのファイルは残ります。認証情報がない、または ID と一致しないときはパスワード併用の配信を開始できません。設定フォルダーや control.key は共有しないでください。

New installations use Tailscale only. Every device allowed to reach TCP 18081 can control the stream. For shared networks, select password mode in Stream settings, enter an ID (1–64 ASCII letters, digits or . _ @ -) and enter a unique password twice (12–128 printable ASCII characters without spaces). Leave both password fields empty to keep an existing password. Changing active credentials quits the app after confirmation. Launch again.

Run commands from the app folder as the same OS user. Never put passwords in arguments or stream.json. The private credentials.json stores an ID, salt and Argon2id verifier and remains on disk if you switch modes. Missing or mismatched credentials block password-mode streaming. Keep the settings folder and control.key private.

Applying settings disconnects clients. After restart AutoStart and AutoShare determine what starts. Check status again after startup. The setup state waits for manual start, local means PC only and shared means sharing is active. Use the new dashboard link. When stopped, launch normally to apply changes.

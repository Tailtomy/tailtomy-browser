# 配信設定 / Stream settings

管理画面の「配信設定」で保存できます。ファイルの直接編集はアプリ終了中を推奨します。起動中は管理画面・CLIと同時に編集せず、保存後に下記の `config apply --yes` を実行してください。管理画面を閉じるだけでは終了しません。ファイルがなければ同梱の `stream.example.json` をコピーして stream.json に改名します。UTF-8（BOMなし）で保存し、既存の項目を残します。設定ファイルは実行ユーザーだけが変更できるようにしてください。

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

<a id="profiles"></a>
## 複数プロファイル / Multiple profiles

PCの「接続管理 → プロファイル管理」で追加、編集、起動、停止、登録の削除ができます。初期状態では Main が従来の保存先を使います。追加時は自動起動がオンで、そのまま保存すると起動します。一時停止しても次回の配信開始時に再び起動します。不要な場合は「配信開始時に自動起動」を外して保存し、停止します。削除できるのは停止済みで他に登録がある場合のみです。削除は一覧からの除外です。ブラウザのログイン情報や保存ファイルはPCに残り、同名で作り直しても復元されません。

標準では配信枠に合わせて解像度が変わり、同じプロファイルのブラウザの表示領域も変わります。端末の回転ロックを解除して向きを変えてください。固定する場合だけ、アプリ終了中に `profiles.json` の対象プロファイルに `"FixedResolution": true` を設定します。幅と高さは両方を指定するか（例 `"Width": 1368, "Height": 808`）、両方を 0 にして共通の初期サイズを使います。固定中も操作バーは端末の向きに追従します。表示倍率は配信中にSelkiesで調整できます。

解像度と時計専用の設定は各プロファイルの次の起動から有効です。共通設定の外部通信が無効な場合は個別に許可できません。配信ごとにブラウザと仮想画面を起動するので、非表示でもメモリやCPUを使います。ログイン、進捗、監視設定は別々です。縦横別の操作バー設定は端末ごと、プロファイルごとに保存します。配信の認証は共通です。利用者間のアクセス制御には使えません。

全プロファイルで `stream.json` の `FPS` を配信開始時の共通値として使います。旧 `profiles.json` の個別FPSは無視されます。映像コーデックはSelkiesが選択し、配信中にビデオ設定で端末が対応する方式へ変更できます。旧 `Codec` 指定も自動に移行します。`Encoding` は新規設定では `auto`（対応時はGPU、それ以外はCPU）で、既存の `cpu` 指定は維持します。

コンソール起動時は管理画面がありません。停止中に `stream.json` と同じフォルダーの `profiles.json` を編集できます。配列の各要素に `ID`（既存は main、追加は重複しないランダムな小文字16進16桁）、`Name`、`Auto`、`Offline` を設定し、必要なら `Width` と `Height` を指定します。既存のIDは変更・再利用しないでください。追加分の進捗は `profiles/<ID>/player.sqlite` に保存されます。

Use **Manage profiles** on the PC to add, edit, start, stop or remove profiles. Main keeps the original data. New profiles start automatically by default. Stopping one leaves auto-start enabled for the next session. To keep it stopped, disable auto-start and stop it. Only stopped profiles can be removed, and one entry must remain. Removal keeps local files and sign-ins. Reusing a name does not restore them.

By default the remote browser resizes to fit the player. Turn off rotation lock to follow device rotation. To lock the resolution, quit the app and set `"FixedResolution": true` for that profile in `profiles.json`. Specify both dimensions (e.g. `"Width": 1368, "Height": 808`) or set both to zero to use the shared initial dimensions. Adjust display scaling in Selkies during streaming. The toolbar still follows the viewport.

Resolution and clock-only mode apply on the next profile start. The global network restriction always takes precedence. Each browser uses CPU and memory even when not selected. Sign-ins, progress and monitoring settings are separate. Toolbar preferences for each orientation are per device and profile. All profiles share player authentication. Only allow devices you trust with every running browser.

All profiles start with the shared `FPS` from `stream.json`. Legacy per-profile FPS values are ignored. Selkies selects the codec even for older `Codec` settings. Choose a supported codec under Video settings while streaming. New installations default to `Encoding: "auto"` (GPU when supported, otherwise CPU). Existing CPU-only settings are preserved.

Console mode has no dashboard. With the app stopped, edit `profiles.json` beside `stream.json`. Use an array of objects with `ID` (main for the original, 16 random lowercase hexadecimal characters for each additional profile), `Name`, `Auto`, `Offline` and optional `Width` and `Height`. Never change or reuse IDs. Additional player databases live in `profiles/<ID>/player.sqlite`.

<a id="profile-cli"></a>
## PC専用のプロファイル操作 / Host profile commands

配信開始後に、同じPC・同じOSユーザーの別端末で実行します。Windows は `.\TailtomyBrowser-cli.exe`、Linux は `./tailtomy-browser` に続けて下記の引数を指定してください。共有中に起動すると、そのプロファイルも接続許可済みの端末から操作できます。

While the host is streaming, open another terminal as the same OS user. Append the commands below to `.\TailtomyBrowser-cli.exe` on Windows or `./tailtomy-browser` on Linux. Starting a profile while sharing makes it accessible to authorized devices.

| 引数 / Arguments | 動作 / Effect |
|---|---|
| `profile help` | 使い方 / Show usage |
| `profile list` | ID・状態・自動起動・時計限定・名前 / List IDs, state, auto-start, clock-only mode and names |
| `profile add "Clock 2" --auto off --offline on` | 時計専用で登録しIDを出力 / Register a stopped clock and print its ID |
| `profile edit ID --name "Work" --auto on --offline off` | 指定項目だけ変更 / Change only the specified fields |
| `profile start ID` | 起動を要求 / Request startup |
| `profile stop ID` | この配信だけ停止 / Stop this stream only |
| `profile delete ID --yes` | 停止後に登録を解除。最後の1件は削除不可 / Unregister a stopped profile. Keep at least one. |

`ID` は一覧の先頭列に置き換えます。追加時の既定は `--auto on --offline off` で、すぐ起動します。起動・停止の完了は `profile list` で確認できます。通信の変更は対象の次の起動で反映されます。登録削除後も保存データは残ります。同名で再登録しても復元されません。

Replace `ID` with the first column from the list. Adding defaults to `--auto on --offline off` and starts immediately. Check completion with `profile list`. Network changes apply on the next profile start. Deleting a registration retains the files. Reusing the name does not restore them.

### 同梱設定ファイル / Included configuration files

- `stream.default.json` / `stream.example.json` — 新規の共通設定と同じ内容です。実際のファイル名は `stream.json`。Both contain the initial host settings. Use `stream.json` for live settings.
- `profiles.default.json` — Main だけの初期状態です。`profiles.json` がない場合も同じです。Main only, also used when `profiles.json` is missing.
- `profiles.example.json` — Main と停止中の時計の例です。既存IDを維持し、追加には管理画面かCLIの自動採番を推奨します。Example with Main and a stopped clock. Keep existing IDs and prefer the dashboard or CLI to generate new ones.

| ファイル / File | 設定 / Fields | 値 / Values |
|---|---|---|
| stream.json | AuthMode / UserID | `tailscale` or `password` / 1–64 ASCII letters, digits or `._@-` (default `rbr`). パスワードは管理画面で別途設定 / Set the password separately in the dashboard. |
| stream.json | StartURL | Main は空文字・`template`・HTTP(S) URL。追加分は各テンプレート。外部通信許可時のみ / Main accepts an empty string, `template` or an HTTP(S) URL. Other profiles use their templates. Online only. |
| stream.json | FPS / Mbps | 15, 30, 45, 60 / 1–50 Mbps (CBR) |
| stream.json | Encoding / Codec | `auto` or `cpu` / `auto` (Selkies) |
| stream.json | Audio | `true` で受信選択可、`false` で全配信無音 / Allow reception or disable audio for all profiles |
| stream.json | Width / Height / Scale | 初期サイズ・Chrome倍率 / Initial dimensions and Chrome scale (50–200%, step 5) |
| profiles.json | ID / Name | `main` or 16 lowercase hex digits / 1–48 characters, unique |
| profiles.json | Auto / Offline | 自動起動・時計限定 / Auto-start and clock-only mode (booleans) |
| profiles.json | FixedResolution / Width / Height | 固定の有無とサイズ / Lock size and dimensions. Use 0 for both to inherit. |

幅・高さは各320〜3840、幅は8の倍数、高さは偶数、合計8,294,400画素以下です。初期ファイルのコピーは新規作成時だけにしてください。共通設定の再読み込みは `config apply --yes` で、両ファイルの検証後にアプリ全体が再起動します。自動起動・自動共有の設定を先に確認してください。

Dimensions must be 320–3840, width divisible by 8, height even, at most 8,294,400 pixels. Only copy defaults for a new setup. To reload files, `config apply --yes` validates both and restarts the whole app. Check AutoStart and AutoShare first.

<a id="app-updates"></a>
## アプリ本体の更新 / Application updates

v0.2.0-beta.1 以降は、PCの管理画面下部で「更新を確認」→「変更内容」→「更新して再起動」を選べます。更新は手動です。配信中の作業を終え、設定と記録をバックアップし、自動起動・自動共有設定を確認してください。スマホのプレイヤーからは実行できません。

From v0.2.0-beta.1, use **Check for updates**, review **Release notes**, then select **Update and restart** on the PC dashboard. Updates are manual and unavailable in the player. Finish active sessions, back up settings and progress, and check AutoStart and AutoShare before applying.

| OS | 確認のみ / Check only | 適用 / Apply |
|---|---|---|
| Windows | `.\TailtomyBrowser-cli.exe update check` | `.\TailtomyBrowser-cli.exe update apply --yes` |
| Linux | `./tailtomy-browser update check` | `./tailtomy-browser update apply --yes` |

- 同じユーザー・同じフォルダーで実行します。確認だけでは配信は止まりません。適用すると全配信・共有を終了します。管理画面版は保存済み設定で再起動します。停止中はそのまま、コンソール版は更新後に手動で `start` してください。
- 操作時にPCからGitHubへ接続します。配信ブラウザの外部通信設定とは別です。ベータ版では次のベータと正式版、正式版では正式版だけを対象にします。公式リリースの直近100件から選び、対象OSのアーカイブ全体を取得します。GitHub APIのSHA-256と実行ファイルのバージョンを検証します。GitHubと公開者を信頼する方式で、独立した署名検証は行いません。
- 自分だけが書き込めるフォルダーで、元のファイル名を維持してください。Windowsは本体とCLIの両方が必要です。更新対象は実行ファイルのみです。設定、プロファイル、テンプレート、同梱資料は上書きしません。最新の資料はGitHubを参照してください。
- 旧実行ファイルはアプリの隣の `tailtomy-backup-*` に残ります。差し替えや起動確認に失敗した場合は復元を試みます。再起動後に問題があれば全プロセスを終了し、旧実行ファイル一式を元の場所へ戻してください。設定やデータは別途バックアップが必要です。

Use the same account and installation directory. Checking keeps streams running. Applying ends all streams and sharing. The GUI relaunches with saved settings. A stopped app stays stopped. For console sessions, run `start` again manually.

The host contacts GitHub on request, independently of the streaming browser's network setting. Beta builds consider beta and stable versions. Stable builds consider stable versions only. The updater selects from the first 100 official releases, downloads the complete platform archive, checks GitHub's SHA-256 digest and probes the executable versions. This trusts GitHub and the publisher. There is no independent signature check.

Use a private writable folder and keep the original filenames, including both Windows executables. Only executables are replaced. Settings, profiles, templates and bundled documentation remain untouched. See GitHub for current documentation. Previous binaries remain in a local `tailtomy-backup-*` directory. The updater attempts rollback on replacement or startup handshake failure. For problems after restart, quit all instances and restore the previous binaries together. Back up user data separately.

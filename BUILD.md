# ビルド / Build

このリリース用ソースから Windows x64 ZIP と Linux x64 tar.gz を生成します。実行するコマンドはリポジトリルートで次のとおりです。

```sh
cd deploy/client
python3 package_trial.py
```

生成先は `dist/` です。期待する成果物は次のとおりです。

- `tailtomy-browser-v0.2.0-beta.1-windows-x64.zip`
- `tailtomy-browser-v0.2.0-beta.1-linux-x64.tar.gz`

アーカイブには `stream.default.json`、`profiles.default.json`、`stream.example.json`、`profiles.example.json`、 `TEMPLATES.md`、`layout.yaml`、`README.txt` / `README.en.txt`、`tailscale-guide.html` / `tailscale-guide.en.html`、`sample.json` / `sample-v2.json` と `sample.en.json` / `sample-v2.en.json`、`LICENSE.txt`、`licenses/` を収録します。ソーステストは Windows / Linux 実機での動作確認を代替しません。

配布物は未署名です。公開前にアーカイブ内のファイル一覧と SHA-256 を確認してください。第三者のライセンス表示は `licenses/` にあります。

## Build / English

From the repository root, run:

```sh
cd deploy/client
python3 package_trial.py
```

The expected output in `dist/` is `tailtomy-browser-v0.2.0-beta.1-windows-x64.zip` and `tailtomy-browser-v0.2.0-beta.1-linux-x64.tar.gz`. Each archive includes `stream.default.json`, `profiles.default.json`, `stream.example.json`, `profiles.example.json`, `TEMPLATES.md`, `layout.yaml`, Japanese and English readmes and Tailscale guides, localized sample data, `LICENSE.txt`, and `licenses/`. Source tests do not replace testing on Windows and Linux systems.

The packages are unsigned. Check archive contents and SHA-256 before publishing. Third-party license notices are in `licenses/`.

## 検証環境と同梱物 / Verification and bundled files

Ubuntu 24.04 x86-64、Go 1.27.5、Python 3.12 で確認。初回はGoモジュールの取得に通信します。下記は deploy/client で実行します。競合検査にはCコンパイラが必要です。Linuxの実配信を使う統合試験は通常スキップします。

Tested with Go 1.27.5 and Python 3.12 on Ubuntu 24.04 x86-64. The first build fetches Go modules. Run these checks in deploy/client. The race detector requires a C compiler. The Linux container integration test is opt-in.

```sh
go mod verify
go vet ./...
go test -count=1 ./...
go test -race ./...
python3 -m unittest session_test watch_test
```

ブラウザ拡張のソースは [tab-reader](deploy/client/tab-reader)、公開IDと署名済みCRXはその親にあります。通常のビルドに秘密鍵は不要です。拡張を変更する場合は独自の鍵とIDを使ってください。Linux専用の変更済み [Moby プロファイル](deploy/client/security/README.md) は Apache-2.0 です。

The browser extension source is in [tab-reader](deploy/client/tab-reader). The build checks the signed CRX against its source. No private key is needed. Use your own signing key and ID for a modified extension. Never commit the key. The modified Linux [Moby profile](deploy/client/security/README.md) is under Apache-2.0. WSL, Ubuntu, Google Chrome, Docker images, Selkies and Tailscale are obtained separately.

## GitHub Actions

[Build and release](.github/workflows/release.yml) は main 更新時、手動実行時、v で始まるタグの送信時に Ubuntu 上でテストと両 OS のビルドを行います。通常の生成物は7日間保存します。公開リポジトリでは実行履歴や生成物も公開対象として扱ってください。

自動リリースには、フォークではない公開リポジトリ、リポジトリ変数 `ENABLE_RELEASES=true`、main の先端を指す新しい軽量タグが必要です。タグと配布版が一致した場合だけ、専用ジョブで4ファイルを添付します。`vX.Y.Z-beta.N` はプレリリース、`vX.Y.Z` は正式版です。日英の [RELEASE.md](RELEASE.md) にハッシュは書かず、実際の生成物から追記します。手動の Run workflow はリリースを作りません。

The workflow tests and builds both targets on Ubuntu for main pushes, manual runs and v-prefixed tags. Artifacts are retained for seven days. Treat logs and artifacts in public repositories as public. Only a newly pushed lightweight tag matching the package version at the tip of main can trigger a release in a public non-fork repository with `ENABLE_RELEASES=true`. Beta tags are prereleases. Stable tags are regular releases. The release job attaches both archives and their SHA-256 files and adds the actual hashes to the bilingual notes. Manual runs only build.

Linux 版には新規 Ubuntu 向けの setup-ubuntu.sh を同梱します。The Linux archive also includes setup-ubuntu.sh for fresh Ubuntu installations.

配布バージョンは `deploy/client/version.txt` の1行で指定します。Goの埋め込みと配布スクリプトで共有します。将来の更新でも `--update-version` と `--after-update` の起動確認手順と配布ファイル名を維持してください。

Set the release version in `deploy/client/version.txt`. Both the embedded version and the packager use this file. Preserve the executable names and the `--update-version` and `--after-update` handshakes for future upgrades.

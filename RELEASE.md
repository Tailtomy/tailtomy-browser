Tailtomy Browser v0.1.0-beta.3 — Windows / Linux · 日本語 / English

## 🇯🇵 日本語

### セキュリティ
- Windows で、配信中の Chrome と Selkies から Windows ドライブ、WSL の連携用ソケット、配信用データ以外の通常のホーム領域を切り離します。分離に失敗した場合は配信を開始しません。
- 両 OS で Selkies のファイル転送、クリップボード同期、コマンド実行、マイク・カメラ転送、印刷、ゲームパッド、追加の共有リンクを無効にします。

既存の配信を終了し、新しい版で起動すると適用されます。認証方式と専用プロファイルは引き継ぎます。

## 🇺🇸 English

### Security
- On Windows, Chrome and Selkies now run without mounted Windows drives, WSL interop sockets or the rest of the standard WSL home directory. Streaming stops at startup if isolation fails.
- Both platforms disable Selkies file transfers, clipboard sync, commands, microphone and camera forwarding, printing, gamepads and secondary sharing links.

Stop the previous stream and start the new version to apply these changes. Your authentication mode and dedicated browser profile are retained.

---

[Windows x64](https://github.com/Tailtomy/tailtomy-browser/releases/download/v0.1.0-beta.3/tailtomy-browser-v0.1.0-beta.3-windows-x64.zip) · [Linux x64](https://github.com/Tailtomy/tailtomy-browser/releases/download/v0.1.0-beta.3/tailtomy-browser-v0.1.0-beta.3-linux-x64.tar.gz)

Tailtomy Browser v0.2.0-beta.1 — Windows / Linux · 日本語 / English

## 🇯🇵 日本語

### 新機能
- 複数のブラウザを同時に起動し、スマホから切り替えられます。切り替え前のブラウザもPC上で動き続けます。
- 端末の向きに合わせて配信解像度と操作バーが切り替わります。ボタンの表示と順序は縦・横別に設定できます。
- 音声のオン・オフを端末とプロファイルごとに記憶します。映像コーデックは自動選択され、配信中にも変更できます。
- PCの管理画面とCLIからプロファイルを追加・編集・起動・停止・登録解除できます。
- 次回からPC管理画面とCLIで更新を確認・適用できます。適用時は全配信と共有が終了します。

### 修正
- PC管理画面とクライアントのヘッダーを統一しました。配信が1件のときはクライアントのヘッダーにプロファイル名が表示されます。
- iPhoneでブックマークやURLの確認画面を閉じた後、映像が止まる問題を修正しました。

更新前にバックアップを取り、旧版を終了してください。既存のデータはMainが引き継ぎ、音声オフの設定も維持されます。共有中は接続を許可した端末からすべての稼働中プロファイルを操作できます。

## 🇺🇸 English

### New
- Run multiple browsers at once and switch between them on your phone. The previous browser keeps running on your PC.
- The stream and toolbar adapt to device rotation. Choose and arrange buttons separately for portrait and landscape.
- Audio preferences are saved per device and profile. Video codecs are selected automatically and can be changed while streaming.
- Add, edit, start, stop or unregister profiles from the host dashboard or CLI.
- Check for and install future releases from the PC dashboard or CLI. Applying an update ends all streams and sharing.

### Fixed
- The PC dashboard and player now use matching headers. When only one profile is running, its name appears in the player header.
- Fixed a video freeze on iPhone after closing bookmark or URL confirmation dialogs.

Back up your data and quit the old version before upgrading. Main keeps your existing data. Audio stays off if previously disabled. Authorized devices can control every running profile while sharing.

---

[Windows x64](https://github.com/Tailtomy/tailtomy-browser/releases/download/v0.2.0-beta.1/tailtomy-browser-v0.2.0-beta.1-windows-x64.zip) · [Linux x64](https://github.com/Tailtomy/tailtomy-browser/releases/download/v0.2.0-beta.1/tailtomy-browser-v0.2.0-beta.1-linux-x64.tar.gz)

Tailtomy Browser v0.2.0-beta.1

## 🇯🇵 日本語

**🎉 Tailtomy Browser が v0.2 になりました！**

ひとつのブラウザでゲームを動かしたまま、もうひとつで別のゲームや攻略情報を開く。そんな使い方が、スマホからの切り替えだけでできるようになりました。ベータ版を試してくださった皆さん、ありがとうございます！

### 複数のブラウザを、ひとつのスマホから
- PCの「接続管理 → プロファイル管理」でブラウザを追加できます。ログイン状態、テンプレート、日課の進捗、監視設定はプロファイルごとに保存されます。
- ホームのプロファイル名か配信中の「⇄」で切り替えられます。切り替え前のブラウザもPCで動き続けます。
- 追加したプロファイルは標準で自動起動します。PCの管理画面とCLIで、個別の起動・停止・編集・登録解除ができます。

### スマホでの使い勝手を改善
- 端末の回転ロックを解除して横にすると、配信解像度と操作バーが自動で切り替わります。
- 「その他 → 配信画面の設定」で縦・横別にボタンの表示と順序を変更できます。ブックマークは「☆」から開けます。常時表示のバーは標準でオフです。
- ブラウザ音声は新規導入時にオンです。Selkiesのサイドメニューのスピーカーで切り替えると、端末・プロファイルごとに記憶します。
- 映像コーデックを自動選択し、配信中にも利用可能な方式へ変更できます。
- PCとスマホのヘッダーをそろえ、言語切り替えを見直しました。配信が1件でもスマホ側にプロファイル名が表示されます。テンプレート作成時に別のレイアウト名を入力する必要もなくなりました。

### 更新と不具合修正
- 次回からPC管理画面とCLI（`update check` / `update apply --yes`）で更新できます。適用時はすべての配信と共有が終了します。
- 共通の配信設定と複数プロファイルの初期設定ファイル・記入例を同梱しました。
- iPhoneでブックマークやURLの確認画面を閉じた後、タップするまで映像が止まる問題を修正しました。

**旧版からの更新**　今回はバックアップを取って旧版を終了し、新版を別フォルダーへ展開してください。既存のデータは Main が引き継ぎ、音声オフの設定も維持されます。共有を許可した端末からはすべての稼働中プロファイルを操作できます。

## 🇺🇸 English

**🎉 Tailtomy Browser v0.2 is here!**

Keep a game running in one browser while you open a second game or check a guide in another. You can now switch between them right from your phone. Thanks to everyone who tried the beta and shared feedback!

### Multiple browsers, one phone
- Add browsers under **Manage profiles** on your PC. Each keeps its own sign-ins, templates, daily progress and monitoring settings.
- Tap the profile name on Home or **⇄** while streaming. The previous browser keeps running on your PC.
- New profiles start automatically by default. Start, stop, edit or unregister them individually from the PC dashboard or CLI.

### A better fit for your phone
- With rotation lock off, the stream resolution and toolbar adapt when you turn your phone.
- Choose and arrange buttons separately for portrait and landscape in the stream settings under **More**. Open bookmarks with **☆**. The bookmark strip is hidden by default.
- Browser audio is on for new installations. The speaker toggle in the Selkies sidebar remembers your choice for each device and profile.
- Video codecs are selected automatically. You can switch between available codecs while streaming.
- The dashboard and player now share a header design and a new language switcher. The player shows the profile name even when only one browser is running. You no longer need a separate layout name when creating a template.

### Updates and fixes
- Install future releases from the PC dashboard or CLI (`update check` / `update apply --yes`). Applying an update ends all streams and sharing.
- Both downloads include defaults and examples for shared stream settings and multiple profiles.
- Fixed an iPhone issue where video froze after a bookmark or URL confirmation until you tapped the screen.

**Upgrading from an earlier version**　Back up your data, quit the old app and extract this release into a separate folder. Main keeps your existing data. Audio stays off if previously disabled. Devices allowed to connect can control every running profile while sharing.

---

[Windows x64](https://github.com/Tailtomy/tailtomy-browser/releases/download/v0.2.0-beta.1/tailtomy-browser-v0.2.0-beta.1-windows-x64.zip) · [Linux x64](https://github.com/Tailtomy/tailtomy-browser/releases/download/v0.2.0-beta.1/tailtomy-browser-v0.2.0-beta.1-linux-x64.tar.gz)

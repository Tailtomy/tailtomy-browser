<img src="deploy/client/play/tailtomy.svg" width="96" alt="Tailtomy">

# Tailtomy Browser

自宅の Windows または Linux PC で動く専用ブラウザを、スマートフォンや別の PC のブラウザから操作できます。画面を閉じてもホスト PC で配信を続けていれば、再接続して同じ画面に戻れます。

**[公式サイト](https://tailtomy.com/browser/) · [テンプレート一覧](https://tailtomy.com/browser/templates/)**

**v0.1.0-beta.3** · Windows 11 x64 / Linux x86-64 · [English](README.en.md) · [Windows 導入](deploy/windows/README.txt) · [Linux 導入](deploy/linux/README.txt) · [ビルド](BUILD.md) · [安全上の注意](SECURITY.md) · [配信テンプレート](TEMPLATES.md)

<p align="center">
  <a href="docs/images/home-ja.png"><img src="docs/images/home-ja.png" width="31%" alt="ホームで配信プレビューと監視状況を確認"></a>
  <a href="docs/images/stream-ja.png"><img src="docs/images/stream-ja.png" width="31%" alt="操作バーから配信中のページを操作"></a>
  <a href="docs/images/tasks-ja.png"><img src="docs/images/tasks-ja.png" width="31%" alt="タスクごとに進み具合を記録"></a>
</p>

ホームでプレビューを確認し、タップして配信画面へ。タスクの進捗も同じプレイヤーで管理できます。 デモ用のページとサンプルデータを使用しています。

**共有する前に**　普段のデスクトップは配信されませんが、接続した人は専用ブラウザでログイン中のサービスを操作できます。配信用の保存領域には Cookie やダウンロードしたファイルが残る場合があります。[仕組みとセキュリティ、共有前の確認事項](docs/security-design.md)をご覧ください。

**[Windows・Linux 版をダウンロード](https://github.com/Tailtomy/tailtomy-browser/releases)**

配信ブラウザはキオスクが標準です。従来の全画面表示はPCの「配信設定 → 表示モード」または [stream.json](SETTINGS.md) で選べます。

## ご利用にあたって

Tailtomy Browser は無償で提供されるオープンソースソフトウェアです。

動作の完全性や安全性を保証するものではありません。ご利用にあたっては、ご自身の判断と責任のもとでお使いください。

初回起動時と案内の改定後は、管理画面または対話端末で同意するまで、アプリの導入処理や配信を開始できません。同意した版はこのPCのユーザーごとに保存されます。

画面がない場合は Windows で `.\TailtomyBrowser-cli.exe setup`、Linux で `./tailtomy-browser setup` を実行し、案内を確認して同意する場合は `y` を入力します。

セットアップ後は、接続方法に合わせて同じコマンドの `setup` を置き換えます。以下は自動共有がオフ（初期設定）の場合です。`AutoShare` がオンの場合は `start` でも共有を開始します。

- **スマートフォンから接続する場合**は、両端末で Tailscale を準備し、下の「最初の接続」で共有範囲を確認します。`start --share` で起動し、確認に同意すると今回の配信だけを共有します。
- **この PC 内だけで使う場合**は、先に `auth set` で配信用の ID とパスワードを設定し、`start` で起動します。

配信中は端末を開いたままにしてください。終了するには `Ctrl+C` を押します。詳しくは [設定とコマンド](SETTINGS.md) を参照してください。

## ダウンロード

[GitHub Releases](https://github.com/Tailtomy/tailtomy-browser/releases) で `v0.1.0-beta.3` の **Assets** を開き、OS に合わせて次のファイルを選んでください。GitHub が生成する「Source code」には実行ファイルが含まれません。

- Windows: `tailtomy-browser-v0.1.0-beta.3-windows-x64.zip`
- Linux: `tailtomy-browser-v0.1.0-beta.3-linux-x64.tar.gz`

展開したアーカイブ内の `README.txt` または `README.en.txt` から始めてください。アプリの表示言語はブラウザーの言語設定で選ばれ、画面上で切り替えられます。Tailscale の案内も日本語・英語を収録します。

## 最初の接続

1. **ホスト PC で起動します。** Windows では ZIP を展開し、`TailtomyBrowser.exe` を開きます。既存の WSL 2 環境 `Ubuntu-24.04` がある場合、同意後に不足パッケージを追加します。Linux では [Ubuntu 24.04 の導入手順](deploy/linux/README.txt)に従い、展開先で一般ユーザーとして `./tailtomy-browser` を実行します。
2. **PC で配信を開始します。** 「プレイヤーを開く」→「配信を開く」で操作できます。初回は時計の表示とタップの確認をおすすめします。PC 内での利用に Tailscale は不要です。
3. **必要に応じて外部通信を許可します。** 初期設定では配信ブラウザはオフラインです。公開サイトを開くには、PC の「配信設定」で「配信ブラウザから公開サイトへの接続を許可する」をオンにして保存し、配信を開始し直します。[設定ファイル](SETTINGS.md)では `Online` に対応します。
4. **スマートフォンから接続します。** 両端末で同じアカウントの Tailscale に接続し、必要に応じて [DNS 設定](https://login.tailscale.com/admin/dns)で HTTPS Certificates を有効にします。証明書の発行時に PC の完全な DNS 名が公開ログに残ります。

**共有を始める前に**、この PC の TCP 18081 に接続できる端末を確認してください。初期設定の「Tailscaleのみ」では、許可された全端末がパスワードなしで操作できます。他の人も使うネットワークでは「パスワード併用」を選んでください。確認後に共有を開始し、スマートフォンでプレイヤー用 QR コードを読み取ります。

上部の English / 日本語 ボタンで表示を切り替えます。選択は端末・接続先別に保存されます。時計画面は別の切り替え、トレイはOSの言語を使います。配信先サイトや入力済みデータは翻訳しません。

## 主な機能

- テンプレートによるページの追加・削除・並べ替え。同じ機能を日課と週課などに分けられます。[設定例](deploy/client/play/pages.yaml)
- 「その他 → フッター設定」でよく使うページを最大3件選択して並べ替え。テンプレートを更新しても同じIDのページは選択順を維持します。
- 専用ブラウザ画面の表示と手動タッチ操作、戻る・進む、再読み込み、ブックマーク
- 名称、ホーム画面、ショートカット、監視設定などのテンプレートによる手動管理
- 画面プレビュー、静止検知、iPhone 向けの任意の Web Push 通知（ホーム画面に追加して利用）

静止検知は画面の変化を調べるもので、ページ上で起きたことを判定しません。ブラウザへの入力は利用者が手動で行います。

## 制限と注意

この非公式プロジェクトは利用先のサービスや Tailscale と提携していません。リモート入力や画面監視に関する利用先サービスの規約を事前に確認してください。動作・性能・セットアップ結果は環境によって異なり、すべての PC やスマートフォンでの動作を保証しません。

配布バイナリは未署名です。OS のセキュリティ機能を無効にせず、配布元とハッシュを確認し、OS の警告を確認してください。配信共有は信頼できる端末に限ってください。詳しくは [SECURITY.md](SECURITY.md) を参照してください。

自作部分は [MIT License](LICENSE) です。第三者ソフトウェアには各提供元のライセンスが適用されます。同梱の `licenses/` を確認してください。

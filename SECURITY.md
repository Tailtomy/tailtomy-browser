# 安全に使うために / Security

- 個人の信頼できる PC と端末で使用してください。共有相手は専用ブラウザを操作でき、保存データや通知先を変更できます。
- Tailscale 共有を始める前に、接続を許可される端末とネットワーク範囲を確認してください。URL、QR、管理用リンクを公開したり転送したりしないでください。ルーターのポート開放は不要です。
- 配信用ブラウザの通信制限は、公開サイトやアプリ本体、WSL / Linux ホスト内のファイル・通信すべてを隔離するものではありません。信頼できないリンクやテンプレートを開かないでください。
- 配信プロファイル、Cookie、設定、バックアップ、通知鍵は機密情報として扱ってください。バックアップには URL やメモが含まれる場合があります。暗号化保管はアプリが保証しません。
- Web Push を使う場合、通知は Apple の通知サービスを経由します。不要なら通知を登録しないでください。
- 配布バイナリは未署名です。OS の保護機能を無効化せず、信頼できるリリースから取得してください。日時が正しい状態で署名状態や警告を確認してください。

## 脆弱性の報告 / Reporting a vulnerability

脆弱性の詳細を公開 Issue に投稿しないでください。リポジトリの Security タブに非公開の報告手段が表示される場合はそちらを使ってください。表示されない場合は、詳細を伏せて非公開連絡先の案内だけを公開で依頼してください。

Do not post vulnerability details in a public issue. Use a private reporting option in the repository's Security tab if available. If none is shown, publicly ask only for instructions to reach a private contact and omit technical details.

## Security and privacy

- Use only devices you trust. Anyone with player access can control the browser, edit records and change the notification subscription. Do not share the QR, URLs or dashboard launcher.
- Tailscale-only mode permits all devices allowed to access TCP 18081 on the PC. Prefer password authentication. Do not expose local ports 18768–18770, enable Funnel or forward router ports.
- Browser networking limits do not protect against public services, local file access or requests made separately by the app. Review links and template sources before use.
- Treat profiles, cookies, backups and push keys as sensitive. The app does not guarantee encryption at rest. Apple handles optional push delivery. Screen previews still refresh while monitoring is disabled.
- These packages are unsigned. Verify their source and checksums and keep OS protections enabled.

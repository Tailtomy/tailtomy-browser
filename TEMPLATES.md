# 配信画面の設定 / Stream layouts

## 日本語

「その他 → テンプレート → JSON / YAML を選択」で同梱の `layout.yaml` または `sample.json` を開き、URLを確認して取り込みます。リストは取り込み時に追加され、画面設定は登録中の「適用」で切り替わります。「標準に戻す」で解除できます。編集・JSON書き出しも同じ画面です。設定やURLを共有する前に、個人情報やログイン用の値がないか確認してください。

「監視・通知 → 範囲・一致率を変更」で、全画面・上半分・下半分を選ぶか、上下左右の端を数値で指定します。左上が0%、右下が100%です。手動設定はPCに保存され、全端末・全テンプレートに優先します。「手動設定を解除」で適用中の設定に戻ります。プレビューも同じ範囲を取得し、監視オフでも更新します。

標準では5秒ごとに直近4枚を比較します。範囲を64区画に分け、一度も変化しなかった区画の割合が基準以上なら静止です。75%なら48区画、60%なら39区画以上です。下げると動いている画面を静止と判定しやすくなります。変更時は判定をリセットし、動きが続いた後の静止で通知します。

## English

In **More → Templates**, select the bundled `layout.yaml` or `sample.en.json`, check the URLs and import. List entries appear immediately. Choose **Apply** to switch the layout. Edit or export JSON here. Remove personal information and login URLs before sharing.

In **Alerts**, edit the region and match threshold. Pick a preset or enter edge positions as percentages from the top left. A saved manual override applies across devices and templates until you choose **Use defaults**. Preview uses the same area, even with alerts off. The default compares four frames taken five seconds apart. At 75%, at least 48 of 64 regions must remain unchanged throughout the window. At 60%, 39 suffice. Lower values may produce false alerts. Changing the settings resets detection. Alerts require sustained movement followed by stillness.

## YAML / JSON

```yaml
schema: 1
id: workspace
revision: 1
title: Workspace
profile:
  name: Workspace
  position: bottom
  buttons: [back, forward, reload, bookmarks, monitor]
  homeLabel: Example
  homeUrl: https://example.org/
  region: {left: 0, top: 0, right: 100, bottom: 50, matchPercent: 75}
```

- `profile.name` は旧版・共有サイトとの互換用です。v0.2.0-beta.1 からアプリへの取り込み時には省略できます。表示には `title` を使います。 / Optional on import from v0.2.0-beta.1. The app displays `title` and retains or fills in `profile.name` for older clients and the sharing site. `position` is top, bottom or hidden. Saved device layouts take precedence. Enable scrollLeft and scrollRight in Stream settings. 端末で保存した配信画面の設定が優先されます。左右スクロールは設定から有効にできます。 ホームとメニューは固定 / Home and menu remain available.
- `startUrl` はPCで起動先にテンプレートを選んだときのみ使用 / opt in on the PC for the next start. `shortcuts` accepts up to 12 label/url pairs. HTTP(S) only. Linux requires external access enabled.
- `labels` で名称変更、`hidden` で非表示 / rename or hide task, growth, exchange, material, event, bookmark. `categories` and `stages` provide choices. `items` is optional for layouts. See sample.json for list entries.
- `region` は上記5項目 / integer coordinates 0–100, minimum width and height 10%, matchPercent 1–100. Defaults to full screen at 75%. `intervalSeconds` 2–60, `frameCount` 2–12, `message` notification text, `dailyResetHour` 0–23 JST.
- 512 KiB 以下の単一文書 / single document, no YAML tags, anchors or aliases. 設定からスクリプト実行、認証・共有・Selkiesの変更はできません / no scripts, authentication, sharing or Selkies changes.
- 自動更新は公開の raw.githubusercontent.com で同じ id の revision を増やします。URLや画面設定の変更は手動で再確認し、レイアウトは再適用してください。 / Optional public GitHub feeds require the same id and a higher revision. Review changed URLs or layout settings manually and reapply the layout.

## ページの追加・削除 / Custom pages

「その他 → テンプレート」で `pages.yaml` を選び、「取り込む」→「適用」と進みます。配布版では同じ名前のファイルが展開先にあります。編集時はテンプレートの `id` を維持し、`revision` を増やして再適用します。

```yaml
schema: 1
id: routines
revision: 1
title: 習慣
profile:
  name: 習慣
  pages:
    - {id: daily, kind: task, title: 日課, cycle: day}
    - {id: weekly, kind: task, title: 週課, cycle: week}
items:
  - {id: walk, kind: task, pageId: daily, title: 散歩}
  - {id: plan, kind: task, pageId: weekly, title: 次週の計画}
```

- 初期状態では `profile.pages` の順に先頭3ページを下部に、残りを「その他」に表示します。ホームとその他は固定です。省略時は従来の構成、空配列 `[]` では管理用の項目だけが残ります。`hidden` は同じ種類の全ページを隠します。
- 最大50ページ。各ページの `id` は一意の半角英数字で始め、以降は英数字と `_`、`-`、`.` で合計80文字以内にします。名前や順序を変える場合もIDは維持します。`kind` は task、growth、exchange、material、event、bookmark が使えます。
- 「その他 → フッター設定」で最大3件を追加・解除し、↑ ↓ で並べ替えて「保存」します。0件でも保存できます。設定は配信元PCでテンプレートごとに共有され、再適用時は同じIDのページを維持します。削除・非表示のページは外れます。「初期設定に戻す」→「保存」でテンプレートの指定に戻ります。
- 作者は `profile` 内に `footer: [weekly, daily]` のように初期表示するページIDを順に指定できます。重複なしで表示対象の0〜3件を指定します。
- 項目の `pageId` は同じ種類のページのIDです。項目IDはテンプレート全体で一意にします。ページ未指定の項目は同じ種類の先頭に表示します。編集時に同じ種類のページ間で移動できます。素材の必要数は従来どおり同名で合算します。
- task と exchange の `cycle` は day、week、month、once から選べます。新規入力と、ページ指定があり周期を省略した項目に使います。移動だけでは既存の周期は変わりません。周期を変えると進捗の集計期間が変わります。
- ページを削除するときは、そのページのテンプレート項目も別ページに移すか削除します。手入力の記録は残り、「標準に戻す」で確認できます。更新前に「その他 → バックアップ」で保存してください。新形式のデータは旧版で読み込めません。

Import the bundled `pages.en.yaml` in **More → Templates** and choose **Apply**. Keep the template ID, increase the revision and reapply after edits.

- By default the first three pages appear in the bottom bar and the rest under More. Home and More stay available. Omit `pages` for the original layout or use `[]` for no list pages. `hidden` hides all pages of a kind.
- Define up to 50 pages. Keep IDs stable and unique, starting with an ASCII letter or digit and using letters, digits, underscores, dots or hyphens (80 characters maximum). Use task, growth, exchange, material, event or bookmark.
- In **More → Bottom bar settings**, add or remove pages, reorder with ↑ ↓ and save up to three, including none. Preferences are shared across devices on the host per template. Reapplying keeps the order for matching IDs and drops removed or hidden pages. Choose **Restore defaults → Save** to follow the template again.
- Authors can set `footer: [weekly, daily]` inside `profile` to specify zero to three distinct visible page IDs in order.
- Item IDs are unique across the template. Set `pageId` to a page of the same kind. Unassigned items appear on the first page of their kind. Edit an item to move it. Material requirements still aggregate by name.
- Task and exchange pages may default to day, week, month or once. This applies to new entries and assigned template items with no cycle. Moving an existing entry keeps its cycle. Changing the cycle changes the tracking period.
- Move or remove referenced template items before removing a page. Use the standard layout to recover manual entries. Back up before upgrading. Older versions cannot read the new fields.

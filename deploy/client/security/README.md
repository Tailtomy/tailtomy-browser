# Linux 専用ブラウザの保護

[Docker 標準プロファイルの原本](https://github.com/moby/profiles/blob/seccomp/v0.3.0/seccomp/default.json)は Moby seccomp v0.3.0。Apache-2.0 のライセンスは Moby-LICENSE.txt に同梱。chromium-seccomp.json は末尾に Chromium 用の引数完全一致ルール4件を追加した変更版。対象は x86-64。Dockerの組み込み設定は変更しない。更新時は Docker が利用する原本との差分を再確認する。

Chromium が自身を分離するために必要な clone と unshare の引数だけを配信用コンテナで許可する。コンテナの全プロセスにこの例外が適用される。特権、SYS_ADMIN、新規の外部ポート、無制限のseccompは使用しない。起動に失敗してもサンドボックスを無効化して再試行しない。

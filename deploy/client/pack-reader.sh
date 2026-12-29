#!/bin/bash
# Run only when changing the extension. Keep the signing key outside source and packages.
set -euo pipefail
umask 077
cd "$(dirname "$0")"
key="${XDG_DATA_HOME:-$HOME/.local/share}/remote-browser-build/tab-reader.pem"
mkdir -p "$(dirname "$key")"
if [[ ! -f "$key" ]]; then
  if [[ -e tab-reader.id ]]; then echo "既存の署名鍵が必要です。" >&2; exit 1; fi
  (set -C; openssl genrsa 2048 > "$key")
fi
image=$(sed -n 's/^const image = "\(.*\)"/\1/p' runtime_linux.go)
[[ $image == lscr.io/linuxserver/chromium@sha256:* ]]
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
install -d -m 755 "$tmp/ext"
install -m 644 tab-reader/{manifest.json,worker.js} "$tmp/ext/"
openssl pkey -in "$key" -pubout -outform DER | sha256sum | cut -c1-32 | tr 0-9a-f a-p > "$tmp/id"
if [[ -e tab-reader.id ]]; then cmp "$tmp/id" tab-reader.id; fi
/usr/bin/docker --host "unix:///run/user/$(id -u)/docker.sock" run -i --rm --network none --pull=never --user abc \
  --mount "type=bind,source=$tmp/ext,target=/opt/source,readonly" --entrypoint /bin/sh "$image" -ec '
    umask 077; export HOME=/tmp; cp -R /opt/source /tmp/reader
    cat > /tmp/reader.pem
    wrapped-chromium --user-data-dir=/tmp/profile --pack-extension=/tmp/reader --pack-extension-key=/tmp/reader.pem >&2
    cat /tmp/reader.crx' < "$key" > "$tmp/reader.crx"
test "$(head -c4 "$tmp/reader.crx")" = Cr24
cp "$tmp/id" tab-reader.id
cp "$tmp/reader.crx" tab-reader.crx

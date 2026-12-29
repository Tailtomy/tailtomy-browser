#!/bin/bash
# Only for a fresh Ubuntu 24.04 Desktop. Run as a regular user, never with sudo.
set -euo pipefail
export PATH=/usr/sbin:/usr/bin:/sbin:/bin
die() { printf '%s\n' "$1" >&2; exit 1; }
[ "$EUID" != 0 ] || die 'sudo なしで起動してください。 / Run this script without sudo.'
. /etc/os-release
[[ "$ID:$VERSION_ID:$(dpkg --print-architecture)" == ubuntu:24.04:amd64 ]] || die 'Ubuntu 24.04 amd64 only.'
case "${1:-}" in
 docker)
  repo=https://download.docker.com/linux/ubuntu
  keyurl=$repo/gpg
  name=docker
  component=stable
  extension=asc
  packages=(docker-ce docker-ce-cli containerd.io docker-ce-rootless-extras uidmap slirp4netns dbus-user-session)
  conflicts=(docker.io docker-ce docker-ce-cli containerd containerd.io runc podman-docker moby-engine)
  paths=(/usr/bin/docker /usr/bin/dockerd /var/lib/docker /var/run/docker.sock "$HOME/.local/share/docker" "$HOME/.config/systemd/user/docker.service")
  echo 'Docker と依存パッケージを追加します。システムの Docker も起動し、ネットワーク設定が追加される場合があります。'
  echo 'Docker installation can start a system daemon and add network rules. Set up user-mode Docker separately in the dashboard.'
  ;;
 tailscale)
  repo=https://pkgs.tailscale.com/stable/ubuntu
  keyurl=$repo/noble.noarmor.gpg
  name=tailscale
  component=main
  extension=gpg
  packages=(tailscale)
  conflicts=(tailscale)
  paths=(/usr/bin/tailscale /var/lib/tailscale /run/tailscale/tailscaled.sock)
  echo 'Tailscale を追加します。ログイン・権限付与・共有は行いません。 / Installs Tailscale without signing in, granting operator access or sharing.'
  ;;
 *) die 'Usage: bash ./setup-ubuntu.sh docker|tailscale';;
esac
# Use the bundled app's versioned per-user consent before any installation.
"$(dirname -- "$0")/tailtomy-browser" consent
for path in "${paths[@]}"; do
 [[ ! -e "$path" && ! -L "$path" ]] || die '既存環境を検出。変更しません。 / Existing installation detected. Nothing changed.'
done
for pkg in "${conflicts[@]}"; do
 if dpkg-query -W -f='${db:Status-Status}' "$pkg" 2>/dev/null | grep -qx installed; then
  die "既存パッケージを確認してください。 / Review installed package: $pkg"
 fi
done
key=/etc/apt/keyrings/remote-browser-$name.$extension
list=/etc/apt/sources.list.d/remote-browser-$name.list
line="deb [arch=amd64 signed-by=$key] $repo noble $component"
for source in /etc/apt/sources.list /etc/apt/sources.list.d/*.{list,sources}; do
 if [[ -f "$source" && "$source" != "$list" ]] && grep -Fq "$repo" "$source"; then
  die '公式リポジトリが設定済みです。 / Repository already configured. Review it before continuing.'
 fi
done
printf "APT: %s\nPackages: %s\n" "$line" "${packages[*]}"
read -r -p '公式APTリポジトリを追加して続行しますか？ / Add this repository and continue? [y/N] ' answer
[[ "$answer" == y || "$answer" == Y ]] || exit 0
sudo apt-get update
sudo apt-get --no-remove install ca-certificates curl
tmp=$(mktemp -d)
trap 'rm -f "$tmp/key" "$tmp/list"; rmdir "$tmp"' EXIT
curl -fsSL --proto '=https' --proto-redir '=https' "$keyurl" -o "$tmp/key"
test -s "$tmp/key"
printf '%s\n' "$line" > "$tmp/list"
for pair in "key:$key" "list:$list"; do
 target=${pair#*:}
 if [[ -e "$target" || -L "$target" ]]; then
  [[ ! -L "$target" ]] && cmp -s "$tmp/${pair%%:*}" "$target" || die "上書きしません。 / Refusing to overwrite $target"
 fi
done
[[ -d /etc/apt/keyrings ]] || sudo install -d -m 0755 /etc/apt/keyrings
[[ -f "$key" ]] || sudo install -m 0644 "$tmp/key" "$key"
[[ -f "$list" ]] || sudo install -m 0644 "$tmp/list" "$list"
sudo apt-get update
sudo apt-get --no-remove install "${packages[@]}"
echo '管理画面で再診断してください。 / Run diagnostics again in the dashboard.'

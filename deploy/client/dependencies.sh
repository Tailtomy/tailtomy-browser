set -eu
. /etc/os-release
test "$ID" = ubuntu && test "$VERSION_ID" = 24.04 && test "$(uname -m)" = x86_64 || exit 1
set --
for pkg in xvfb xauth openbox python3-venv libgl1-mesa-dri x11-xserver-utils x11-utils libxtst6 ca-certificates wget slirp4netns iptables iproute2; do
  if [ "$(dpkg-query -W -f='${Status}' "$pkg" 2>/dev/null || :)" != "install ok installed" ]; then
    set -- "$@" "$pkg"
  fi
done
if [ "${RBR_MODE:-check}" != install ]; then
  if ! command -v google-chrome-stable >/dev/null; then set -- "$@" google-chrome-stable; fi
  echo "$*"
  exit 0
fi
test "$(id -u)" = 0
export DEBIAN_FRONTEND=noninteractive
if [ "$#" -gt 0 ]; then
  apt-get update
  apt-get install -y --no-remove "$@"
fi
if ! command -v google-chrome-stable >/dev/null; then
  deb=$(mktemp -d)
  trap 'rm -f "$deb/chrome.deb"; rmdir "$deb"' EXIT
  wget -q --max-redirect=0 -O "$deb/chrome.deb" https://dl.google.com/linux/direct/google-chrome-stable_current_amd64.deb
  test "$(dpkg-deb -f "$deb/chrome.deb" Package)" = google-chrome-stable
  test "$(dpkg-deb -f "$deb/chrome.deb" Architecture)" = amd64
  apt-get install -y --no-remove "$deb/chrome.deb"
fi

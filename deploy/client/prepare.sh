set -eu
umask 077
cd "$HOME"
base="$HOME/.local/share/remote-browser-trial"
test "$(id -u)" != 0
mkdir -p "$base"
if ! test -x "$base/venv/bin/selkies" || ! "$base/venv/bin/python" -c 'from importlib.metadata import version; assert version("selkies")=="2.3.1"'; then
  python3 -m venv "$base/venv"
  "$base/venv/bin/python" -m pip --isolated install --only-binary=:all: --index-url https://pypi.org/simple --require-hashes -r /dev/stdin <<'WHEEL'
selkies==2.3.1 --hash=sha256:45fc758788f7e2dcb00aa9326b4d9362b06457e75a2496e06a8474678cd2e316
WHEEL
fi

"""Runs as abc in a network-isolated streaming container. No Docker or host credentials."""
import json
import os
from pathlib import Path
import select
import subprocess
import sys
import time
import urllib.request

os.environ.update(HOME='/config', DISPLAY=':1', XAUTHORITY='/config/.XDG/Xauthority')
data = json.loads(sys.stdin.buffer.readline(32768))
# The image assigns the new volume to abc during its own initialization.
for _ in range(60):
    if os.access('/config', os.W_OK | os.X_OK):
        break
    time.sleep(.2)
else:
    sys.exit(1)
reader_endpoint = setup_reader(Path('/config/rbr-profile'), data['readerID'])
online = Path('/sys/class/net/eth0').exists()

def browser_ready():
    # Selkies also serves the empty desktop when Chromium is blocked by a profile lock.
    if not Path('/config/rbr-profile/SingletonSocket').is_socket():
        return False
    # A renderer must have Chromium's filter in addition to Docker's.
    for proc in Path('/proc').glob('[0-9]*'):
        try:
            if (proc / 'comm').read_text().strip() != 'chromium':
                continue
            args = (proc / 'cmdline').read_bytes().replace(bytes([0]), b' ').split()
            if b'--no-sandbox' in args:
                return False
            if b'--type=renderer' in args:
                status = dict(row.split(':', 1) for row in (proc / 'status').read_text().splitlines() if ':' in row)
                if int(status.get('Seccomp_filters', 0)) >= 2 and status.get('NoNewPrivs', '').strip() == '1':
                    break
        except OSError:
            continue
    else:
        return False
    windows = subprocess.run(
        ['xwininfo', '-root', '-tree'], stdout=subprocess.PIPE,
        stderr=subprocess.DEVNULL, timeout=2, check=False)
    return windows.returncode == 0 and any(
        b'chromium' in line.lower() and b'tailtomy browser' in line.lower()
        for line in windows.stdout.splitlines())


for _ in range(90):
    try:
        with urllib.request.urlopen("http://127.0.0.1:3000/", timeout=1) as res:
            if res.status == 200 and Path(os.environ['XAUTHORITY']).exists() and browser_ready():
                break
    except OSError:
        pass
    time.sleep(.4)
else:
    sys.exit(1)

cfg = data.get("settings", {})
if cfg.get("Width") and cfg.get("Height"):
    subprocess.run(["/usr/bin/selkies", "resize", f"{cfg['Width']}x{cfg['Height']}"], timeout=8, check=True, stdout=subprocess.DEVNULL)

watch = subprocess.Popen([sys.executable, '-c', data['watch'], str(data["interval"]), json.dumps(data["region"])], stdin=subprocess.PIPE, stdout=subprocess.PIPE)
try:
    if online and data.get('waitForReader'):
        wait_for_start_page(reader_endpoint)
    print('READY', flush=True)
    forward_frames(watch)
    while watch.poll() is None:
        if select.select([sys.stdin], [], [], 1)[0]:
            line = sys.stdin.buffer.readline(32768)
            if not line:
                break
            command = json.loads(line)
            if "interval" in command:
                watch.stdin.write(line)
                watch.stdin.flush()
            elif command.get("id") and (online or command.get("history") in ("back", "forward", "reload", "scrollLeft", "scrollRight")):
                reader_reply(reader_endpoint, command["id"], command.get("open"), command.get("history"), command.get("location"))
finally:
    watch.terminate()
    watch.wait()

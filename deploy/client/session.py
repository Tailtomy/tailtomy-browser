"""Private stdin is connected to the Windows owner process for this session."""
import fcntl
import json
import os
from pathlib import Path
import select
import signal
import socket as ipc
import subprocess
import sys
import tempfile
import time
from http.client import HTTPConnection, HTTPException

base = Path.home() / ".local/share/remote-browser-trial"


def protected():
    conn = HTTPConnection("127.0.0.1", 18768, timeout=1)
    try:
        conn.request("GET", "/")
        response = conn.getresponse()
        return (response.status == 401 and
                response.getheader("WWW-Authenticate", "").lower().startswith("basic"))
    except (OSError, HTTPException):
        return False
    finally:
        conn.close()


def display_flag(cfg):
    return "--start-fullscreen" if cfg.get("BrowserMode") == "fullscreen" else "--kiosk"


def selkies_options(cfg):
    fps = cfg["FPS"]
    kbps = cfg["Mbps"] * 1000
    return [
        "--use-cpu=" + ("true" if cfg["Encoding"] == "cpu" else "false"),
        f"--framerate={fps}",
        f"--video-bitrate={kbps}", "--enable-resize=" + ("false" if cfg.get("FixedResolution") else "true") + "|locked",
        "--audio-enabled=" + ("true" if cfg["Audio"] else "false|locked"),
        "--audio-device-name=output.monitor",
    ]


def stage(code):
    print("BOOT " + code, flush=True)


def profile_busy(path):
    # An abandoned UNIX socket can still have a filesystem entry.
    with ipc.socket(ipc.AF_UNIX) as probe:
        probe.settimeout(.5)
        try:
            probe.connect(str(path))
        except (FileNotFoundError, ConnectionRefusedError):
            return False
        except OSError:
            return True
        return True


def run():
    stage("DISPLAY")
    if not os.geteuid() or not os.environ.get("XAUTHORITY"):
        sys.exit(1)
    stage("CONTROL")
    browser = ipc.socket(fileno=int(os.environ.pop("RBR_BROWSER_FD")))
    browser.set_inheritable(False)
    with (base / "lock").open("a") as lock, tempfile.TemporaryDirectory(dir=base) as tmp:
        stage("LOCK")
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        stage("INPUT")
        data = json.loads(sys.stdin.buffer.readline(32768))
        cfg = data.pop("settings")
        # Do not let Chrome forward the launch to an older, unisolated session.
        stage("PROFILE")
        if profile_busy(base / 'profile' / 'SingletonSocket'):
            sys.exit(1)
        stage("READER")
        reader_endpoint = setup_reader(base / 'profile', data['readerID'])
        trial = Path(tmp) / "trial.html"
        trial.write_text(data.pop("trial"), encoding="utf8")
        os.environ.pop("WAYLAND_DISPLAY", None)
        os.environ.update(GALLIUM_DRIVER="d3d12", XDG_RUNTIME_DIR=tmp)
        children = []

        def launch(*args, env=None):
            children.append(subprocess.Popen(args, env=env, stdin=subprocess.DEVNULL,
                                              stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL))

        def alive(delay):
            ready = select.select([sys.stdin, browser], [], [], delay)[0]
            if browser in ready:
                stage("CHROME")
                sys.exit(1)
            if sys.stdin in ready:
                line = sys.stdin.buffer.readline(32768)
                if not line:
                    sys.exit(0)
                command = json.loads(line)
                if "interval" in command:
                    watcher.stdin.write(line)
                    watcher.stdin.flush()
                elif command.get("id"):
                    reader_reply(reader_endpoint, command["id"], command.get("open"), command.get("history"), command.get("location"))
            for child in children:
                if child.poll() is not None:
                    stage({"openbox":"OPENBOX","pulseaudio":"AUDIO","selkies":"SELKIES"}[Path(child.args[0]).name])
                    sys.exit(1)

        try:
            if cfg["Audio"]:
                stage("AUDIO")
                socket = Path(tmp) / "native"
                os.environ.update(PULSE_SERVER=f"unix:{socket}", PULSE_SINK="output",
                                  PULSE_RUNTIME_PATH=tmp)
                launch("/usr/bin/pulseaudio", "-n", "--daemonize=no", "--use-pid-file=no",
                       "--exit-idle-time=-1", "--load=module-null-sink sink_name=output",
                       f"--load=module-native-protocol-unix socket={socket}")
                for _ in range(50):
                    alive(0.1)
                    if socket.is_socket():
                        break
                else:
                    sys.exit(1)
            stage("OPENBOX")
            subprocess.run([str(base / "venv/bin/selkies"), "resize", f"{cfg['Width']}x{cfg['Height']}"], timeout=8, check=True, stdout=subprocess.DEVNULL)
            launch("openbox")
            alive(1)
            args = ["--ozone-platform=x11", "--no-first-run",
                   f"--force-device-scale-factor={cfg['Scale'] / 100:.2f}",
                   f"--user-data-dir={base / 'profile'}", display_flag(cfg), trial.as_uri()]
            stage("CHROME")
            browser.sendall(json.dumps(dict(args=args, env=dict(os.environ))).encode()+b"\n")
            stage("SELKIES")
            launch(str(base / "venv/bin/selkies"), "--addr=127.0.0.1", "--port=18768",
                   "--wayland=false", "--enable-basic-auth=true",
                   "--enable-https=false", *selkies_options(cfg),
                   env=dict(os.environ, SELKIES_BASIC_AUTH_USER="rbr",
                            SELKIES_BASIC_AUTH_PASSWORD=data.pop("password")))
            for _ in range(60):
                alive(0.5)
                if protected():
                    break
            else:
                sys.exit(1)
            if data.get('waitForReader'):
                wait_for_start_page(reader_endpoint)
            print("READY", flush=True)
            watcher = subprocess.Popen([sys.executable, "-c", data.pop("watch"), str(data["interval"]), json.dumps(data["region"])], stdout=subprocess.PIPE,
                                       stdin=subprocess.PIPE, stderr=subprocess.DEVNULL)
            forward_frames(watcher)
            while True:
                alive(0.5)
        finally:
            try:
                browser.shutdown(ipc.SHUT_WR)
                browser.settimeout(6)
                browser.recv(1)
            except OSError:
                pass
            browser.close()
            if "watcher" in locals():
                watcher.terminate()
            for child in reversed(children):
                if child.poll() is None:
                    child.terminate()
                    try:
                        child.wait(timeout=4)
                    except subprocess.TimeoutExpired:
                        child.kill()
                        child.wait()


if __name__ == "__main__":
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(0))
    signal.signal(signal.SIGHUP, lambda *_: sys.exit(0))
    run()

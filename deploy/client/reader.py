"""Shared by WSL and Linux. Local IPC only; never log URLs."""
import json
import os
from pathlib import Path
import socket
import sys
import threading

NATIVE = r'''#!/usr/bin/env python3
import json, os, select, socket, struct, sys
from pathlib import Path
os.umask(0o077)
endpoint = Path(__file__).parent / 'rbr-tabs.sock'
with socket.socket(socket.AF_UNIX) as server:
    endpoint.unlink(missing_ok=True)
    server.bind(str(endpoint))
    server.listen(1)
    while True:
        ready, _, _ = select.select([server, sys.stdin.buffer], [], [])
        if sys.stdin.buffer in ready:
            break
        with server.accept()[0] as client:
            if struct.unpack('3i', client.getsockopt(socket.SOL_SOCKET, socket.SO_PEERCRED, 12))[1] != os.getuid():
                continue
            client.settimeout(3)
            try:
                with client.makefile('rb') as request:
                    msg = request.read(32769)
            except OSError:
                continue
            if not msg or len(msg) > 32768:
                continue
            sys.stdout.buffer.write(struct.pack('=I', len(msg)) + msg)
            sys.stdout.buffer.flush()
            if not select.select([sys.stdin.buffer], [], [], 3)[0]:
                break
            size = sys.stdin.buffer.read(4)
            if len(size) != 4 or struct.unpack('=I', size)[0] > 32768:
                break
            reply = sys.stdin.buffer.read(struct.unpack('=I', size)[0])
            try:
                client.sendall(reply)
            except OSError:
                pass
'''

def setup_reader(profile, extension_id):
    directory = profile / 'NativeMessagingHosts'
    directory.mkdir(mode=0o700, parents=True, exist_ok=True)
    host = directory / 'rbr-tabs'
    manifest = dict(name='jp.remote_browser.tabs', description='Tailtomy Browser bookmark',
                    path=str(host), type='stdio', allowed_origins=['chrome-extension://' + extension_id + '/'])
    for dest, text, mode in [(host, NATIVE, 0o700),
                             (directory / 'jp.remote_browser.tabs.json', json.dumps(manifest), 0o600)]:
        tmp = dest.with_suffix('.new')
        tmp.unlink(missing_ok=True)
        with tmp.open('x') as file:
            file.write(text)
        tmp.chmod(mode)
        tmp.replace(dest)
    return str(directory / 'rbr-tabs.sock')


def wait_for_start_page(endpoint):
    # A socket file can survive an unclean shutdown. Wait for a live listener.
    import time
    for _ in range(40):
        try:
            with socket.socket(socket.AF_UNIX) as probe:
                probe.settimeout(.2)
                probe.connect(endpoint)
                return
        except OSError:
            time.sleep(.2)


def horizontal_wheel(direction):
    """One manual notch at the pointer in the dedicated X11 display."""
    import ctypes as c
    button = {"scrollLeft": 6, "scrollRight": 7}[direction]
    x = c.CDLL("libX11.so.6")
    xt = c.CDLL("libXtst.so.6")
    x.XOpenDisplay.argtypes = [c.c_char_p]
    x.XOpenDisplay.restype = c.c_void_p
    x.XCloseDisplay.argtypes = [c.c_void_p]
    xt.XTestFakeButtonEvent.argtypes = [c.c_void_p, c.c_uint, c.c_int, c.c_ulong]
    display = x.XOpenDisplay(None)
    if not display:
        return False
    try:
        pressed = xt.XTestFakeButtonEvent(display, button, 1, 0)
        released = xt.XTestFakeButtonEvent(display, button, 0, 0)
        return bool(pressed and released)
    finally:
        x.XCloseDisplay(display)


def reader_reply(endpoint, request_id, target=None, history=None, location=None):
    url, opened = None, False
    try:
        if history in ("scrollLeft", "scrollRight") and target is None and location is None:
            opened = horizontal_wheel(history)
        else:
            with socket.socket(socket.AF_UNIX) as conn:
                conn.settimeout(3)
                conn.connect(endpoint)
                command = 'current' if target is None else {'open': target}
                if location == 'display':
                    command = 'location'
                if history is not None:
                    if history not in ('back', 'forward', 'reload') or target is not None:
                        raise ValueError('invalid navigation')
                    command = history
                conn.sendall(json.dumps(command).encode())
                conn.shutdown(socket.SHUT_WR)
                with conn.makefile('rb') as stream:
                    value = json.loads(stream.read(32769))
                    opened = (target is not None or history is not None) and value is True
                    if command in ("current", "location") and isinstance(value, str):
                        url = value
    except (OSError, ValueError):
        pass
    with stdout_lock:
        print('TAB ' + json.dumps(dict(id=request_id, url=url, opened=opened)), flush=True)


stdout_lock = threading.Lock()


def forward_frames(watcher):
    # Keep large preview frames and small IPC responses on separate complete lines.
    def copy():
        for frame in watcher.stdout:
            with stdout_lock:
                sys.stdout.buffer.write(frame)
                sys.stdout.buffer.flush()
    threading.Thread(target=copy, daemon=True).start()

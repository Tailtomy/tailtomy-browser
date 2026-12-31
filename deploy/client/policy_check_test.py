"""Read the pinned Selkies server's initial settings inside an offline test container."""
import json
import socket

with socket.create_connection(('127.0.0.1', 3000), 4) as conn:
    conn.sendall(b'GET /api/websockets HTTP/1.1\r\nHost: 127.0.0.1:3000\r\n'
                 b'Origin: http://127.0.0.1:3000\r\nConnection: Upgrade\r\n'
                 b'Upgrade: websocket\r\nSec-WebSocket-Version: 13\r\n'
                 b'Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n\r\n')
    with conn.makefile('rb') as stream:
        if stream.readline().split()[1] != b'101':
            raise RuntimeError('no upgrade')
        while stream.readline().strip():
            pass
        for _ in range(12):
            opcode, size = stream.read(2)
            if size >= 128:
                raise RuntimeError('masked server frame')
            if size >= 126:
                size = int.from_bytes(stream.read(2 if size == 126 else 8), 'big')
            if size > 512 * 1024:
                raise RuntimeError('oversized frame')
            payload = stream.read(size)
            if opcode == 0x81 and payload.startswith(b'{') and 'settings' in json.loads(payload):
                settings = json.loads(payload)['settings']
                break
        else:
            raise RuntimeError('no settings frame')

for key in ('command_enabled', 'enable_shared', 'gamepad_enabled', 'microphone_enabled',
            'printing_enabled', 'webcam_enabled'):
    if settings[key]['value'] is not False or settings[key]['locked'] is not True:
        raise RuntimeError(key)
if settings['enable_clipboard']['value'] != 'false':
    raise RuntimeError('clipboard')
if settings['file_transfers']['allowed'] != [] or settings['file_transfers']['value'] != []:
    raise RuntimeError('file transfers')
if len(settings["encoder"]["allowed"]) < 2 or settings["encoder"]["value"] not in settings["encoder"]["allowed"]:
    raise RuntimeError("restricted encoder menu")
print('disabled')

"""One internal HTTP/WebSocket connection through docker exec. No published port."""
import os
import select
import socket
with socket.create_connection(('127.0.0.1', 3000), timeout=3) as local:
    local.settimeout(None)
    while True:
        ready = select.select([0,local], [], [])[0]
        if 0 in ready:
            data = os.read(0, 65536)
            if not data:
                break
            local.sendall(data)
        if local in ready:
            data = local.recv(65536)
            if not data:
                break
            while data:
                data = data[os.write(1, data):]

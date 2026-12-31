import base64
import ctypes as c
import json
import os
from pathlib import Path
import time
import select
import sys
import struct
import zlib


x=c.CDLL('libX11.so.6')
class Image(c.Structure):
    _fields_=[(n,c.c_int) for n in ('width','height','xoffset','format')]+[('data',c.c_void_p)]+[(n,c.c_int) for n in ('byte_order','bitmap_unit','bitmap_bit_order','bitmap_pad','depth','bytes_per_line','bits_per_pixel')]

def api(name,args,ret):
    f=getattr(x,name)
    f.argtypes,f.restype=args,ret
    return f

void=c.c_void_p
d=api('XOpenDisplay',[c.c_char_p],void)(None)
assert d
root=api('XDefaultRootWindow',[void],c.c_ulong)(d)
geometry = api("XGetGeometry", [
    void, c.c_ulong, c.POINTER(c.c_ulong), c.POINTER(c.c_int), c.POINTER(c.c_int),
    c.POINTER(c.c_uint), c.POINTER(c.c_uint), c.POINTER(c.c_uint), c.POINTER(c.c_uint),
], c.c_int)
get=api('XGetImage',[void,c.c_ulong,c.c_int,c.c_int,c.c_uint,c.c_uint,c.c_ulong,c.c_int],c.POINTER(Image))
grab=api('XGrabServer',[void],c.c_int)
ungrab=api('XUngrabServer',[void],c.c_int)
flush=api('XFlush',[void],c.c_int)
free=api('XDestroyImage',[c.POINTER(Image)],c.c_int)

def preview_png(raw, width, height, stride, bytes_per_pixel):
    step = max(1, (max(width, height) + 479) // 480)
    thumb_width = (width + step - 1) // step
    thumb_height = (height + step - 1) // step
    pixel_step = step * bytes_per_pixel
    rows = []
    for y in range(0, height, step):
        offset = y * stride
        end = offset + width * bytes_per_pixel
        row = bytearray(1 + thumb_width * 3)
        row[1::3] = raw[offset + 2:end:pixel_step]
        row[2::3] = raw[offset + 1:end:pixel_step]
        row[3::3] = raw[offset:end:pixel_step]
        rows.append(row)

    def chunk(kind, data):
        return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data))

    header = struct.pack(">IIBBBBB", thumb_width, thumb_height, 8, 2, 0, 0, 0)
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", header) + chunk(
        b"IDAT", zlib.compress(b"".join(rows), level=1)
    ) + chunk(b"IEND", b"")


def grid_samples(raw, width, height, stride, bpp):
    # 128×128点の輝度を2×2ずつ平均し、8×8区画の順に並べる。
    xs = [(2*i + 1) * width // 256 * bpp for i in range(128)]
    ys = [(2*i + 1) * height // 256 * stride for i in range(128)]

    def gray(offset):
        return (29*raw[offset] + 150*raw[offset+1] + 77*raw[offset+2]) >> 8

    reduced = [
        sum(gray(y+x) for y in ys[j:j+2] for x in xs[i:i+2]) // 4
        for j in range(0, 128, 2) for i in range(0, 128, 2)
    ]
    return bytes(
        reduced[(j+y)*64 + i+x]
        for j in range(0, 64, 8) for i in range(0, 64, 8)
        for y in range(8) for x in range(8)
    )


def read(area):
    root_return = c.c_ulong()
    x_position, y_position = c.c_int(), c.c_int()
    width, height, border, depth = (c.c_uint() for _ in range(4))
    # Keep a concurrent RandR resize from invalidating the image bounds.
    grab(d)
    try:
        if not geometry(d, root, c.byref(root_return), c.byref(x_position), c.byref(y_position),
                        c.byref(width), c.byref(height), c.byref(border), c.byref(depth)):
            raise RuntimeError("X11画面サイズを取得できませんでした")
        w, h = width.value, height.value
        x0, y0 = w * area["left"] // 100, h * area["top"] // 100
        width = (w * area["right"] + 99) // 100 - x0
        height = (h * area["bottom"] + 99) // 100 - y0
        p=get(d,root,x0,y0,width,height,c.c_ulong(-1).value,2)
    finally:
        ungrab(d)
        flush(d)
    if not p:
        raise RuntimeError('X11から画像を取得できませんでした')
    try:
        a=p.contents
        bpp=a.bits_per_pixel//8
        raw=c.string_at(a.data,a.bytes_per_line*height)
        points = grid_samples(raw, width, height, a.bytes_per_line, bpp)
        preview = preview_png(raw, width, height, a.bytes_per_line, bpp)
        return (w, h), points, preview
    finally:
        free(p)

interval, area = int(sys.argv[1]), json.loads(sys.argv[2])
parent_pid = os.getppid()
while os.getppid() == parent_pid:
    start = time.monotonic()
    size, points, preview = read(area)
    print(json.dumps({
        "png": base64.b64encode(preview).decode("ascii"),
        "interval": interval, "region": area,
        "capturedAt": int(time.time() * 1000),
        "size": size,
        "points": base64.b64encode(points).decode("ascii"),
    }), flush=True)
    if select.select([sys.stdin], [], [], max(0, interval - (time.monotonic() - start)))[0]:
        line = sys.stdin.buffer.readline(256)
        if not line:
            break
        cfg = json.loads(line)
        interval, area = cfg["interval"], cfg["region"]

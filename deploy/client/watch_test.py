"""実画面を開かず、X11に要求する高さとプレビュー・判定範囲を検証する。"""
import ast
import ctypes as c
import struct
import unittest
import zlib
from pathlib import Path
from types import SimpleNamespace


class CaptureTest(unittest.TestCase):
    def test_upper_half(self):
        tree = ast.parse(Path(__file__).with_name("watch.py").read_text())
        tree.body = [node for node in tree.body if isinstance(node, ast.FunctionDef)]
        space = dict(c=c, struct=struct, zlib=zlib, d=None, root=None)
        exec(compile(tree, "watch.py", "exec"), space)

        def geometry(_, root, result, x, y, w, h, border, depth):
            w._obj.value, h._obj.value = 320, 640
            return True

        buf = c.create_string_buffer(bytes([80]) * (320 * 320 * 4) + bytes([200]) * (320 * 320 * 4))

        expected = (0, 0, 320, 320)
        def get(_, root, x, y, w, h, mask, fmt):
            self.assertEqual((x, y, w, h), expected)
            image = SimpleNamespace(bits_per_pixel=32, bytes_per_line=1280, data=c.addressof(buf))
            return SimpleNamespace(contents=image)

        events = []
        space.update(geometry=geometry, get=get, free=lambda image: None,
                     grab=lambda _: events.append("grab"), ungrab=lambda _: events.append("release"),
                     flush=lambda _: events.append("flush"))
        size, points, preview = space["read"](dict(left=0, top=0, right=100, bottom=50))
        self.assertEqual(size, (320, 640))
        self.assertEqual(events, ["grab", "release", "flush"])
        self.assertEqual(points, bytes([80]) * 4096)
        self.assertEqual(struct.unpack(">II", preview[16:24]), (320, 320))
        expected = (0, 0, 320, 640)
        _, points, preview = space["read"](dict(left=0, top=0, right=100, bottom=100))
        self.assertEqual(points, bytes([80])*2048 + bytes([200])*2048)
        self.assertEqual(struct.unpack(">II", preview[16:24]), (160, 320))
        expected = (80, 320, 160, 320)
        _, _, preview = space["read"](dict(left=25, top=50, right=75, bottom=100))
        self.assertEqual(struct.unpack(">II", preview[16:24]), (160, 320))


if __name__ == "__main__":
    unittest.main()

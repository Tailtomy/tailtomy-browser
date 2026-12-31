import socket
import tempfile
import unittest
from pathlib import Path
from session import display_flag, profile_busy, selkies_options


class ProfileTest(unittest.TestCase):
    def test_automatic_encoder(self):
        for codec in ("auto", "h264enc"):
            options = selkies_options(dict(FPS=60, Mbps=8, Codec=codec, Encoding="auto", Audio=True))
            self.assertFalse(any(arg.startswith("--encoder=") for arg in options))
            self.assertIn("--use-cpu=false", options)
            self.assertIn("--framerate=60", options)

    def test_fixed_display(self):
        options = selkies_options(dict(FPS=30, Mbps=3, Codec="h264", Encoding="cpu", Audio=False))
        self.assertIn("--enable-resize=true|locked", options)
        self.assertIn("--audio-enabled=false|locked", options)
        self.assertIn("--audio-enabled=true", selkies_options(dict(FPS=30, Mbps=3, Codec="h264", Encoding="cpu", Audio=True)))
        fixed = selkies_options(dict(FPS=30, Mbps=3, Codec="h264", Encoding="cpu", Audio=False, FixedResolution=True))
        self.assertIn("--enable-resize=false|locked", fixed)

    def test_display_mode(self):
        self.assertEqual(display_flag({}), "--kiosk")
        self.assertEqual(display_flag({"BrowserMode": "kiosk"}), "--kiosk")
        self.assertEqual(display_flag({"BrowserMode": "fullscreen"}), "--start-fullscreen")

    def test_socket_lifecycle(self):
        with tempfile.TemporaryDirectory() as directory:
            target = Path(directory) / "socket"
            link = Path(directory) / "SingletonSocket"
            link.symlink_to(target)
            self.assertFalse(profile_busy(link))
            with socket.socket(socket.AF_UNIX) as server:
                server.bind(str(target))
                server.listen()
                self.assertTrue(profile_busy(link))
            self.assertTrue(link.is_socket())
            self.assertFalse(profile_busy(link))
            self.assertTrue(link.is_symlink())



class WindowsIsolationTest(unittest.TestCase):
    def test_custom_drive_paths(self):
        from windows_files import windows_mounts
        table = r"""10 1 0:1 / / rw - ext4 /dev/sda rw
11 10 0:2 / /mnt/c rw - 9p C:\134 rw,aname=drvfs
12 10 0:2 /Users /custom\040dir rw - 9p drvfs rw,aname=drvfs
13 10 0:3 / /drives/z rw - drvfs Z: rw
14 10 0:4 / /usr/lib/wsl/drivers ro - 9p drivers ro,aname=drivers
15 10 0:5 / /other rw - fuse.drvfs share rw"""
        self.assertEqual(list(windows_mounts(table)), ['/mnt/c', '/custom dir', '/drives/z', '/other'])

    def test_no_mount_without_namespace(self):
        from windows_files import isolate_files
        from unittest.mock import patch
        with patch('os.getpid', return_value=10), patch('subprocess.run') as run:
            with self.assertRaises(RuntimeError):
                isolate_files(None)
            run.assert_not_called()

    def test_groups(self):
        from windows_files import graphics_groups
        from types import SimpleNamespace as Entry
        from unittest.mock import patch
        groups = [Entry(gr_gid=n, gr_name=k) for n, k in enumerate(('root','docker','sudo','render','video'))]
        with patch('grp.getgrall', return_value=groups), patch('os.getgrouplist', return_value=[0,1,2,3]):
            self.assertEqual(graphics_groups(Entry(pw_name='test', pw_gid=1000)), [3])


if __name__ == "__main__":
    unittest.main()

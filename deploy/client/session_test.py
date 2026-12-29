import socket
import tempfile
import unittest
from pathlib import Path
from session import display_flag, profile_busy


class ProfileTest(unittest.TestCase):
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


if __name__ == "__main__":
    unittest.main()

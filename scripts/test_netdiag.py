"""Each network layer must be blamed for its own failure."""
import pathlib
import socket
import subprocess
import sys
import threading
import unittest
from http.server import BaseHTTPRequestHandler, HTTPServer

SCRIPT = pathlib.Path(__file__).with_name("netdiag.py")


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(502 if self.path == "/bad" else 200)
        self.end_headers()

    def log_message(self, *args):
        pass


class NetdiagTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.server = HTTPServer(("127.0.0.1", 0), Handler)
        cls.address = f"127.0.0.1:{cls.server.server_port}"
        threading.Thread(target=cls.server.serve_forever, daemon=True).start()

    @classmethod
    def tearDownClass(cls):
        cls.server.shutdown()
        cls.server.server_close()

    def check(self, url, code, text):
        run = subprocess.run([sys.executable, SCRIPT, url, "--timeout", "2"], capture_output=True, text=True)
        self.assertEqual(run.returncode, code, run.stdout + run.stderr)
        self.assertIn(text, run.stdout + run.stderr)

    def test_all_layers_work(self):
        self.check(f"http://{self.address}/", 0, "200 OK")

    def test_dns(self):
        self.check("http://does-not-exist.invalid/", 1, "FAIL  DNS")

    def test_tcp(self):
        with socket.socket() as s:
            s.bind(("127.0.0.1", 0))
            port = s.getsockname()[1]
        self.check(f"http://127.0.0.1:{port}/", 2, "refused")

    def test_tls(self):
        self.check(f"https://{self.address}/", 3, "FAIL  TLS")

    def test_http(self):
        self.check(f"http://{self.address}/bad", 4, "502")

    def test_usage(self):
        self.check("example.com", 64, "must start with")


if __name__ == "__main__":
    unittest.main()

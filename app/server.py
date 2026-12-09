"""Tiny stdlib HTTP server used to test Loom end to end."""
import json
import time
from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler, HTTPServer
from urllib.parse import parse_qs, urlsplit

_START = time.monotonic()


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        url = urlsplit(self.path)
        if url.path == "/echo":
            msg = parse_qs(url.query).get("msg", [""])[0]
            self._send_text(200, msg)
        elif url.path == "/time":
            self._send_text(200, datetime.now(timezone.utc).isoformat())
        elif url.path == "/uptime":
            self._send_text(200, str(int(time.monotonic() - _START)))
        elif url.path == "/ping":
            self._send_text(200, "pong")
        elif url.path == "/double":
            try:
                n = int(parse_qs(url.query)["n"][0])
            except (KeyError, ValueError):
                self._send_text(400, "n must be an integer")
            else:
                self._send_text(200, str(2 * n))
        elif self.path == "/":
            self._send(200, {"hello": "loom"})
        elif self.path == "/health":
            self._send(200, {"status": "ok"})
        elif self.path == "/version":
            self._send(200, {"version": "0.1.0"})
        else:
            self._send(404, {"error": "not found"})

    def _send(self, status, body):
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def _send_text(self, status, text):
        data = text.encode()
        self.send_response(status)
        self.send_header("Content-Type", "text/plain; charset=utf-8")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def log_message(self, *args):
        pass


def make_server(port=0):
    return HTTPServer(("127.0.0.1", port), Handler)


if __name__ == "__main__":
    make_server(8000).serve_forever()

"""Tiny stdlib HTTP server used to test Loom end to end."""
import json
from http.server import BaseHTTPRequestHandler, HTTPServer


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/":
            self._send(200, {"hello": "loom"})
        elif self.path == "/health":
            self._send(200, {"status": "ok"})
        elif self.path == "/ping":
            self._send(200, {"pong": False})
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

    def log_message(self, *args):
        pass


def make_server(port=0):
    return HTTPServer(("127.0.0.1", port), Handler)


if __name__ == "__main__":
    make_server(8000).serve_forever()

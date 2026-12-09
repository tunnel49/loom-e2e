import json
import threading
import urllib.request

from app.server import make_server


def test_root():
    server = make_server()
    threading.Thread(target=server.serve_forever, daemon=True).start()
    try:
        port = server.server_address[1]
        with urllib.request.urlopen(f"http://127.0.0.1:{port}/") as resp:
            assert resp.status == 200
            assert json.load(resp) == {"hello": "loom"}
    finally:
        server.shutdown()


def test_health():
    server = make_server()
    threading.Thread(target=server.serve_forever, daemon=True).start()
    try:
        port = server.server_address[1]
        with urllib.request.urlopen(f"http://127.0.0.1:{port}/health") as resp:
            assert resp.status == 200
            assert json.load(resp) == {"status": "ok"}
    finally:
        server.shutdown()


def test_version():
    server = make_server()
    threading.Thread(target=server.serve_forever, daemon=True).start()
    try:
        port = server.server_address[1]
        with urllib.request.urlopen(f"http://127.0.0.1:{port}/version") as resp:
            assert resp.status == 200
            assert json.load(resp) == {"version": "0.1.0"}
    finally:
        server.shutdown()


def test_ping():
    server = make_server()
    threading.Thread(target=server.serve_forever, daemon=True).start()
    try:
        port = server.server_address[1]
        with urllib.request.urlopen(f"http://127.0.0.1:{port}/ping") as resp:
            assert resp.status == 200
            assert json.load(resp) == {"pong": True}
    finally:
        server.shutdown()

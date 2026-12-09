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


def _get_text(path):
    server = make_server()
    threading.Thread(target=server.serve_forever, daemon=True).start()
    try:
        port = server.server_address[1]
        with urllib.request.urlopen(f"http://127.0.0.1:{port}{path}") as resp:
            return resp.status, resp.headers["Content-Type"], resp.read().decode()
    finally:
        server.shutdown()


def test_echo():
    status, ctype, body = _get_text("/echo?msg=hello%20world")
    assert status == 200
    assert ctype.startswith("text/plain")
    assert body == "hello world"


def test_echo_missing_msg():
    status, ctype, body = _get_text("/echo")
    assert status == 200
    assert ctype.startswith("text/plain")
    assert body == ""


def test_time():
    from datetime import datetime, timedelta, timezone

    status, ctype, body = _get_text("/time")
    assert status == 200
    assert ctype.startswith("text/plain")
    parsed = datetime.fromisoformat(body)
    assert parsed.utcoffset() == timedelta(0)
    assert abs(datetime.now(timezone.utc) - parsed) < timedelta(seconds=10)


def test_uptime():
    status, ctype, body = _get_text("/uptime")
    assert status == 200
    assert ctype.startswith("text/plain")
    assert body.isdigit()
    assert 0 <= int(body) < 10


def test_ping():
    status, ctype, body = _get_text("/ping")
    assert status == 200
    assert ctype.startswith("text/plain")
    assert body == "pong"


def test_double():
    status, ctype, body = _get_text("/double?n=21")
    assert status == 200
    assert ctype.startswith("text/plain")
    assert body == "42"


def test_double_negative():
    assert _get_text("/double?n=-3")[2] == "-6"


def test_double_invalid():
    import urllib.error

    for path in ("/double", "/double?n=abc", "/double?n=1.5", "/double?n="):
        try:
            _get_text(path)
        except urllib.error.HTTPError as e:
            assert e.code == 400
        else:
            raise AssertionError(f"{path} should return 400")

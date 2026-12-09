"""Serve the local Web client using WEB_PORT from the environment or .env."""

import os
import re
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
DEFAULT_PORT = 8781


def web_port():
    value = os.environ.get("WEB_PORT")
    if value is None:
        try:
            lines = (ROOT / ".env").read_text(encoding="utf-8-sig").splitlines()
        except FileNotFoundError:
            return DEFAULT_PORT
        for line in lines:
            assignment = re.match(r"^\s*(?:export\s+)?WEB_PORT\s*=\s*(.*)$", line)
            if assignment:
                value = assignment[1].partition("#")[0].strip()
        if value is None:
            return DEFAULT_PORT

    match = re.fullmatch(r"""(["']?)([0-9]{1,5})\1""", value.strip())
    if not match or not 1 <= int(match[2]) <= 65535:
        raise ValueError("WEB_PORT 必须是 1 到 65535 之间的整数")
    return int(match[2])


def main():
    port = web_port()
    handler = partial(SimpleHTTPRequestHandler, directory=str(ROOT / "web"))
    try:
        server = ThreadingHTTPServer(("127.0.0.1", port), handler)
    except OSError as exc:
        raise SystemExit(f"无法监听 127.0.0.1:{port}，请检查 WEB_PORT：{exc}") from exc

    with server:
        print(f"简旅 Web: http://127.0.0.1:{port}/", flush=True)
        server.serve_forever()


if __name__ == "__main__":
    try:
        main()
    except ValueError as exc:
        raise SystemExit(str(exc)) from exc
    except KeyboardInterrupt:
        pass

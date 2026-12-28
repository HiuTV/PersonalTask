"""Loopback-only browser lab. No database or external services."""
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import parse_qs, urlsplit
import json
import time

ROOT = Path(__file__).resolve().parent


class Lab(BaseHTTPRequestHandler):
    def do_GET(self):
        url = urlsplit(self.path)
        if url.path == "/search":
            term = parse_qs(url.query).get("q", [""])[0]
            if term not in ("Router", "Router WAN"):
                self.send_error(400)
                return
            time.sleep(2 if term == "Router" else 0.2)
            body = json.dumps({"term": term}).encode()
            mime = "application/json"
        elif url.path in ("/", "/app.js"):
            body = (ROOT / ("index.html" if url.path == "/" else "app.js")).read_bytes()
            mime = "text/html" if url.path == "/" else "text/javascript"
        else:
            self.send_error(404)
            return
        try:
            self.send_response(200)
            self.send_header("Content-Type", mime + "; charset=utf-8")
            self.send_header("Cache-Control", "no-store")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)
        except (BrokenPipeError, ConnectionResetError):
            pass  # The browser may have cancelled an obsolete request.


if __name__ == "__main__":
    with ThreadingHTTPServer(("127.0.0.1", 8053), Lab) as server:
        print("http://127.0.0.1:8053", flush=True)
        server.serve_forever()

"""Local storage and conditional GET demo. The cookie has no authority."""
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import urlsplit
import json

ROOT = Path(__file__).resolve().parent
COOKIE = 'pt56_demo=on'
ATTRS = 'Path=/demo/; HttpOnly; SameSite=Lax'


class Lab(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"
    def reply(self, code, data=None, cookie=None, etag=None):
        self.send_response(code)
        self.send_header('Cache-Control', 'private, max-age=0, must-revalidate' if etag else 'no-store')
        if cookie:
            self.send_header('Set-Cookie', cookie)
        if etag:
            self.send_header('ETag', etag)
        if data is not None:
            if isinstance(data, bytes):
                self.send_header('Content-Type', 'text/html; charset=utf-8')
            else:
                data = json.dumps(data).encode()
                self.send_header('Content-Type', 'application/json')
            self.send_header('Content-Length', str(len(data)))
        self.end_headers()
        if data is not None:
            self.wfile.write(data)

    def do_GET(self):
        path = urlsplit(self.path).path
        if path == '/demo/':
            self.reply(200, (ROOT / 'index.html').read_bytes())
        elif path in ('/demo/state', '/outside'):
            self.reply(200, {'present': COOKIE in self.headers.get('Cookie', '').split('; ')})
        elif path == '/demo/version':
            version = self.server.version_number
            tag = f'"v{version}"'
            match = self.headers.get('If-None-Match')
            self.log_message('If-None-Match=%r current=%s', match, tag)
            if match == tag:
                self.reply(304, etag=tag)
            else:
                self.reply(200, {'version': version}, etag=tag)
        else:
            self.send_error(404)

    def do_POST(self):
        if self.headers.get('Origin') != f'http://127.0.0.1:{self.server.server_port}':
            self.send_error(403)
        elif self.path == '/demo/start':
            self.reply(204, cookie=f'{COOKIE}; Max-Age=600; {ATTRS}')
        elif self.path == '/demo/end':
            self.reply(204, cookie=f'pt56_demo=; Max-Age=0; {ATTRS}')
        elif self.path == '/demo/change':
            self.server.version_number += 1
            self.reply(204)
        else:
            self.send_error(404)


if __name__ == '__main__':
    with ThreadingHTTPServer(('127.0.0.1', 8056), Lab) as server:
        server.version_number = 1
        print('http://127.0.0.1:8056/demo/', flush=True)
        server.serve_forever()

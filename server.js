const http = require('node:http');

const server = http.createServer((req, res) => {
  const path = new URL(req.url, 'http://localhost:3000').pathname;
  console.log(req.method, path);

  if (path === '/') {
    res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
    return res.end('<h1>Task Manager</h1><a href="/api/health">Check backend</a>');
  }

  if (path === '/api/health') {
    res.writeHead(200, { 'Content-Type': 'application/json' });
    return res.end(JSON.stringify({ status: 'OK', message: 'Backend is running' }));
  }

  res.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' });
  res.end('Not Found');
});

server.listen(3000, '127.0.0.1', () => {
  console.log('Server running at http://127.0.0.1:3000');
});

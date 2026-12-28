"""Exercise two real API processes against an isolated PostgreSQL cluster."""
from collections import Counter
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from tempfile import TemporaryDirectory
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen
import json
import os
import socket
import subprocess as sp
import time

ROOT = Path(__file__).resolve().parents[1]
BIN = Path(sp.check_output(["pg_config", "--bindir"], text=True).strip())


def request(port, method="GET", path="", body=None, expected=200):
    data = None if body is None else json.dumps(body).encode()
    req = Request(f"http://127.0.0.1:{port}/api/tasks{path}", data, method=method,
                  headers={"Content-Type": "application/json", "X-User-ID": "bob"})
    try:
        response = urlopen(req, timeout=5)
    except HTTPError as error:
        response = error
    with response:
        raw = response.read()
        value = json.loads(raw) if raw else None
        if expected is None:
            return response.status
        assert response.status == expected, (method, path, response.status, value)
        if expected >= 400:
            assert value["error"]["request_id"] == response.headers["X-Request-ID"]
        return value


def summary(port):
    with urlopen(f"http://127.0.0.1:{port}/api/dashboard/summary", timeout=5) as response:
        assert response.headers["Cache-Control"] == "no-store"
        return json.load(response)


def test(directory):
    db = directory / "data"
    api = directory / "api"
    dsn = f"host={directory} dbname=postgres"
    processes = []
    sp.run(["go", "build", "-o", api, "./cmd/api"], cwd=ROOT, check=True)
    sp.run([BIN / "initdb", "-D", db, "-A", "peer", "--no-sync", "--encoding=UTF8",
            "--locale=C.UTF-8"], check=True, stdout=sp.DEVNULL)

    def control(action):
        cmd = [BIN / "pg_ctl", "-D", db, "-w", action]
        if action == "start":
            cmd += ["-l", directory / "pg.log", "-o", f"-k {directory} -h ''"]
        sp.run(cmd, check=True, stdout=sp.DEVNULL)

    def sql(*args):
        return sp.check_output([BIN / "psql", "-XAtq", "-v", "ON_ERROR_STOP=1",
                                "-d", dsn, *args], cwd=ROOT, text=True).strip()

    def launch():
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", 0))
            port = sock.getsockname()[1]
        proc = sp.Popen([api], env=dict(os.environ, PORT=str(port), DATABASE_URL=dsn,
                        DB_MAX_CONNS="4", DB_TIMEOUT="2s"), stdout=sp.DEVNULL)
        processes.append(proc)
        for _ in range(100):
            if proc.poll() is not None:
                raise RuntimeError("API stopped")
            try:
                request(port)
                return port
            except URLError:
                time.sleep(.03)
        raise RuntimeError("API did not start")

    control("start")
    try:
        for _ in range(2):
            sql("-f", "migrations/001_tasks.sql")
        assert sql("-c", "SELECT version FROM task.schema_migrations") == "1"
        a = launch()
        with urlopen(f"http://127.0.0.1:{a}/", timeout=5) as home:
            assert home.headers["Cache-Control"] == "no-cache" and b"Taskflow" in home.read()
        parent = request(a, "POST", "", dict(title="Điện WAN", tags=[" WAN ", "WAN"],
                         due_at="2026-01-01T07:00:00+07:00", status="done"), 201)
        assert parent["due_at"] == "2026-01-01T00:00:00Z"
        processes[-1].terminate()
        processes[-1].wait()
        a, b = launch(), launch()
        assert request(a, path="/1") == request(b, path="/1") == parent
        assert request(a, "PATCH", "/1", dict(due_at="2026-01-01T07:00:00+07:00")) == parent
        print("PASS migration twice, restart and cross-instance read")
        sql("-c", """INSERT INTO task.tasks (owner_id,title,description,status,priority,tags,created_at,updated_at)
            VALUES ('bob','private','','todo','low','{}',now(),now())""")
        assert request(a)["total"] == 1
        assert summary(b) == dict(total=1, done=1, in_progress=0, todo=0)
        request(a, path="/2", expected=404)
        request(a, "PATCH", "/2", {"title": "blocked"}, 404)
        request(a, "POST", "", dict(title="bad", parent_id=2), 400)
        assert request(a, path="?tag=wan&q=%C4%90I%E1%BB%86N")["tasks"] == [parent]
        assert request(a, path="?page=9223372036854775807")["tasks"] == []
        assert request(a, path="?q=%25")["total"] == 0
        print("PASS owner boundary, tags, Unicode, literal search and huge offset")
        # Reject the child after the service has already reopened its parent.
        sql("-c", "ALTER TABLE task.tasks ADD CONSTRAINT reject_test CHECK (title <> 'rollback-test')")
        request(b, "POST", "", dict(title="rollback-test", parent_id=1), 500)
        assert request(a, path="/1") == parent and request(a)["total"] == 1
        print("PASS rollback after forced SQL failure")
        child = request(b, "POST", "", dict(title="child", parent_id=1, priority="high"), 201)
        assert summary(a) == dict(total=2, done=0, in_progress=1, todo=1)
        path = "/" + str(child["id"])
        assert request(a, path="/1")["status"] == "in_progress"
        assert request(a, path="?limit=1&sort=-priority")["tasks"] == [child]
        assert request(a, path="?page=2&limit=1&sort=-priority")["tasks"][0]["id"] == 1
        request(a, "POST", "", dict(title="depth", parent_id=child["id"]), 400)
        request(a, "PATCH", "/1", dict(status="done"), 409)
        request(a, "DELETE", "/1", expected=409)
        request(a, "PATCH", path, dict(status="done", tags=[]))
        request(b, "PATCH", "/1", dict(status="done"))
        request(a, "DELETE", path, expected=204)
        request(b, "DELETE", "/1", expected=204)
        assert request(a, path="?trash=true")["total"] == 2
        assert summary(b) == dict(total=0, done=0, in_progress=0, todo=0)
        print("PASS embedded UI, cache policy, owner and trash scoped summary")
        request(b, "POST", path + "/restore", expected=409)
        request(a, "POST", "/1/restore")
        request(b, "POST", path + "/restore")
        assert request(a)["total"] == 2
        print("PASS CRUD, pagination, parent rules, trash and restore")
        counts = Counter()
        with ThreadPoolExecutor(2) as workers:
            for i in range(50):
                root = request(a, "POST", "", dict(title="root"), 201)["id"]
                def remove():
                    return request(a, "DELETE", f"/{root}", expected=None)
                def create():
                    return request(b, "POST", "", dict(title="child", parent_id=root), None)
                jobs = [remove, create] if i % 2 else [create, remove]
                futures = {job: workers.submit(job) for job in jobs}
                pair = futures[remove].result(), futures[create].result()
                assert pair in [(204, 400), (409, 201)], pair
                counts[pair] += 1
        assert sql("-c", """SELECT count(*) FROM task.tasks c JOIN task.tasks p
            ON c.parent_id=p.id WHERE c.deleted_at IS NULL AND p.deleted_at IS NOT NULL""") == "0"
        print("PASS concurrent delete/create", counts)
        # A blocked write must time out without changing the row or leaking its connection.
        with sp.Popen([BIN / "psql", "-XAtq", "-d", dsn], text=True,
                      stdin=sp.PIPE, stdout=sp.PIPE) as locker:
            locker.stdin.write("BEGIN; SELECT id FROM task.tasks WHERE id=1 FOR UPDATE;\n")
            locker.stdin.flush()
            assert locker.stdout.readline().strip() == "1"
            request(a, "PATCH", "/1", dict(title="late"), 503)
            locker.stdin.close()
        assert request(a, path="/1")["title"] == parent["title"]
        print("PASS blocked write timeout, unchanged data and recovery")
        control("stop")
        for port in (a, b):
            error = request(port, expected=503)
            assert error["error"]["code"] == "database_unavailable"
        control("start")
        assert request(a, path="/1") == request(b, path="/1")
        print("PASS database down 503 and recovery")
    finally:
        for proc in processes:
            if proc.poll() is None:
                proc.terminate()
                proc.wait()
        if (db / "postmaster.pid").exists():
            control("stop")


if __name__ == "__main__":
    with TemporaryDirectory(dir="/tmp") as tmp:
        test(Path(tmp))

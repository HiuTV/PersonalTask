"""Run two independent psql sessions against a disposable lab schema."""
import subprocess
import time
import uuid

schema = "lesson44_" + uuid.uuid4().hex


def connect():
    return subprocess.Popen(
        ["psql", "-XqAt", "-v", "ON_ERROR_STOP=1", "-d", "personal_task_lab"],
        stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True,
    )


def send(session, sql):
    print(sql + ";", file=session.stdin, flush=True)


def read(session):
    line = session.stdout.readline()
    if not line:
        raise RuntimeError("psql stopped unexpectedly")
    return line.strip()


def query(session, sql):
    send(session, sql)
    return read(session)


a, b = connect(), connect()
created = False
try:
    query(a, f"CREATE SCHEMA {schema}; SELECT 1")
    created = True
    for session in (a, b):
        send(session, f"SET search_path TO {schema}; SET statement_timeout='5s'")
    pid = int(query(b, "SELECT pg_backend_pid()"))
    send(a, """CREATE TABLE tasks (
        id int PRIMARY KEY, parent_id int REFERENCES tasks(id), deleted boolean DEFAULT false
    ); INSERT INTO tasks(id) VALUES (1)""")
    count = "SELECT count(*) FROM tasks WHERE parent_id=1"
    broken = """SELECT count(*) FROM tasks child JOIN tasks parent
        ON child.parent_id=parent.id WHERE parent.deleted AND NOT child.deleted"""
    begin = "BEGIN ISOLATION LEVEL READ COMMITTED"
    insert = "INSERT INTO tasks(id,parent_id) VALUES (2,1)"
    delete = "UPDATE tasks SET deleted=true WHERE id=1"

    send(a, f"{begin}; {delete}; ROLLBACK")
    print("After rollback, deleted =", query(a, "SELECT deleted FROM tasks WHERE id=1"))

    for lock in (False, True):
        send(a, "DELETE FROM tasks WHERE id=2; UPDATE tasks SET deleted=false WHERE id=1")
        suffix = " FOR UPDATE" if lock else ""
        parent = "SELECT deleted FROM tasks WHERE id=1" + suffix
        print("Lock =", lock)
        print("A sees deleted =", query(a, begin + "; " + parent))
        print("A sees children =", query(a, count))
        send(b, begin + "; " + parent)
        if lock:
            for _ in range(100):
                if query(a, f"SELECT pg_backend_pid()=ANY(pg_blocking_pids({pid}))") == "t":
                    print("B blocked by A")
                    break
                time.sleep(0.01)
            else:
                raise RuntimeError("Expected a blocked reader")
            send(a, delete + "; COMMIT")
        deleted = read(b)
        print("B sees deleted =", deleted)
        if deleted == "f":
            query(b, insert + "; COMMIT; SELECT 1")
        else:
            send(b, "ROLLBACK")
        if not lock:
            send(a, delete + "; COMMIT")
        result = query(a, broken)
        print("Active children of deleted parent =", result)
        if result != ("0" if lock else "1"):
            raise RuntimeError("Unexpected final state")
    # Reverse the order: B creates a child while A waits for the parent.
    send(a, "UPDATE tasks SET deleted=false WHERE id=1")
    a_pid = int(query(a, "SELECT pg_backend_pid()"))
    lock_parent = "SELECT deleted FROM tasks WHERE id=1 FOR UPDATE"
    if query(b, begin + "; " + lock_parent) != "f":
        raise RuntimeError("Expected an active parent")
    send(b, insert)
    send(a, begin + "; " + lock_parent)
    for _ in range(100):
        if query(b, f"SELECT pg_backend_pid()=ANY(pg_blocking_pids({a_pid}))") == "t":
            print("A blocked by B")
            break
        time.sleep(0.01)
    else:
        raise RuntimeError("Expected A to wait")
    send(b, "COMMIT")
    if read(a) != "f" or query(a, count) != "1":
        raise RuntimeError("Expected an active parent with one child")
    send(a, "ROLLBACK")
    print("A sees 1 child and cancels deletion")
    if query(a, broken) != "0":
        raise RuntimeError("Unexpected orphan")
finally:
    for session in (b, a):
        session.stdin.close()
        session.wait()
    if created:
        subprocess.run(["psql", "-Xq", "-v", "ON_ERROR_STOP=1", "-d", "personal_task_lab",
                        "-c", f"DROP TABLE IF EXISTS {schema}.tasks; DROP SCHEMA {schema}"], check=True)

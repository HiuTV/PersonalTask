\set ON_ERROR_STOP on
BEGIN;
SET LOCAL search_path = pg_temp;
CREATE TEMP TABLE tasks (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id text NOT NULL,
    title text NOT NULL,
    status text NOT NULL DEFAULT 'todo' CHECK (status IN ('todo','in_progress','done')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE TEMP TABLE task_tags (
    task_id bigint REFERENCES tasks(id),
    tag text,
    PRIMARY KEY (task_id, tag)
);

-- A. CRUD on disposable data
INSERT INTO tasks (owner_id,title) VALUES
    ('alice','Check WAN'), ('alice','Check DNS'), ('alice','Ping gateway'),
    ('bob','Check VPN'), ('alice','Old test'), ('alice','Scratch')
RETURNING id, owner_id, title;
INSERT INTO task_tags VALUES (1,'router'),(1,'wan'),(2,'dns');
UPDATE tasks SET status='done', updated_at=statement_timestamp()
WHERE owner_id='alice' AND id=1 AND deleted_at IS NULL RETURNING id,status;
UPDATE tasks SET deleted_at=statement_timestamp(), updated_at=statement_timestamp()
WHERE owner_id='alice' AND id=5 AND deleted_at IS NULL RETURNING id;
DELETE FROM tasks WHERE owner_id='alice' AND id=6 RETURNING id;

-- B. Stable order when creation timestamps tie
CREATE TEMP VIEW alice_active AS
SELECT * FROM tasks WHERE owner_id='alice' AND deleted_at IS NULL;
SELECT id,title,status FROM alice_active ORDER BY created_at DESC,id DESC LIMIT 2 OFFSET 0;
SELECT id,title,status FROM alice_active ORDER BY created_at DESC,id DESC LIMIT 2 OFFSET 2;

-- C. Observe which IDs repeat or disappear
SELECT t.id,g.tag FROM alice_active t JOIN task_tags g ON g.task_id=t.id ORDER BY t.id,g.tag;
SELECT t.id,g.tag FROM alice_active t LEFT JOIN task_tags g ON g.task_id=t.id ORDER BY t.id,g.tag;

-- D. Compare row counts to task counts
SELECT count(*) AS joined_rows, count(DISTINCT t.id) AS unique_tasks
FROM alice_active t LEFT JOIN task_tags g ON g.task_id=t.id;
SELECT status,count(*) AS tasks FROM alice_active GROUP BY status ORDER BY status;

-- E. Preview unsafe scopes without changing data
SELECT count(*) AS all_rows,
       count(*) FILTER (WHERE owner_id='alice') AS including_trash,
       count(*) FILTER (WHERE owner_id='alice' AND deleted_at IS NULL) AS visible
FROM tasks;
UPDATE tasks SET status='done', updated_at=statement_timestamp()
WHERE id=4 AND owner_id='alice' AND deleted_at IS NULL RETURNING id;
ROLLBACK;

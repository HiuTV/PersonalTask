\set ON_ERROR_STOP on
BEGIN;
CREATE SCHEMA lesson_42;
SET LOCAL search_path = lesson_42;

CREATE TABLE tasks (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id text NOT NULL,
    title text NOT NULL CHECK (btrim(title) <> ''),
    description text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'todo' CHECK (status IN ('todo','in_progress','done')),
    priority text NOT NULL DEFAULT 'medium' CHECK (priority IN ('low','medium','high')),
    due_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    parent_id bigint CHECK (parent_id <> id),
    UNIQUE (owner_id, id),
    FOREIGN KEY (owner_id, parent_id) REFERENCES tasks (owner_id, id)
);

CREATE TABLE task_tags (
    task_id bigint REFERENCES tasks (id),
    tag text CHECK (btrim(tag) <> ''),
    PRIMARY KEY (task_id, tag)
);

INSERT INTO tasks (owner_id, title) VALUES ('alice','Check WAN'), ('alice','Check WAN');
INSERT INTO tasks (owner_id, title, parent_id) VALUES ('alice','Ping gateway',1);
INSERT INTO task_tags VALUES (1,'router'), (1,'wan'), (2,'wan');
SELECT id, owner_id, title, parent_id, status FROM tasks ORDER BY id;

-- Fail the lab if an invalid write succeeds or returns an unexpected SQLSTATE.
DO $$
DECLARE
    example record;
BEGIN
    FOR example IN SELECT * FROM (VALUES
        ('missing title','23502', $q$INSERT INTO tasks(owner_id) VALUES ('alice')$q$),
        ('invalid status','23514', $q$UPDATE tasks SET status='closed' WHERE id=1$q$),
        ('missing parent','23503', $q$UPDATE tasks SET parent_id=999 WHERE id=3$q$),
        ('different owner','23503', $q$INSERT INTO tasks(owner_id,title,parent_id) VALUES ('bob','Test',1)$q$),
        ('duplicate tag','23505', $q$INSERT INTO task_tags VALUES (1,'wan')$q$)
    ) AS cases(label,expected,statement)
    LOOP
        BEGIN
            EXECUTE example.statement;
            RAISE EXCEPTION 'Unexpected success for %', example.label;
        EXCEPTION WHEN OTHERS THEN
            IF SQLSTATE <> example.expected THEN RAISE; END IF;
            RAISE NOTICE '% rejected (%)', example.label, SQLSTATE;
        END;
    END LOOP;
END $$;

-- Demonstrate the limit of the foreign key. This violates the one-level rule.
INSERT INTO tasks (owner_id,title,parent_id) VALUES ('alice','Third level',3)
RETURNING title,parent_id;
ROLLBACK;

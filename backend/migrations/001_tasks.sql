\set ON_ERROR_STOP on
BEGIN;
SELECT pg_advisory_xact_lock(47001);
CREATE SCHEMA IF NOT EXISTS task;
CREATE TABLE IF NOT EXISTS task.schema_migrations (
    version integer PRIMARY KEY,
    applied_at timestamptz NOT NULL DEFAULT now()
);
SELECT NOT EXISTS (SELECT FROM task.schema_migrations WHERE version=1) AS pending \gset
\if :pending
CREATE TABLE task.tasks (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id text NOT NULL CHECK (owner_id <> ''),
    title text NOT NULL CHECK (length(btrim(title)) BETWEEN 1 AND 200),
    description text NOT NULL CHECK (length(description) <= 5000),
    status text NOT NULL CHECK (status IN ('todo','in_progress','done')),
    priority text NOT NULL CHECK (priority IN ('low','medium','high')),
    due_at timestamptz,
    tags text[] NOT NULL CHECK (cardinality(tags) <= 20),
    parent_id bigint CHECK (parent_id <> id),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    deleted_at timestamptz,
    UNIQUE (owner_id,id),
    FOREIGN KEY (owner_id,parent_id) REFERENCES task.tasks(owner_id,id)
);
CREATE INDEX tasks_children ON task.tasks(owner_id,parent_id)
    WHERE parent_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX tasks_feed ON task.tasks(owner_id,created_at DESC,id DESC)
    WHERE deleted_at IS NULL;
INSERT INTO task.schema_migrations(version) VALUES (1);
\endif
COMMIT;

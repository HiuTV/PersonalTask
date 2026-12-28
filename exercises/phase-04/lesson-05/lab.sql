\set ON_ERROR_STOP on
BEGIN;
CREATE SCHEMA lesson_45;
SET LOCAL search_path = lesson_45;
SET LOCAL statement_timeout = '90s';
CREATE TABLE tasks (
    id bigint PRIMARY KEY, owner_id text NOT NULL, status text NOT NULL,
    title text NOT NULL, created_at timestamptz NOT NULL, deleted_at timestamptz
);
CREATE VIEW sample AS
SELECT n::bigint AS id, 'user-' || (n % 1000) AS owner_id,
       (ARRAY['todo','in_progress','done'])[1+n%3] AS status,
       'Check WAN ' || n AS title,
       timestamptz '2025-01-01 00:00:00+00' + n * interval '1 second' AS created_at,
       CASE WHEN n%17=0 THEN timestamptz '2026-01-01 00:00:00+00' END AS deleted_at
FROM generate_series(1,1100000) n;
INSERT INTO tasks SELECT * FROM sample WHERE id<=1000000;
ANALYZE tasks;
CREATE VIEW page AS
SELECT id,title,created_at FROM tasks
WHERE owner_id='user-42' AND status='todo' AND deleted_at IS NULL
ORDER BY created_at DESC,id DESC LIMIT 20;

CREATE FUNCTION measure(label text, command text) RETURNS void LANGUAGE plpgsql AS $$
DECLARE
    plan json;
    times numeric[] := '{}';
BEGIN
    FOR i IN 0..5 LOOP
        EXECUTE 'EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) ' || command INTO plan;
        IF i > 0 THEN
            times := array_append(times, (plan->0->>'Execution Time')::numeric);
        END IF;
    END LOOP;
    RAISE NOTICE '% ms % median %', label, times,
        (SELECT percentile_disc(0.5) WITHIN GROUP (ORDER BY x) FROM unnest(times) x);
END $$;
CREATE TEMP TABLE expected AS SELECT * FROM page;
SELECT count(*),max(id),min(id) FROM expected;
SELECT pg_size_pretty(pg_relation_size('tasks')),pg_size_pretty(pg_indexes_size('tasks'));
SELECT measure('primary only','SELECT * FROM page');
EXPLAIN (ANALYZE,BUFFERS) SELECT * FROM page;

CREATE INDEX task_feed ON tasks (owner_id,status,created_at DESC,id DESC)
WHERE deleted_at IS NULL;
SELECT pg_size_pretty(pg_relation_size('task_feed'));
SELECT measure('feed','SELECT * FROM page');
EXPLAIN (ANALYZE,BUFFERS) SELECT * FROM page;
DO $$
BEGIN
    IF (SELECT count(*) FROM page) <> 20 OR EXISTS (TABLE expected EXCEPT TABLE page) THEN
        RAISE EXCEPTION 'Page mismatch';
    END IF;
END $$;
EXPLAIN (ANALYZE,BUFFERS) SELECT id,title,created_at FROM tasks
WHERE owner_id='user-42' AND deleted_at IS NULL
ORDER BY created_at DESC,id DESC LIMIT 20;

-- Compare identical inserts on two equally seeded tables, alternating order.
CREATE TABLE base (LIKE tasks INCLUDING DEFAULTS, PRIMARY KEY(id));
INSERT INTO base SELECT * FROM tasks;
CREATE TEMP TABLE batch AS SELECT * FROM sample WHERE id>1000000;
DO $$
DECLARE
    dest text;
    plan json;
    t numeric;
    plain numeric[] := '{}';
    indexed numeric[] := '{}';
BEGIN
    FOR i IN 0..4 LOOP
        FOREACH dest IN ARRAY (CASE WHEN i%2=0 THEN ARRAY['base','tasks'] ELSE ARRAY['tasks','base'] END) LOOP
            EXECUTE format('EXPLAIN (ANALYZE, FORMAT JSON) INSERT INTO %I SELECT * FROM batch WHERE id BETWEEN %s AND %s',
                dest,1000001+i*20000,1020000+i*20000) INTO plan;
            t := (plan->0->>'Execution Time')::numeric;
            IF dest='base' THEN plain:=array_append(plain,t); ELSE indexed:=array_append(indexed,t); END IF;
        END LOOP;
    END LOOP;
    RAISE NOTICE 'insert primary only ms %',plain;
    RAISE NOTICE 'insert feed ms %',indexed;
END $$;
SELECT (SELECT count(*) FROM base), (SELECT count(*) FROM tasks);
ROLLBACK;

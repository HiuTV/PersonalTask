\set ON_ERROR_STOP on
-- One session, separate local commits. Only temporary tables are used.
SET search_path = pg_temp;
CREATE TEMP TABLE tasks (id int PRIMARY KEY, status text NOT NULL);
CREATE TEMP TABLE outbox (
    event_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    task_id int NOT NULL REFERENCES tasks(id),
    event_type text NOT NULL,
    delivered boolean NOT NULL DEFAULT false
);
CREATE TEMP TABLE notifications (event_id bigint PRIMARY KEY, task_id int NOT NULL);
CREATE TEMP VIEW snapshot AS
SELECT status, (SELECT count(*) FROM outbox WHERE NOT delivered) AS pending,
       (SELECT count(*) FROM notifications) AS visible FROM tasks;
INSERT INTO tasks VALUES (42, 'todo');

-- Emit only on a real transition. A repeated PATCH must not emit twice.
PREPARE complete AS
WITH changed AS (
    UPDATE tasks SET status='done' WHERE id=42 AND status <> 'done' RETURNING id
)
INSERT INTO outbox(task_id,event_type) SELECT id,'task_completed' FROM changed;

BEGIN;
EXECUTE complete;
ROLLBACK;
SELECT 'cancelled' AS stage, * FROM snapshot;

BEGIN;
EXECUTE complete;
COMMIT;
EXECUTE complete;
SELECT 'receiver offline' AS stage, * FROM snapshot;
SELECT event_id,task_id FROM outbox WHERE NOT delivered \gset

-- The receiver commits. Simulate a lost acknowledgement by skipping the sender update.
PREPARE receive(bigint,int) AS
INSERT INTO notifications(event_id,task_id) VALUES ($1,$2)
ON CONFLICT (event_id) DO NOTHING;
BEGIN;
EXECUTE receive(:event_id,:task_id);
COMMIT;
SELECT 'ack lost' AS stage, * FROM snapshot;

BEGIN;
EXECUTE receive(:event_id,:task_id);
COMMIT;
UPDATE outbox SET delivered=true WHERE event_id=:event_id;
SELECT 'retry acknowledged' AS stage, * FROM snapshot;
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM snapshot WHERE status='done' AND pending=0 AND visible=1)
       OR (SELECT count(*) FROM outbox) <> 1 THEN
        RAISE EXCEPTION 'Unexpected delivery state';
    END IF;
END $$;

-- A later completion of the same task is a distinct event.
UPDATE tasks SET status='todo' WHERE id=42;
EXECUTE complete;
SELECT event_id,task_id FROM outbox WHERE NOT delivered \gset
EXECUTE receive(:event_id,:task_id);
UPDATE outbox SET delivered=true WHERE event_id=:event_id;
SELECT 'second completion' AS stage, * FROM snapshot;
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM snapshot WHERE status='done' AND pending=0 AND visible=2)
       OR (SELECT count(*) FROM outbox) <> 2 THEN
        RAISE EXCEPTION 'Second completion was lost';
    END IF;
END $$;

BEGIN;

UPDATE tasks
SET status = 'new'
WHERE id = 5;

SELECT id, title, status
FROM tasks
WHERE id = 5;

ROLLBACK;

SELECT id, title, status
FROM tasks
WHERE id = 5;
UPDATE tasks
SET status = 'done'
WHERE id = 5
RETURNING id, title, status;
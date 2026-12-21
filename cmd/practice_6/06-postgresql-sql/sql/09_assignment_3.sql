--INSERT INTO projects (name)
--VALUES ('Аналитика')
--RETURNING id, name;

SELECT p.id, p.name, COUNT(t.id) AS tasks_total
FROM projects AS p
LEFT JOIN tasks AS t ON t.project_id = p.id
GROUP BY p.id, p.name
ORDER BY p.id;
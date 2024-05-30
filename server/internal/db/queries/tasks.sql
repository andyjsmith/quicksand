-- name: GetTask :one
SELECT * FROM tasks
WHERE id = $1
LIMIT 1;

-- name: ListTasks :many
SELECT * FROM tasks;

-- name: CreateTask :one
INSERT INTO "tasks" (
	"deployment_id",
	"upid",
	"vmid",
	"type"
) VALUES (
	$1, $2, $3, $4
) RETURNING *;

-- name: DeleteTask :exec
DELETE FROM "tasks"
WHERE id = $1;

-- name: UpdateTask :one
UPDATE "tasks"
SET
	"upid" = $2
WHERE "id" = $1
RETURNING *;
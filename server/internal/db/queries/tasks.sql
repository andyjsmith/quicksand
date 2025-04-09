-- name: GetTask :one
SELECT *
FROM tasks
WHERE id = $1
LIMIT 1;

-- name: ListTasks :many
SELECT *
FROM tasks;

-- name: ListUserTasks :many
SELECT *
FROM tasks
WHERE "user_id" = $1;

-- name: CreateTask :one
INSERT INTO "tasks" ("deployment_id",
                     "user_id",
                     "upid",
                     "vmid",
                     "type",
                     "stage",
                     "progress")
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: DeleteTask :exec
DELETE
FROM "tasks"
WHERE id = $1;

-- name: UpdateTask :one
UPDATE "tasks"
SET "upid"     = $2,
    "stage"    = $3,
    "progress" = $4
WHERE "id" = $1
RETURNING *;
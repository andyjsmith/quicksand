-- name: GetDeployment :one
SELECT *
FROM deployments
WHERE id = $1
LIMIT 1;

-- name: GetUserDeployment :one
SELECT *
FROM deployments
WHERE id = $1
  AND user_id = $2
LIMIT 1;

-- name: ListDeployments :many
SELECT *
FROM deployments;

-- name: ListUserDeployments :many
SELECT d.id,
       d.user_id,
       d.template_id,
       d.name,
       d.successful,
       d.completed,
       d.created_at,
       d.status,
       d.network,
       t.name AS template_name,
       t.icon AS template_icon
FROM deployments d
         LEFT JOIN templates t
                   ON d.template_id = t.id
WHERE d.user_id = $1;

-- name: CreateDeployment :one
INSERT INTO "deployments" ("id",
                           "user_id",
                           "template_id",
                           "name",
                           "successful",
                           "completed",
                           "status",
                           "network")
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: DeleteDeployment :exec
DELETE
FROM deployments
WHERE id = $1;

-- name: DeleteUserDeployment :exec
DELETE
FROM deployments
WHERE id = $1
  AND user_id = $2;

-- name: DeleteAllDeployments :exec
DELETE
FROM deployments;

-- name: UpdateDeployment :one
UPDATE "deployments"
SET "successful" = $2,
    "completed"  = $3,
    "status"     = $4
WHERE "id" = $1
RETURNING *;

-- name: UpdateDeploymentStatus :one
UPDATE "deployments"
SET "status" = $2
WHERE "id" = $1
RETURNING *;

-- name: GetDeploymentAndTemplate :one
SELECT deployments.*, sqlc.embed(templates)
FROM deployments
         JOIN templates ON deployments.template_id = templates.id
WHERE deployments.id = $1
LIMIT 1;

-- name: GetUserDeploymentAndTemplate :one
SELECT deployments.*, sqlc.embed(templates)
FROM deployments
         JOIN templates ON deployments.template_id = templates.id
WHERE deployments.id = $1
  AND deployments.user_id = $2
LIMIT 1;
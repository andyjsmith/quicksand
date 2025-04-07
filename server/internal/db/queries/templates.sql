-- name: GetTemplate :one
SELECT *
FROM templates
WHERE id = $1
LIMIT 1;

-- name: ListTemplates :many
SELECT *
FROM templates;

-- name: CreateTemplate :one
INSERT INTO templates (enabled, vmid, name, subtitle, description, software, icon, iface, username, password,
                       created_at, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- name: DeleteTemplate :exec
DELETE
FROM templates
WHERE id = $1;

-- name: DeleteAllTemplates :exec
DELETE
FROM templates;

-- name: UpdateTemplate :one
UPDATE templates
SET vmid        = $2,
    name        = $3,
    subtitle    = $4,
    description = $5,
    software    = $6,
    icon        = $7,
    iface       = $8,
    username    = $9,
    password    = $10,
    enabled     = $11
WHERE id = $1
RETURNING *;
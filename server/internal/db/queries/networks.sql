-- name: GetNetworks :many
SELECT * FROM networks;

-- name: GetNetwork :one
SELECT * FROM networks
WHERE id = $1
LIMIT 1;

-- name: CreateNetwork :one
INSERT INTO "networks" (
	"name", "bridge"
) VALUES (
	$1, $2
) RETURNING *;

-- name: DeleteNetwork :exec
DELETE FROM "networks"
WHERE id = $1;

-- name: UpdateNetwork :one
UPDATE "networks"
SET
	"name" = $2,
	"bridge" = $3
WHERE "id" = $1
RETURNING *;
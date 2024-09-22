-- name: GetAllEvents :many
SELECT * FROM "events"
ORDER BY "id" DESC;

-- name: GetEvents :many
SELECT * FROM "events"
WHERE "id" < $1
ORDER BY "id" DESC
LIMIT $2;

-- name: CreateEvent :exec
INSERT INTO "events" (
	"type",
	"user_id",
	"message"
) VALUES ($1, $2, $3);
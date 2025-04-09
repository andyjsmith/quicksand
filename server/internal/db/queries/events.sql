-- name: GetAllEvents :many
SELECT *
FROM "events"
ORDER BY "id" DESC;

-- name: GetEvents :many
SELECT *
FROM "events"
WHERE "id" < $1
ORDER BY "id" DESC
LIMIT $2;

-- name: CreateEvent :exec
INSERT INTO "events" ("type",
                      "user_id",
                      "message")
VALUES ($1, $2, $3);

-- name: QueryEvents :many
SELECT e.*, u.username
FROM "events" e
         LEFT JOIN "users" u ON e.user_id = u.id
WHERE "timestamp" >= to_timestamp(sqlc.arg(after)::bigint)
  AND "timestamp" < to_timestamp(sqlc.arg(before)::bigint)
ORDER BY e.id DESC
OFFSET $1 LIMIT $2;

-- name: CountEvents :one
SELECT COUNT(*)
FROM "events"
WHERE "timestamp" >= to_timestamp(sqlc.arg(after)::bigint)
  AND "timestamp" < to_timestamp(sqlc.arg(before)::bigint);

-- name: DeleteAllEvents :exec
DELETE
FROM "events";
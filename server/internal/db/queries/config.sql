-- name: GetConfigInt :one
SELECT NULLIF(value, '')::int8 FROM config
WHERE key = $1
AND type = 'integer'
LIMIT 1;

-- name: GetConfigFloat :one
SELECT NULLIF(value, '')::float8 FROM config
WHERE key = $1
AND type = 'float'
LIMIT 1;

-- name: GetConfigBool :one
SELECT NULLIF(value, '')::boolean FROM config
WHERE key = $1
AND type = 'boolean'
LIMIT 1;

-- name: GetConfigString :one
SELECT value FROM config
WHERE key = $1
AND type = 'string'
LIMIT 1;

-- name: GetConfigValue :one
SELECT value FROM config
WHERE key = $1
LIMIT 1;

-- name: ListConfig :many
SELECT * FROM config
ORDER BY key;
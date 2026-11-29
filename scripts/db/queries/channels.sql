-- name: GetChannelByID :one
SELECT  id, name, logo, list_position, status, signals, created_at, updated_at
FROM channels
WHERE id = $1;

-- name: ListChannels :many
SELECT id, name, logo, list_position, status, signals, created_at, updated_at
FROM channels
ORDER BY list_position;

-- name: CreateChannel :one
INSERT INTO channels (id, name, logo, list_position, status, signals, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, name, list_position, status, signals, created_at, updated_at;

-- name: ReplaceChannel :execrows
UPDATE channels
SET name = $2, logo = $3, list_position = $4, status = $5, signals = $6, updated_at = $7
WHERE id = $1;

-- name: DeleteChannel :exec
DELETE FROM channels
WHERE id = $1;
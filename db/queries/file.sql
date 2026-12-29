-- name: FindOne :one
SELECT * FROM "File"
WHERE id = $1;

-- name: Ready :exec
UPDATE "File"
SET
    "ready" = true,
    "updatedAt" = NOW()
WHERE id = $1;
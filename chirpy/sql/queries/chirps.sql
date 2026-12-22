-- name: CreateChirps :one
INSERT INTO chirps (id, create_at, update_at, Body, user_id)
VALUES(
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2
)
RETURNING *;

-- name: GetAllChirps :many
SELECT * FROM chirps
ORDER BY create_at;

-- name: GetChirp :one
SELECT * FROM chirps
WHERE id = $1;

-- name: DeleteChirp :exec
DELETE FROM chirps
WHERE id = $1;

-- name: GetChirpsUserID :many
SELECT * FROM chirps
WHERE user_id = $1
ORDER BY create_at;
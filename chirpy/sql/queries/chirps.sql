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
-- name: CreateUser :one
INSERT INTO users (id, create_at, update_at, email, hashed_password)
VALUES(
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2
)
RETURNING *;

-- name: UserEmailGet :one
SELECT * FROM users
WHERE email = $1;

-- name: UserIDGet :one
SELECT * FROM users
WHERE id = $1;

-- name: UserUpdate :one
UPDATE users SET update_at = NOW(), email = $1, hashed_password = $2
WHERE id = $3
RETURNING *;

-- name: UserUpChirpRed :exec
UPDATE users SET update_at = NOW(), is_chirpy_red = TRUE
WHERE id = $1;
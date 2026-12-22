-- name: TokenRefresher :one
INSERT INTO refresh_tokens (token, created_at, updated_at, user_id, expires_at, revoke_at)
VALUES (
    $1,
    NOW(),
    NOW(),
    $2,
    $3,
    $4
)
RETURNING *;

-- name: TokenRefreshGet :one
SELECT * FROM refresh_tokens
WHERE token = $1;

-- name: TokenRevokeUpdate :exec
UPDATE refresh_tokens SET updated_at = $1, revoke_at = $2
WHERE token = $3;
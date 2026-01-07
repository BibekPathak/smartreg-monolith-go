-- name: GetUserByID :one
SELECT * FROM user_master
WHERE user_id = $1 LIMIT 1;

-- name: GetAllUsers :many
SELECT * FROM user_master;

-- name: GetAllUsersPaged :many
SELECT * FROM user_master
ORDER BY user_id
LIMIT @size::int OFFSET @page::int;

-- name: CountUsers :one
SELECT COUNT(*) FROM user_master;

-- name: GetUserByEmail :one
SELECT * FROM user_master
WHERE user_email = $1::text LIMIT 1;

-- name: GetByObjectUUID :one
SELECT * FROM user_master
WHERE object_uuid = $1 LIMIT 1;

-- name: GetObjectUUIDIsNull :many
SELECT * FROM user_master
WHERE object_uuid IS NULL;

-- name: SearchUser :many
-- '@' represents a named parameter
SELECT * FROM user_master
WHERE to_tsvector('english', coalesce(user_email, '') ) @@ to_tsquery('english', @query) ORDER BY user_id;
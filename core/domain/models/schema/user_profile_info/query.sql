-- name: GetByUserId :many
SELECT * FROM user_profile_info
WHERE user_id = $1;

-- name: GetByUserIdIn :many
SELECT * FROM user_profile_info
WHERE user_id = ANY($1::int4[]);

-- name: DeleteByUserId :exec
DELETE FROM user_profile_info
WHERE user_id = $1;

-- name: SearchUser :many
SELECT * FROM user_profile_info
WHERE to_tsvector('english', user_profile_info_value) @@ to_tsquery('english', @query)
ORDER BY user_id;

-- name: GetByUserIdAndProfileInfoType :one
SELECT * FROM user_profile_info
WHERE user_id = $1 AND profile_info_type_cd = $2 LIMIT 1;
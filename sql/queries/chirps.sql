-- name: CreateChirp :one
INSERT INTO chirps(body,user_id) values ($1,$2) RETURNING *;


-- name: GetChirps :many
SELECT * FROM chirps ORDER BY CREATED_AT ASC;

-- name: GetChirpByID :one
SELECT * FROM CHIRPS WHERE ID=$1;

-- name: DeleteChirpById :exec
delete from chirps where id=$1;

-- name: GetChirpsByAuthor :many
SELECT * FROM CHIRPS WHERE user_id=$1;
-- name: CreateUser :one
INSERT INTO USERS(ID,CREATED_AT,UPDATED_AT,EMAIL,hashed_password)
values (
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2
) RETURNING ID,CREATED_AT,UPDATED_AT,EMAIL,is_chirpy_red;

-- name: Reset :exec
DELETE FROM USERS;

-- name: GetUserByEmail :one
SELECT * from users where email = $1;


-- name: UpdateUser :one
UPDATE users 
set email=$1,
hashed_password=$2,
updated_at=now()
where id=$3
returning *;

-- name: UpdateUserMembership :exec
update users
set is_chirpy_red=true
where id=$1;

-- name: GetUserById :one
SELECT * FROM users where id=$1;
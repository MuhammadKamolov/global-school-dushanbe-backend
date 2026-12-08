-- name: CreateUser :one
INSERT INTO users(email, password_hash, full_name, grade)
VALUES ($1, $2, $3, $4)
RETURNING
    id,
    email,
    full_name,
    grade,
    role,
    created_at,
    updated_at;

-- name: GetUserByEmail :one
SELECT
    id,
    email,
    password_hash,
    full_name,
    grade,
    role,
    is_verified,
    created_at,
    updated_at;
FROM users
WHERE email = $1 LIMIT 1;

-- name: GetUserByID :one
SELECT
    id,
    email,
    password_hash,
    full_name,
    grade,
    role,
    is_verified,
    created_at,
    updated_at; 
FROM users
WHERE id = $1 LIMIT 1;

-- name: ListUsers :many
SELECT
    id,
    email,
    password_hash,
    full_name,
    grade,
    role,
    is_verified,
    created_at,
    updated_at; 
FROM users
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: UpdateUserVerification :one
UPDATE users
SET 
    is_verified = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING 
    id,
    email,
    password_hash,
    full_name,
    grade,
    role,
    is_verified,
    created_at,
    updated_at;

-- name: UpdateUserRole :one
UPDATE users
SET 
    role = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING 
    id,
    email,
    password_hash,
    full_name,
    grade,
    role,
    is_verified,
    created_at,
    updated_at;


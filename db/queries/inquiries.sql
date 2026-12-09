-- name: CreateInquiry :one
INSERT INTO inquiries(parent_name, phone, child_grade, source)
VALUES ($1, $2, $3, $4)
RETURNING
    id,
    parent_name,
    phone,
    child_grade,
    source,
    status,
    admin_note,
    created_at,
    updated_at;

-- name: GetInquiryByID :one
SELECT
    id,
    parent_name,
    phone,
    child_grade,
    source,
    status,
    admin_note,
    created_at,
    updated_at
FROM inquiries
WHERE id = $1 LIMIT 1;

-- name: ListInquiries :many
SELECT
    id,
    parent_name,
    phone,
    child_grade,
    source,
    status,
    admin_note,
    created_at,
    updated_at
FROM inquiries
WHERE (sqlc.narg('status')::varchar IS NULL OR status = sqlc.narg('status'))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: UpdateInquiryStatus :one
UPDATE inquiries
SET 
    status = $2,
    admin_note = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING 
    id,
    parent_name,
    phone,
    child_grade,
    source,
    status,
    admin_note,
    created_at,
    updated_at;

-- name: DeleteInquiry :execrows
DELETE FROM inquiries
WHERE id = $1;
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
    status     = sqlc.arg('status'),
    admin_note = COALESCE(sqlc.narg('admin_note'), admin_note),
    updated_at = NOW()
WHERE id = sqlc.arg('id')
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
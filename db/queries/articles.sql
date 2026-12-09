-- name: CreateArticle :one
INSERT INTO articles(author_id, title, slug, excerpt, content, cover_url, category, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING
    id,
    author_id,
    title,
    slug,
    excerpt,
    content,
    cover_url,
    category,
    status,
    reject_reason,
    published_at,
    created_at,
    updated_at;

-- name: GetArticleByID :one
SELECT
    id,
    author_id,
    title,
    slug,
    excerpt,
    content,
    cover_url,
    category,
    status,
    reject_reason,
    published_at,
    created_at,
    updated_at
FROM articles
WHERE id = $1 LIMIT 1;

-- name: GetPublishedArticleBySlug :one
SELECT
    id,
    author_id,
    title,
    slug,
    excerpt,
    content,
    cover_url,
    category,
    status,
    reject_reason,
    published_at,
    created_at,
    updated_at
FROM articles
WHERE slug = $1
    AND status = 'published'
LIMIT 1;

-- name: ListPublishedArticles :many
SELECT
    id,
    author_id,
    title,
    slug,
    excerpt,
    cover_url,
    category,
    published_at
FROM articles
WHERE status = 'published'
    AND (sqlc.narg('category')::varchar IS NULL OR category = sqlc.narg('category'))
ORDER BY published_at DESC, id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountPublishedArticles :one
SELECT COUNT(*)
FROM articles
WHERE status = 'published'
    AND (sqlc.narg('category')::varchar IS NULL OR category = sqlc.narg('category'));

-- name: ListArticlesByAuthor :many
SELECT
    id,
    author_id,
    title,
    slug,
    excerpt,
    cover_url,
    category,
    status,
    reject_reason,
    published_at,
    created_at,
    updated_at
FROM articles
WHERE author_id = $1
ORDER BY created_at DESC, id DESC
LIMIT $2 OFFSET $3;

-- name: ListArticlesByStatus :many
SELECT
    id,
    author_id,
    title,
    slug,
    excerpt,
    cover_url,
    category,
    status,
    reject_reason,
    published_at,
    created_at,
    updated_at
FROM articles
WHERE status = $1
ORDER BY created_at ASC, id ASC
LIMIT $2 OFFSET $3;

-- name: UpdateArticle :one
UPDATE articles
SET
    title = $3,
    slug = $4,
    excerpt = $5,
    content = $6,
    cover_url = $7,
    category = $8,
    status = $9,
    updated_at = NOW()
WHERE id = $1
    AND author_id = $2
    AND status <> 'published'
RETURNING
    id,
    author_id,
    title,
    slug,
    excerpt,
    content,
    cover_url,
    category,
    status,
    reject_reason,
    published_at,
    created_at,
    updated_at;

-- name: PublishArticle :one
UPDATE articles
SET
    status = 'published',
    published_at = NOW(),
    reject_reason = NULL,
    updated_at = NOW()
WHERE id = $1
    AND status = 'pending'
RETURNING
    id,
    author_id,
    title,
    slug,
    excerpt,
    content,
    cover_url,
    category,
    status,
    reject_reason,
    published_at,
    created_at,
    updated_at;

-- name: RejectArticle :one
UPDATE articles
SET
    status = 'rejected',
    reject_reason = $2,
    published_at = NULL,
    updated_at = NOW()
WHERE id = $1
    AND status IN ('pending', 'published')
RETURNING
    id,
    author_id,
    title,
    slug,
    excerpt,
    content,
    cover_url,
    category,
    status,
    reject_reason,
    published_at,
    created_at,
    updated_at;

-- name: DeleteArticle :execrows
DELETE FROM articles
WHERE id = $1
    AND author_id = $2;

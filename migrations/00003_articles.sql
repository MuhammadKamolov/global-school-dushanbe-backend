-- +goose Up
CREATE TABLE articles(
    id BIGSERIAL PRIMARY KEY,
    author_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    excerpt TEXT NULL, 
    content TEXT NOT NULL,
    cover_url TEXT NULL,
    category VARCHAR(64) NOT NULL DEFAULT 'news',
    status VARCHAR(32) NOT NULL DEFAULT 'pending' CHECK (status IN ('draft', 'pending', 'published', 'rejected')),
    reject_reason TEXT NULL,
    published_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()     
);
   

CREATE INDEX idx_articles_published ON articles (published_at DESC) WHERE status = 'published';
CREATE INDEX idx_articles_author_id ON articles (author_id);

-- +goose Down
DROP TABLE IF EXISTS articles;
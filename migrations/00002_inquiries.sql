-- +goose Up
CREATE TABLE inquiries(
    id BIGSERIAL PRIMARY KEY,
    parent_name VARCHAR(255) NOT NULL,
    phone VARCHAR(32) NOT NULL,
    child_grade VARCHAR(32) NULL,
    source VARCHAR(64) NOT NULL DEFAULT 'website',
    status VARCHAR(32) NOT NULL DEFAULT 'new' CHECK(status IN ('new', 'in_progress', 'completed', 'rejected')),
    admin_note TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_inquiries_status_created_at ON inquiries (status, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS inquiries;

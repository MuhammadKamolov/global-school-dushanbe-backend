-- +goose Up
ALTER TABLE inquiries
    ALTER COLUMN child_grade TYPE VARCHAR(64);

-- +goose Down
ALTER TABLE inquiries
    ALTER COLUMN child_grade TYPE VARCHAR(32) USING LEFT(child_grade, 32);

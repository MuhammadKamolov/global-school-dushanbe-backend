-- +goose Up
CREATE DOMAIN ielts_band AS NUMERIC(2,1) CHECK(VALUE BETWEEN 0.0 AND 9.0 AND VALUE % 0.5 = 0);

CREATE TABLE ielts_leaderboard(
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    student_name VARCHAR(255) NOT NULL,
    grade VARCHAR(32) NOT NULL,
    exam_date VARCHAR(64) NOT NULL,
    overall_score ielts_band NOT NULL,
    listening_score ielts_band NOT NULL,
    reading_score ielts_band NOT NULL,
    writing_score ielts_band NOT NULL,
    speaking_score ielts_band NOT NULL,
    is_winner BOOLEAN NOT NULL DEFAULT FALSE,
    is_published BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()    
);

CREATE INDEX idx_ielts_leaderboard ON ielts_leaderboard (exam_date, overall_score DESC, listening_score DESC, reading_score DESC) WHERE is_published = TRUE;

-- +goose Down
DROP TABLE IF EXISTS ielts_leaderboard;
DROP DOMAIN IF EXISTS ielts_band;
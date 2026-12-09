-- name: CreateIELTSResult :one
INSERT INTO ielts_leaderboard(
    user_id,
    student_name,
    grade,
    exam_date,
    overall_score,
    listening_score,
    reading_score,
    writing_score,
    speaking_score,
    is_winner,
    is_published
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING
    id,
    user_id,
    student_name,
    grade,
    exam_date,
    overall_score,
    listening_score,
    reading_score,
    writing_score,
    speaking_score,
    is_winner,
    is_published,
    created_at,
    updated_at;

-- name: GetIELTSResultByID :one
SELECT
    id,
    user_id,
    student_name,
    grade,
    exam_date,
    overall_score,
    listening_score,
    reading_score,
    writing_score,
    speaking_score,
    is_winner,
    is_published,
    created_at,
    updated_at
FROM ielts_leaderboard
WHERE id = $1 LIMIT 1;

-- name: ListExamDates :many
SELECT DISTINCT exam_date
FROM ielts_leaderboard
WHERE is_published = TRUE
ORDER BY exam_date DESC;

-- name: ListLeaderboardByExam :many
SELECT
    id,
    student_name,
    grade,
    exam_date,
    overall_score,
    listening_score,
    reading_score,
    writing_score,
    speaking_score,
    is_winner
FROM ielts_leaderboard
WHERE exam_date = $1
    AND is_published = TRUE
ORDER BY overall_score DESC, listening_score DESC, reading_score DESC, id ASC;

-- name: ListIELTSResults :many
SELECT
    id,
    user_id,
    student_name,
    grade,
    exam_date,
    overall_score,
    listening_score,
    reading_score,
    writing_score,
    speaking_score,
    is_winner,
    is_published,
    created_at,
    updated_at
FROM ielts_leaderboard
ORDER BY created_at DESC, id DESC
LIMIT $1 OFFSET $2;

-- name: UpdateIELTSResult :one
UPDATE ielts_leaderboard
SET
    user_id = $2,
    student_name = $3,
    grade = $4,
    exam_date = $5,
    overall_score = $6,
    listening_score = $7,
    reading_score = $8,
    writing_score = $9,
    speaking_score = $10,
    is_winner = $11,
    is_published = $12,
    updated_at = NOW()
WHERE id = $1
RETURNING
    id,
    user_id,
    student_name,
    grade,
    exam_date,
    overall_score,
    listening_score,
    reading_score,
    writing_score,
    speaking_score,
    is_winner,
    is_published,
    created_at,
    updated_at;

-- name: DeleteIELTSResult :execrows
DELETE FROM ielts_leaderboard
WHERE id = $1;

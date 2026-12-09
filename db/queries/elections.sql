-- name: CreateElection :one
INSERT INTO elections(title, description, starts_at, ends_at)
VALUES ($1, $2, $3, $4)
RETURNING
    id,
    title,
    description,
    status,
    starts_at,
    ends_at,
    created_at,
    updated_at;

-- name: GetElectionByID :one
SELECT
    id,
    title,
    description,
    status,
    starts_at,
    ends_at,
    created_at,
    updated_at
FROM elections
WHERE id = $1 LIMIT 1;

-- name: ListElections :many
SELECT
    id,
    title,
    description,
    status,
    starts_at,
    ends_at,
    created_at,
    updated_at
FROM elections
ORDER BY starts_at DESC, id DESC;

-- name: UpdateElectionStatus :one
UPDATE elections
SET
    status = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING
    id,
    title,
    description,
    status,
    starts_at,
    ends_at,
    created_at,
    updated_at;

-- name: DeleteElection :execrows
DELETE FROM elections
WHERE id = $1;

-- name: CreateCandidate :one
INSERT INTO election_candidates(election_id, user_id, full_name, grade, slogan, manifesto)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING
    id,
    election_id,
    user_id,
    full_name,
    grade,
    slogan,
    manifesto,
    created_at,
    updated_at;

-- name: ListCandidatesByElection :many
SELECT
    id,
    election_id,
    user_id,
    full_name,
    grade,
    slogan,
    manifesto,
    created_at,
    updated_at
FROM election_candidates
WHERE election_id = $1
ORDER BY full_name ASC, id ASC;

-- name: DeleteCandidate :execrows
DELETE FROM election_candidates
WHERE id = $1
    AND election_id = $2;

-- name: CastVote :one
INSERT INTO election_votes(election_id, candidate_id, user_id)
SELECT c.election_id, c.id, @user_id::bigint
FROM election_candidates c
JOIN elections e ON e.id = c.election_id
WHERE c.id = @candidate_id
    AND c.election_id = @election_id
    AND e.status = 'active'
    AND NOW() BETWEEN e.starts_at AND e.ends_at
RETURNING
    id,
    election_id,
    candidate_id,
    user_id,
    created_at;

-- name: HasUserVoted :one
SELECT EXISTS (
    SELECT 1
    FROM election_votes
    WHERE election_id = $1
        AND user_id = $2
);

-- name: GetElectionResults :many
SELECT
    c.id,
    c.full_name,
    c.grade,
    c.slogan,
    COUNT(v.id) AS votes
FROM election_candidates c
LEFT JOIN election_votes v ON v.candidate_id = c.id
WHERE c.election_id = $1
GROUP BY c.id
ORDER BY votes DESC, c.full_name ASC;

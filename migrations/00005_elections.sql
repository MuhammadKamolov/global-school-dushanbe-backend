-- +goose Up
CREATE TABLE elections(
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'upcoming' CHECK(status IN ('upcoming', 'active', 'finished')),
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL CHECK (ends_at > starts_at),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE election_candidates(
    id BIGSERIAL PRIMARY KEY,
    election_id BIGINT NOT NULL REFERENCES elections(id) ON DELETE CASCADE,
    user_id BIGINT NULL REFERENCES users(id) ON DELETE SET NULL,
    full_name VARCHAR(255) NOT NULL,
    grade VARCHAR(32) NOT NULL,
    slogan VARCHAR(255) NULL,
    manifesto TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(election_id, user_id),
    UNIQUE(id, election_id)
);

CREATE TABLE election_votes(
    id BIGSERIAL PRIMARY KEY,
    election_id BIGINT NOT NULL REFERENCES elections(id) ON DELETE CASCADE,
    candidate_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(election_id, user_id),
    FOREIGN KEY (candidate_id, election_id) REFERENCES election_candidates(id, election_id) ON DELETE CASCADE
);

CREATE INDEX idx_election_votes_candidate_id ON election_votes (candidate_id);

-- +goose Down
DROP TABLE IF EXISTS election_votes;
DROP TABLE IF EXISTS election_candidates;
DROP TABLE IF EXISTS elections;

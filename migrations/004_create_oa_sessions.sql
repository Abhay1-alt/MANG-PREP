-- +goose Up
CREATE TYPE oa_session_status AS ENUM ('in_progress', 'completed', 'expired');

CREATE TABLE oa_sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL DEFAULT 'OA Session',
    duration_minutes INT NOT NULL DEFAULT 60,
    problem_ids UUID[] NOT NULL DEFAULT '{}',
    status oa_session_status NOT NULL DEFAULT 'in_progress',
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_oa_sessions_user_id ON oa_sessions(user_id);
CREATE INDEX idx_oa_sessions_status ON oa_sessions(status);

CREATE TABLE oa_results (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id UUID NOT NULL REFERENCES oa_sessions(id) ON DELETE CASCADE,
    problem_id UUID NOT NULL REFERENCES problems(id) ON DELETE CASCADE,
    submission_id UUID REFERENCES submissions(id) ON DELETE SET NULL,
    score INT NOT NULL DEFAULT 0,
    solved_at TIMESTAMPTZ,
    UNIQUE(session_id, problem_id)
);

CREATE INDEX idx_oa_results_session_id ON oa_results(session_id);

-- +goose Down
DROP TABLE IF EXISTS oa_results;
DROP TABLE IF EXISTS oa_sessions;
DROP TYPE IF EXISTS oa_session_status;

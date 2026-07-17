-- +goose Up
CREATE TYPE mock_queue_status AS ENUM ('waiting', 'matched', 'expired', 'cancelled');
CREATE TYPE mock_session_status AS ENUM ('pending', 'active', 'completed', 'cancelled');
CREATE TYPE preferred_role AS ENUM ('interviewer', 'interviewee', 'any');

CREATE TABLE mock_queue (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    preferred_role preferred_role NOT NULL DEFAULT 'any',
    difficulty_pref difficulty NOT NULL DEFAULT 'medium',
    topics TEXT[] NOT NULL DEFAULT '{}',
    status mock_queue_status NOT NULL DEFAULT 'waiting',
    queued_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    matched_at TIMESTAMPTZ
);

CREATE INDEX idx_mock_queue_status ON mock_queue(status);
CREATE INDEX idx_mock_queue_user_id ON mock_queue(user_id);

CREATE TABLE mock_sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    interviewer_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    interviewee_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    problem_id UUID NOT NULL REFERENCES problems(id) ON DELETE CASCADE,
    room_code VARCHAR(12) NOT NULL UNIQUE,
    status mock_session_status NOT NULL DEFAULT 'pending',
    scheduled_at TIMESTAMPTZ,
    started_at TIMESTAMPTZ,
    ended_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_mock_sessions_room_code ON mock_sessions(room_code);
CREATE INDEX idx_mock_sessions_interviewer ON mock_sessions(interviewer_id);
CREATE INDEX idx_mock_sessions_interviewee ON mock_sessions(interviewee_id);
CREATE INDEX idx_mock_sessions_status ON mock_sessions(status);

CREATE TABLE mock_feedback (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id UUID NOT NULL REFERENCES mock_sessions(id) ON DELETE CASCADE,
    from_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    to_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    communication_score INT NOT NULL CHECK (communication_score BETWEEN 1 AND 5),
    problem_solving_score INT NOT NULL CHECK (problem_solving_score BETWEEN 1 AND 5),
    code_quality_score INT NOT NULL CHECK (code_quality_score BETWEEN 1 AND 5),
    overall_score INT NOT NULL CHECK (overall_score BETWEEN 1 AND 5),
    comments TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(session_id, from_user_id)
);

CREATE INDEX idx_mock_feedback_session_id ON mock_feedback(session_id);
CREATE INDEX idx_mock_feedback_to_user ON mock_feedback(to_user_id);

-- +goose Down
DROP TABLE IF EXISTS mock_feedback;
DROP TABLE IF EXISTS mock_sessions;
DROP TABLE IF EXISTS mock_queue;
DROP TYPE IF EXISTS preferred_role;
DROP TYPE IF EXISTS mock_session_status;
DROP TYPE IF EXISTS mock_queue_status;

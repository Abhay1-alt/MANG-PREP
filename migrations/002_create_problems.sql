-- +goose Up
CREATE TYPE difficulty AS ENUM ('easy', 'medium', 'hard');

CREATE TABLE problems (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL UNIQUE,
    description TEXT NOT NULL,
    difficulty difficulty NOT NULL DEFAULT 'medium',
    tags TEXT[] NOT NULL DEFAULT '{}',
    constraints TEXT NOT NULL DEFAULT '',
    starter_code JSONB NOT NULL DEFAULT '{}',
    editorial TEXT NOT NULL DEFAULT '',
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_problems_slug ON problems(slug);
CREATE INDEX idx_problems_difficulty ON problems(difficulty);

CREATE TABLE test_cases (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    problem_id UUID NOT NULL REFERENCES problems(id) ON DELETE CASCADE,
    input TEXT NOT NULL,
    expected_output TEXT NOT NULL,
    is_hidden BOOLEAN NOT NULL DEFAULT false,
    order_index INT NOT NULL DEFAULT 0
);

CREATE INDEX idx_test_cases_problem_id ON test_cases(problem_id);

-- +goose Down
DROP TABLE IF EXISTS test_cases;
DROP TABLE IF EXISTS problems;
DROP TYPE IF EXISTS difficulty;

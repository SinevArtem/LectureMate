CREATE TABLE IF NOT EXISTS lecturemate_accounts (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username text NOT NULL UNIQUE,
    password_hash bytea NOT NULL CHECK (octet_length(password_hash) = 48)
);

CREATE TABLE IF NOT EXISTS lecturemate_sessions (
    token_hash bytea PRIMARY KEY CHECK (octet_length(token_hash) = 32),
    account_id bigint NOT NULL REFERENCES lecturemate_accounts(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS lecturemate_sessions_expiry ON lecturemate_sessions (expires_at);

CREATE TABLE IF NOT EXISTS lecturemate_solves (
    account_id bigint NOT NULL REFERENCES lecturemate_accounts(id) ON DELETE CASCADE,
    task_id text NOT NULL REFERENCES quadratic_equations(id),
    points smallint NOT NULL CHECK (points BETWEEN 1 AND 3),
    solved_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, task_id)
);
CREATE INDEX IF NOT EXISTS lecturemate_solves_recent
    ON lecturemate_solves (account_id, solved_at DESC, task_id);

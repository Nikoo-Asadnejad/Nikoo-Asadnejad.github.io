ALTER TABLE auth_sessions ADD COLUMN idle_until timestamptz NOT NULL DEFAULT (now()+interval '24 hours');
CREATE TABLE auth_refresh_tokens(hash text PRIMARY KEY,session_id uuid NOT NULL REFERENCES auth_sessions(id) ON DELETE CASCADE,created_at timestamptz NOT NULL,consumed_at timestamptz);
CREATE INDEX refresh_tokens_session ON auth_refresh_tokens(session_id);

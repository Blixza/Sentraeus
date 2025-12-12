CREATE INDEX IF NOT EXISTS idx_users_created_at 
    ON auth.users(created_at);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id 
    ON auth.sessions(user_id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_sessions_token 
    ON auth.sessions(session_token);

CREATE INDEX IF NOT EXISTS idx_sessions_created_at 
    ON auth.sessions(created_at);
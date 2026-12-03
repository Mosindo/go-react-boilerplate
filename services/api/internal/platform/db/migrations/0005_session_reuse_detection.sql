-- Keep the previous refresh token hash so that a replayed (stolen) token
-- revokes the whole session.
ALTER TABLE sessions ADD COLUMN previous_token_hash TEXT NULL;
CREATE INDEX sessions_previous_token_hash_idx ON sessions (previous_token_hash) WHERE previous_token_hash IS NOT NULL;

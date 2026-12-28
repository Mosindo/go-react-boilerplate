-- The refresh token replaced by the last rotation. It stays usable until its
-- successor is used, so that losing the response of a refresh (network cut,
-- app killed) does not sign anyone out.
ALTER TABLE sessions ADD COLUMN previous_token_hash TEXT NULL;
CREATE UNIQUE INDEX sessions_previous_token_hash_key ON sessions (previous_token_hash);

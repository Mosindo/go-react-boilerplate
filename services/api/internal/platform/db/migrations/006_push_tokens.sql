-- Expo push token of the device behind a session. Pushes go only to active
-- sessions, so signing out, a password reset or a ban stops them at once, and
-- the row disappears with the session.
CREATE TABLE push_tokens (
  session_id UUID PRIMARY KEY REFERENCES sessions(id) ON DELETE CASCADE,
  token TEXT NOT NULL CHECK (char_length(token) BETWEEN 1 AND 255),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- A device belongs to the last account signed in on it.
CREATE UNIQUE INDEX push_tokens_token_key ON push_tokens (token);

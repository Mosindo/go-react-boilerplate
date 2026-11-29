-- Account recovery codes. Only an HMAC of the code is stored; codes are short
-- lived and attempt-limited.
CREATE TABLE IF NOT EXISTS password_resets (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  code_hash TEXT NOT NULL,
  attempts SMALLINT NOT NULL DEFAULT 0,
  expires_at TIMESTAMPTZ NOT NULL,
  used_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_password_resets_user_created_at
  ON password_resets (user_id, created_at DESC);

-- Notification listing filtered by type (e.g. unread match notifications).
CREATE INDEX IF NOT EXISTS idx_notifications_user_type_created_at
  ON notifications (user_id, type, created_at DESC);

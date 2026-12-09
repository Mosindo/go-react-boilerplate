-- Blocking removes the match and its conversation. Reports therefore keep a
-- snapshot of the most recent messages exchanged so moderators can review
-- harassment after the conversation is gone.
ALTER TABLE reports ADD COLUMN IF NOT EXISTS evidence JSONB NOT NULL DEFAULT '[]'::jsonb;

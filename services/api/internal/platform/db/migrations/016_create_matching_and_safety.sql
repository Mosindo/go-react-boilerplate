CREATE TABLE IF NOT EXISTS swipes (
  swiper_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  target_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  action TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (swiper_user_id, target_user_id),
  CONSTRAINT chk_swipes_action CHECK (action IN ('like', 'pass')),
  CONSTRAINT chk_swipes_not_self CHECK (swiper_user_id <> target_user_id)
);

-- "Who liked me" lookups (reciprocity check + discovery ranking).
CREATE INDEX IF NOT EXISTS idx_swipes_target_swiper
  ON swipes (target_user_id, swiper_user_id)
  WHERE action = 'like';

CREATE TABLE IF NOT EXISTS matches (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  -- user_a_id < user_b_id: one row per pair, enforced by the CHECK + UNIQUE below.
  user_a_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  user_b_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  unmatched_at TIMESTAMPTZ NULL,
  unmatched_by_user_id UUID NULL REFERENCES users(id) ON DELETE SET NULL,
  CONSTRAINT chk_matches_ordered CHECK (user_a_id < user_b_id),
  CONSTRAINT uq_matches_pair UNIQUE (user_a_id, user_b_id)
);

CREATE INDEX IF NOT EXISTS idx_matches_user_b
  ON matches (user_b_id, created_at DESC);

-- Conversations now belong to a match. Legacy direct conversations created
-- without a match are not reachable in the dating product: remove them.
ALTER TABLE conversations
  ADD COLUMN IF NOT EXISTS match_id UUID NULL;

DELETE FROM conversations WHERE match_id IS NULL;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'fk_conversations_match_id') THEN
    ALTER TABLE conversations
      ADD CONSTRAINT fk_conversations_match_id
      FOREIGN KEY (match_id) REFERENCES matches(id) ON DELETE CASCADE;
  END IF;
END $$;

CREATE UNIQUE INDEX IF NOT EXISTS idx_conversations_match_id
  ON conversations (match_id);

ALTER TABLE conversations DROP COLUMN IF EXISTS direct_key;
ALTER TABLE conversations DROP COLUMN IF EXISTS title;
ALTER TABLE conversations DROP COLUMN IF EXISTS archived_at;

-- Per-participant "delete conversation for me": messages older than
-- cleared_at are hidden for that participant only.
ALTER TABLE conversation_participants
  ADD COLUMN IF NOT EXISTS cleared_at TIMESTAMPTZ NULL;

CREATE INDEX IF NOT EXISTS idx_conversation_participants_conversation_user
  ON conversation_participants (conversation_id, user_id);

ALTER TABLE messages DROP COLUMN IF EXISTS recipient_user_id;
DROP INDEX IF EXISTS idx_messages_pair_created_at;
DROP INDEX IF EXISTS idx_messages_recipient_created_at;

ALTER TABLE messages ALTER COLUMN conversation_id SET NOT NULL;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'chk_messages_content_length') THEN
    ALTER TABLE messages
      ADD CONSTRAINT chk_messages_content_length CHECK (char_length(content) BETWEEN 1 AND 2000);
  END IF;
END $$;

CREATE TABLE IF NOT EXISTS blocks (
  blocker_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  blocked_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (blocker_user_id, blocked_user_id),
  CONSTRAINT chk_blocks_not_self CHECK (blocker_user_id <> blocked_user_id)
);

CREATE INDEX IF NOT EXISTS idx_blocks_blocked_blocker
  ON blocks (blocked_user_id, blocker_user_id);

CREATE TABLE IF NOT EXISTS reports (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  -- SET NULL keeps the moderation record when an account is deleted.
  reporter_user_id UUID NULL REFERENCES users(id) ON DELETE SET NULL,
  reported_user_id UUID NULL REFERENCES users(id) ON DELETE SET NULL,
  reason TEXT NOT NULL,
  details TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'open',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  reviewed_at TIMESTAMPTZ NULL,
  CONSTRAINT chk_reports_reason CHECK (reason IN ('fake_profile', 'inappropriate_content', 'harassment', 'spam', 'underage', 'other')),
  CONSTRAINT chk_reports_status CHECK (status IN ('open', 'reviewed', 'dismissed', 'actioned')),
  CONSTRAINT chk_reports_details CHECK (char_length(details) <= 1000)
);

CREATE INDEX IF NOT EXISTS idx_reports_status_created_at
  ON reports (status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_reports_reported_user
  ON reports (reported_user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS password_reset_tokens (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  code_hash TEXT NOT NULL,
  attempts SMALLINT NOT NULL DEFAULT 0,
  expires_at TIMESTAMPTZ NOT NULL,
  used_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_user_created
  ON password_reset_tokens (user_id, created_at DESC);

-- Notifications may carry a navigation target (conversation, match).
CREATE INDEX IF NOT EXISTS idx_notifications_user_type_unread_conversation
  ON notifications (user_id, type, (data->>'conversationId'))
  WHERE is_read = FALSE;

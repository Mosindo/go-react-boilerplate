-- One decision per (liker, liked) pair: the primary key makes duplicate likes
-- impossible and lets discovery exclude already-handled profiles cheaply.
CREATE TABLE IF NOT EXISTS likes (
  liker_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  liked_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  action TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (liker_user_id, liked_user_id),
  CONSTRAINT chk_likes_action CHECK (action IN ('like', 'pass')),
  CONSTRAINT chk_likes_not_self CHECK (liker_user_id <> liked_user_id)
);

CREATE INDEX IF NOT EXISTS idx_likes_liked_action_created_at
  ON likes (liked_user_id, action, created_at DESC);

-- A match is stored once per pair with user_a_id < user_b_id, so (A,B) and (B,A)
-- can never coexist. Each match owns exactly one conversation; deleting the
-- conversation (unmatch / block / account deletion) removes the match.
CREATE TABLE IF NOT EXISTS matches (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_a_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  user_b_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  conversation_id UUID NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT chk_matches_ordered CHECK (user_a_id < user_b_id),
  CONSTRAINT uq_matches_pair UNIQUE (user_a_id, user_b_id),
  CONSTRAINT uq_matches_conversation UNIQUE (conversation_id)
);

CREATE INDEX IF NOT EXISTS idx_matches_user_a_created_at
  ON matches (user_a_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_matches_user_b_created_at
  ON matches (user_b_id, created_at DESC);

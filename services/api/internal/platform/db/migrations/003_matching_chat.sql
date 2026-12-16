-- Swipes (like / pass), reciprocal matches and match-scoped messages.
CREATE TABLE swipes (
  swiper_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  target_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  direction TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (swiper_id, target_id),
  CONSTRAINT swipes_direction_valid CHECK (direction IN ('like', 'pass')),
  CONSTRAINT swipes_not_self CHECK (swiper_id <> target_id)
);

-- Reverse lookup: "did target already like me?"
CREATE INDEX swipes_target_likes_idx ON swipes (target_id, swiper_id) WHERE direction = 'like';

CREATE TABLE matches (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_a_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  user_b_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  last_activity_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  -- Canonical ordering guarantees a single row per pair.
  CONSTRAINT matches_ordered_pair CHECK (user_a_id < user_b_id),
  CONSTRAINT matches_pair_key UNIQUE (user_a_id, user_b_id)
);

CREATE INDEX matches_user_a_activity_idx ON matches (user_a_id, last_activity_at DESC, id DESC);
CREATE INDEX matches_user_b_activity_idx ON matches (user_b_id, last_activity_at DESC, id DESC);

CREATE TABLE messages (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  match_id UUID NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
  sender_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  recipient_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  body TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  read_at TIMESTAMPTZ NULL,
  CONSTRAINT messages_body_length CHECK (char_length(body) BETWEEN 1 AND 1000),
  CONSTRAINT messages_not_self CHECK (sender_id <> recipient_id)
);

CREATE INDEX messages_match_created_idx ON messages (match_id, created_at DESC, id DESC);
CREATE INDEX messages_unread_idx ON messages (recipient_id, match_id) WHERE read_at IS NULL;

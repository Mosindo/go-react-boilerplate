-- Moderation hold, separate from the user's own "pause" switch
-- (profiles.is_visible): only a moderator can lift it.
ALTER TABLE profiles ADD COLUMN moderation_hidden_at TIMESTAMPTZ NULL;

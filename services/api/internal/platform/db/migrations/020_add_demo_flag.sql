-- Demo accounts created by `cmd/seed` are flagged so they can be labelled in
-- the UI ("Profil de démonstration") and purged in one statement. They can
-- never be mistaken for real members.
ALTER TABLE users
  ADD COLUMN IF NOT EXISTS is_demo BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX IF NOT EXISTS idx_users_is_demo
  ON users (is_demo)
  WHERE is_demo = TRUE;

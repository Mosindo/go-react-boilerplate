-- Emails of banned accounts, so that a ban survives the deletion of the
-- account. Only a SHA-256 hash is kept: it answers "is this email banned?"
-- without storing the address of someone who no longer has an account.
CREATE TABLE banned_emails (
  email_hash TEXT PRIMARY KEY CHECK (email_hash ~ '^[0-9a-f]{64}$'),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Removes tables left behind by the original go-react-saas boilerplate
-- (multi-tenant SaaS, billing, posts). Each statement is guarded so a fresh
-- database is untouched. Legacy chat tables are dropped only when they still
-- have their old shape (direct_key / recipient_user_id columns).

DROP TABLE IF EXISTS subscriptions CASCADE;
DROP TABLE IF EXISTS votes CASCADE;
DROP TABLE IF EXISTS comments CASCADE;
DROP TABLE IF EXISTS posts CASCADE;
DROP TABLE IF EXISTS files CASCADE;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'messages' AND column_name = 'recipient_user_id'
  ) THEN
    DROP TABLE messages CASCADE;
  END IF;

  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'conversations' AND column_name = 'direct_key'
  ) THEN
    DROP TABLE IF EXISTS conversation_participants CASCADE;
    DROP TABLE conversations CASCADE;
  END IF;

  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'notifications' AND column_name = 'title'
  ) THEN
    DROP TABLE notifications CASCADE;
  END IF;

  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'users' AND column_name = 'organization_id'
  ) THEN
    ALTER TABLE users DROP COLUMN organization_id;
    ALTER TABLE users DROP COLUMN IF EXISTS display_name;
    ALTER TABLE users DROP COLUMN IF EXISTS bio;
  END IF;
END $$;

DROP TABLE IF EXISTS organizations CASCADE;

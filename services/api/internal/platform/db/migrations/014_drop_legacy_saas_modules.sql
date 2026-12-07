-- The dating product is 100% free and does not use the generic feed modules
-- inherited from the boilerplate. Drop their tables so no dead data remains.
DROP TABLE IF EXISTS subscriptions;
DROP TABLE IF EXISTS votes;
DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS files;

-- Unused legacy columns: profile data now lives in the profiles table.
ALTER TABLE users DROP COLUMN IF EXISTS display_name;
ALTER TABLE users DROP COLUMN IF EXISTS bio;

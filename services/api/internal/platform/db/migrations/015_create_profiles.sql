ALTER TABLE users
  ADD COLUMN IF NOT EXISTS is_demo BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE users
  ADD COLUMN IF NOT EXISTS last_active_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

CREATE TABLE IF NOT EXISTS profiles (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  first_name TEXT NOT NULL CHECK (char_length(first_name) BETWEEN 1 AND 40),
  birthdate DATE NOT NULL,
  gender TEXT NOT NULL CHECK (gender IN ('woman', 'man', 'nonbinary')),
  bio TEXT NOT NULL DEFAULT '' CHECK (char_length(bio) <= 500),
  job_title TEXT NOT NULL DEFAULT '' CHECK (char_length(job_title) <= 80),
  city TEXT NOT NULL DEFAULT '' CHECK (char_length(city) <= 80),
  -- Coordinates are rounded server-side (~1 km) and never returned to other users.
  latitude DOUBLE PRECISION NULL CHECK (latitude BETWEEN -90 AND 90),
  longitude DOUBLE PRECISION NULL CHECK (longitude BETWEEN -180 AND 180),
  location_updated_at TIMESTAMPTZ NULL,
  is_visible BOOLEAN NOT NULL DEFAULT TRUE,
  show_distance BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT chk_profiles_location_pair CHECK ((latitude IS NULL) = (longitude IS NULL))
);

CREATE INDEX IF NOT EXISTS idx_profiles_visible_gender_birthdate
  ON profiles (gender, birthdate)
  WHERE is_visible;

CREATE INDEX IF NOT EXISTS idx_profiles_location
  ON profiles (latitude, longitude)
  WHERE latitude IS NOT NULL;

CREATE TABLE IF NOT EXISTS preferences (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  interested_in TEXT[] NOT NULL DEFAULT ARRAY['woman', 'man', 'nonbinary']::TEXT[],
  min_age SMALLINT NOT NULL DEFAULT 18,
  max_age SMALLINT NOT NULL DEFAULT 99,
  max_distance_km SMALLINT NOT NULL DEFAULT 50,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT chk_preferences_interested_in CHECK (
    cardinality(interested_in) BETWEEN 1 AND 3
    AND interested_in <@ ARRAY['woman', 'man', 'nonbinary']::TEXT[]
  ),
  CONSTRAINT chk_preferences_ages CHECK (min_age >= 18 AND max_age <= 99 AND min_age <= max_age),
  CONSTRAINT chk_preferences_distance CHECK (max_distance_km BETWEEN 1 AND 500)
);

CREATE TABLE IF NOT EXISTS interests (
  id SMALLSERIAL PRIMARY KEY,
  slug TEXT NOT NULL UNIQUE,
  label TEXT NOT NULL,
  category TEXT NOT NULL
);

INSERT INTO interests (slug, label, category) VALUES
  ('hiking', 'Randonnée', 'Sport & plein air'),
  ('running', 'Course à pied', 'Sport & plein air'),
  ('yoga', 'Yoga', 'Sport & plein air'),
  ('climbing', 'Escalade', 'Sport & plein air'),
  ('cycling', 'Vélo', 'Sport & plein air'),
  ('swimming', 'Natation', 'Sport & plein air'),
  ('football', 'Football', 'Sport & plein air'),
  ('dance', 'Danse', 'Sport & plein air'),
  ('cooking', 'Cuisine', 'Art de vivre'),
  ('wine', 'Vin', 'Art de vivre'),
  ('coffee', 'Café', 'Art de vivre'),
  ('brunch', 'Brunch', 'Art de vivre'),
  ('gardening', 'Jardinage', 'Art de vivre'),
  ('travel', 'Voyages', 'Art de vivre'),
  ('animals', 'Animaux', 'Art de vivre'),
  ('volunteering', 'Bénévolat', 'Art de vivre'),
  ('cinema', 'Cinéma', 'Culture'),
  ('series', 'Séries', 'Culture'),
  ('reading', 'Lecture', 'Culture'),
  ('theatre', 'Théâtre', 'Culture'),
  ('museums', 'Musées', 'Culture'),
  ('photography', 'Photographie', 'Culture'),
  ('painting', 'Peinture', 'Culture'),
  ('writing', 'Écriture', 'Culture'),
  ('concerts', 'Concerts', 'Musique'),
  ('jazz', 'Jazz', 'Musique'),
  ('electro', 'Électro', 'Musique'),
  ('rock', 'Rock', 'Musique'),
  ('hiphop', 'Hip-hop', 'Musique'),
  ('classical', 'Classique', 'Musique'),
  ('instrument', 'Jouer d''un instrument', 'Musique'),
  ('videogames', 'Jeux vidéo', 'Loisirs'),
  ('boardgames', 'Jeux de société', 'Loisirs'),
  ('tech', 'Tech', 'Loisirs'),
  ('science', 'Sciences', 'Loisirs'),
  ('fashion', 'Mode', 'Loisirs'),
  ('meditation', 'Méditation', 'Loisirs'),
  ('languages', 'Langues', 'Loisirs')
ON CONFLICT (slug) DO NOTHING;

CREATE TABLE IF NOT EXISTS user_interests (
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  interest_id SMALLINT NOT NULL REFERENCES interests(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (user_id, interest_id)
);

CREATE INDEX IF NOT EXISTS idx_user_interests_interest
  ON user_interests (interest_id, user_id);

CREATE TABLE IF NOT EXISTS photos (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  storage_key TEXT NOT NULL UNIQUE,
  mime_type TEXT NOT NULL CHECK (mime_type IN ('image/jpeg')),
  size_bytes INTEGER NOT NULL CHECK (size_bytes > 0),
  width INTEGER NOT NULL CHECK (width > 0),
  height INTEGER NOT NULL CHECK (height > 0),
  position SMALLINT NOT NULL CHECK (position BETWEEN 0 AND 5),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT uq_photos_user_position UNIQUE (user_id, position) DEFERRABLE INITIALLY IMMEDIATE
);

CREATE INDEX IF NOT EXISTS idx_photos_user_created_at
  ON photos (user_id, created_at DESC);

-- Great-circle distance in kilometres (haversine).
CREATE OR REPLACE FUNCTION distance_km(lat1 DOUBLE PRECISION, lng1 DOUBLE PRECISION, lat2 DOUBLE PRECISION, lng2 DOUBLE PRECISION)
RETURNS DOUBLE PRECISION
LANGUAGE sql
IMMUTABLE
PARALLEL SAFE
AS $$
  SELECT 12742 * asin(LEAST(1, sqrt(
    power(sin(radians(lat2 - lat1) / 2), 2)
    + cos(radians(lat1)) * cos(radians(lat2)) * power(sin(radians(lng2 - lng1) / 2), 2)
  )))
$$;

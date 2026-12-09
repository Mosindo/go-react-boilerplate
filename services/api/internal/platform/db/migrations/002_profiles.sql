CREATE TABLE IF NOT EXISTS profiles (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  first_name TEXT NOT NULL CHECK (char_length(first_name) BETWEEN 1 AND 40),
  birthdate DATE NOT NULL,
  gender TEXT NOT NULL CHECK (gender IN ('woman', 'man', 'nonbinary')),
  bio TEXT NOT NULL DEFAULT '' CHECK (char_length(bio) <= 500),
  job_title TEXT NOT NULL DEFAULT '' CHECK (char_length(job_title) <= 80),
  city TEXT NOT NULL DEFAULT '' CHECK (char_length(city) <= 80),
  -- Coordinates are snapped to a ~1 km grid by the API before storage; exact
  -- device positions are never persisted.
  latitude DOUBLE PRECISION NULL CHECK (latitude BETWEEN -90 AND 90),
  longitude DOUBLE PRECISION NULL CHECK (longitude BETWEEN -180 AND 180),
  location_updated_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT chk_profiles_location_pair CHECK ((latitude IS NULL) = (longitude IS NULL))
);

CREATE INDEX IF NOT EXISTS idx_profiles_gender_birthdate ON profiles (gender, birthdate);
CREATE INDEX IF NOT EXISTS idx_profiles_location ON profiles (latitude, longitude) WHERE latitude IS NOT NULL;

CREATE TABLE IF NOT EXISTS preferences (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  interested_in TEXT[] NOT NULL DEFAULT '{}'
    CHECK (interested_in <@ ARRAY['woman', 'man', 'nonbinary']::TEXT[]),
  age_min SMALLINT NOT NULL DEFAULT 18 CHECK (age_min >= 18),
  age_max SMALLINT NOT NULL DEFAULT 99 CHECK (age_max <= 99),
  max_distance_km SMALLINT NOT NULL DEFAULT 50 CHECK (max_distance_km BETWEEN 1 AND 500),
  is_discoverable BOOLEAN NOT NULL DEFAULT TRUE,
  show_distance BOOLEAN NOT NULL DEFAULT TRUE,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT chk_preferences_age_range CHECK (age_min <= age_max)
);

CREATE TABLE IF NOT EXISTS interests (
  slug TEXT PRIMARY KEY CHECK (slug ~ '^[a-z0-9-]{2,32}$'),
  label TEXT NOT NULL,
  sort_order SMALLINT NOT NULL DEFAULT 0
);

INSERT INTO interests (slug, label, sort_order) VALUES
  ('travel', 'Voyages', 1),
  ('hiking', 'Randonnée', 2),
  ('cooking', 'Cuisine', 3),
  ('music', 'Musique', 4),
  ('concerts', 'Concerts', 5),
  ('cinema', 'Cinéma', 6),
  ('series', 'Séries', 7),
  ('reading', 'Lecture', 8),
  ('art', 'Art', 9),
  ('photography', 'Photo', 10),
  ('running', 'Course à pied', 11),
  ('yoga', 'Yoga', 12),
  ('fitness', 'Sport en salle', 13),
  ('cycling', 'Vélo', 14),
  ('swimming', 'Natation', 15),
  ('football', 'Football', 16),
  ('climbing', 'Escalade', 17),
  ('dance', 'Danse', 18),
  ('gaming', 'Jeux vidéo', 19),
  ('board-games', 'Jeux de société', 20),
  ('coffee', 'Café', 21),
  ('wine', 'Vin', 22),
  ('brunch', 'Brunch', 23),
  ('animals', 'Animaux', 24),
  ('nature', 'Nature', 25),
  ('tech', 'Tech', 26),
  ('fashion', 'Mode', 27),
  ('theatre', 'Théâtre', 28),
  ('volunteering', 'Bénévolat', 29),
  ('languages', 'Langues', 30)
ON CONFLICT (slug) DO UPDATE SET label = EXCLUDED.label, sort_order = EXCLUDED.sort_order;

CREATE TABLE IF NOT EXISTS user_interests (
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  interest_slug TEXT NOT NULL REFERENCES interests(slug) ON DELETE CASCADE,
  PRIMARY KEY (user_id, interest_slug)
);

CREATE INDEX IF NOT EXISTS idx_user_interests_slug ON user_interests (interest_slug, user_id);

CREATE TABLE IF NOT EXISTS photos (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  storage_key TEXT NOT NULL UNIQUE,
  position SMALLINT NOT NULL CHECK (position BETWEEN 0 AND 5),
  width INTEGER NOT NULL CHECK (width > 0),
  height INTEGER NOT NULL CHECK (height > 0),
  size_bytes INTEGER NOT NULL CHECK (size_bytes > 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT uq_photos_user_position UNIQUE (user_id, position) DEFERRABLE INITIALLY IMMEDIATE
);

CREATE INDEX IF NOT EXISTS idx_photos_user_created_at ON photos (user_id, created_at DESC);

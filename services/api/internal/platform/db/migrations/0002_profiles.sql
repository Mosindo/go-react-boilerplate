-- Dating profiles, search preferences, interests and photos.
CREATE TABLE profiles (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  first_name TEXT NOT NULL CHECK (char_length(first_name) BETWEEN 1 AND 40),
  birthdate DATE NOT NULL,
  gender TEXT NOT NULL CHECK (gender IN ('woman', 'man', 'nonbinary')),
  bio TEXT NOT NULL DEFAULT '' CHECK (char_length(bio) <= 500),
  city TEXT NULL CHECK (char_length(city) <= 80),
  -- Coordinates are rounded server-side (~1 km) before being stored and are never returned to other users.
  latitude DOUBLE PRECISION NULL CHECK (latitude BETWEEN -90 AND 90),
  longitude DOUBLE PRECISION NULL CHECK (longitude BETWEEN -180 AND 180),
  location_updated_at TIMESTAMPTZ NULL,
  is_discoverable BOOLEAN NOT NULL DEFAULT TRUE,
  show_distance BOOLEAN NOT NULL DEFAULT TRUE,
  last_active_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT profiles_location_pair CHECK ((latitude IS NULL) = (longitude IS NULL))
);

CREATE INDEX profiles_discovery_idx ON profiles (gender, birthdate) WHERE is_discoverable;
CREATE INDEX profiles_geo_idx ON profiles (latitude, longitude) WHERE is_discoverable AND latitude IS NOT NULL;

CREATE TABLE preferences (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  interested_in TEXT[] NOT NULL CHECK (
    cardinality(interested_in) BETWEEN 1 AND 3
    AND interested_in <@ ARRAY['woman', 'man', 'nonbinary']::TEXT[]
  ),
  min_age SMALLINT NOT NULL DEFAULT 18 CHECK (min_age BETWEEN 18 AND 99),
  max_age SMALLINT NOT NULL DEFAULT 99 CHECK (max_age BETWEEN 18 AND 99),
  max_distance_km SMALLINT NOT NULL DEFAULT 50 CHECK (max_distance_km BETWEEN 1 AND 500),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT preferences_age_range CHECK (min_age <= max_age)
);

CREATE TABLE interests (
  id SMALLSERIAL PRIMARY KEY,
  slug TEXT NOT NULL UNIQUE,
  label TEXT NOT NULL
);

INSERT INTO interests (slug, label) VALUES
  ('travel', 'Voyages'),
  ('cooking', 'Cuisine'),
  ('music', 'Musique'),
  ('concerts', 'Concerts'),
  ('cinema', 'Cinéma'),
  ('series', 'Séries'),
  ('reading', 'Lecture'),
  ('writing', 'Écriture'),
  ('art', 'Art'),
  ('photography', 'Photographie'),
  ('design', 'Design'),
  ('theatre', 'Théâtre'),
  ('dance', 'Danse'),
  ('running', 'Course à pied'),
  ('hiking', 'Randonnée'),
  ('climbing', 'Escalade'),
  ('cycling', 'Vélo'),
  ('yoga', 'Yoga'),
  ('fitness', 'Sport en salle'),
  ('swimming', 'Natation'),
  ('football', 'Football'),
  ('tennis', 'Tennis'),
  ('surf', 'Surf'),
  ('ski', 'Ski'),
  ('gaming', 'Jeux vidéo'),
  ('board-games', 'Jeux de société'),
  ('tech', 'Tech'),
  ('science', 'Sciences'),
  ('languages', 'Langues'),
  ('volunteering', 'Bénévolat'),
  ('nature', 'Nature'),
  ('gardening', 'Jardinage'),
  ('animals', 'Animaux'),
  ('wine', 'Vin'),
  ('coffee', 'Café'),
  ('brunch', 'Brunch'),
  ('meditation', 'Méditation'),
  ('fashion', 'Mode'),
  ('podcasts', 'Podcasts'),
  ('museums', 'Musées')
ON CONFLICT (slug) DO NOTHING;

CREATE TABLE user_interests (
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  interest_id SMALLINT NOT NULL REFERENCES interests(id) ON DELETE CASCADE,
  PRIMARY KEY (user_id, interest_id)
);

CREATE INDEX user_interests_interest_idx ON user_interests (interest_id);

CREATE TABLE photos (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  storage_key TEXT NOT NULL UNIQUE,
  mime_type TEXT NOT NULL CHECK (mime_type IN ('image/jpeg')),
  size_bytes INTEGER NOT NULL CHECK (size_bytes > 0),
  width INTEGER NOT NULL CHECK (width > 0),
  height INTEGER NOT NULL CHECK (height > 0),
  -- position 0 is the main photo.
  position SMALLINT NOT NULL CHECK (position BETWEEN 0 AND 5),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT photos_user_position_key UNIQUE (user_id, position) DEFERRABLE INITIALLY IMMEDIATE
);

-- Great-circle distance used by discovery. Only ever applied to rounded coordinates.
CREATE FUNCTION distance_km(lat1 DOUBLE PRECISION, lng1 DOUBLE PRECISION, lat2 DOUBLE PRECISION, lng2 DOUBLE PRECISION)
RETURNS DOUBLE PRECISION
LANGUAGE SQL IMMUTABLE STRICT PARALLEL SAFE
AS $$
  SELECT 2 * 6371 * asin(LEAST(1, sqrt(
    power(sin(radians(lat2 - lat1) / 2), 2)
    + cos(radians(lat1)) * cos(radians(lat2)) * power(sin(radians(lng2 - lng1) / 2), 2)
  )))
$$;

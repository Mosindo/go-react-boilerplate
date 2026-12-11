-- Great-circle distance in kilometers (haversine). Used by discovery.
CREATE OR REPLACE FUNCTION distance_km(lat1 DOUBLE PRECISION, lng1 DOUBLE PRECISION, lat2 DOUBLE PRECISION, lng2 DOUBLE PRECISION)
RETURNS DOUBLE PRECISION
LANGUAGE SQL
IMMUTABLE
PARALLEL SAFE
AS $$
  SELECT 2 * 6371.0 * asin(sqrt(
    power(sin(radians(lat2 - lat1) / 2), 2) +
    cos(radians(lat1)) * cos(radians(lat2)) * power(sin(radians(lng2 - lng1) / 2), 2)
  ))
$$;

CREATE TABLE profiles (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  first_name TEXT NOT NULL CHECK (char_length(first_name) BETWEEN 1 AND 40),
  birthdate DATE NOT NULL,
  gender TEXT NOT NULL CHECK (gender IN ('woman', 'man', 'nonbinary')),
  bio TEXT NOT NULL DEFAULT '' CHECK (char_length(bio) <= 500),
  job_title TEXT NOT NULL DEFAULT '' CHECK (char_length(job_title) <= 60),
  height_cm SMALLINT NULL CHECK (height_cm BETWEEN 120 AND 230),
  city TEXT NOT NULL DEFAULT '' CHECK (char_length(city) <= 80),
  -- Coordinates are rounded to 2 decimals (~1 km) before storage and never exposed by the API.
  latitude DOUBLE PRECISION NULL CHECK (latitude BETWEEN -90 AND 90),
  longitude DOUBLE PRECISION NULL CHECK (longitude BETWEEN -180 AND 180),
  location_updated_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT chk_profiles_location_pair CHECK ((latitude IS NULL) = (longitude IS NULL))
);

CREATE INDEX idx_profiles_geo ON profiles (latitude, longitude) WHERE latitude IS NOT NULL;
CREATE INDEX idx_profiles_gender_birthdate ON profiles (gender, birthdate);

CREATE TABLE preferences (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  interested_in TEXT[] NOT NULL DEFAULT ARRAY['woman', 'man', 'nonbinary'],
  min_age SMALLINT NOT NULL DEFAULT 18,
  max_age SMALLINT NOT NULL DEFAULT 99,
  max_distance_km SMALLINT NOT NULL DEFAULT 50,
  discoverable BOOLEAN NOT NULL DEFAULT TRUE,
  show_distance BOOLEAN NOT NULL DEFAULT TRUE,
  read_receipts BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT chk_preferences_interested_in CHECK (
    cardinality(interested_in) BETWEEN 1 AND 3
    AND interested_in <@ ARRAY['woman', 'man', 'nonbinary']
  ),
  CONSTRAINT chk_preferences_age_range CHECK (min_age >= 18 AND max_age <= 99 AND min_age <= max_age),
  CONSTRAINT chk_preferences_distance CHECK (max_distance_km BETWEEN 1 AND 500)
);

CREATE TABLE interests (
  id SMALLINT PRIMARY KEY,
  slug TEXT NOT NULL UNIQUE,
  label TEXT NOT NULL
);

-- Reference data (not demo data): the catalogue of selectable interests.
INSERT INTO interests (id, slug, label) VALUES
  (1, 'travel', 'Voyages'),
  (2, 'cooking', 'Cuisine'),
  (3, 'hiking', 'Randonnée'),
  (4, 'music', 'Musique'),
  (5, 'concerts', 'Concerts'),
  (6, 'cinema', 'Cinéma'),
  (7, 'series', 'Séries'),
  (8, 'reading', 'Lecture'),
  (9, 'art', 'Art'),
  (10, 'photography', 'Photographie'),
  (11, 'running', 'Course à pied'),
  (12, 'yoga', 'Yoga'),
  (13, 'fitness', 'Sport en salle'),
  (14, 'cycling', 'Vélo'),
  (15, 'climbing', 'Escalade'),
  (16, 'swimming', 'Natation'),
  (17, 'football', 'Football'),
  (18, 'gaming', 'Jeux vidéo'),
  (19, 'board_games', 'Jeux de société'),
  (20, 'wine', 'Vin'),
  (21, 'coffee', 'Café'),
  (22, 'brunch', 'Brunch'),
  (23, 'dancing', 'Danse'),
  (24, 'theatre', 'Théâtre'),
  (25, 'museums', 'Musées'),
  (26, 'nature', 'Nature'),
  (27, 'animals', 'Animaux'),
  (28, 'gardening', 'Jardinage'),
  (29, 'tech', 'Tech'),
  (30, 'science', 'Sciences'),
  (31, 'volunteering', 'Bénévolat'),
  (32, 'languages', 'Langues'),
  (33, 'writing', 'Écriture'),
  (34, 'fashion', 'Mode'),
  (35, 'meditation', 'Méditation'),
  (36, 'podcasts', 'Podcasts');

CREATE TABLE user_interests (
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  interest_id SMALLINT NOT NULL REFERENCES interests(id) ON DELETE CASCADE,
  PRIMARY KEY (user_id, interest_id)
);

CREATE INDEX idx_user_interests_interest ON user_interests (interest_id, user_id);

CREATE TABLE photos (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  storage_key TEXT NOT NULL,
  position SMALLINT NOT NULL CHECK (position BETWEEN 0 AND 5),
  width INTEGER NOT NULL CHECK (width > 0),
  height INTEGER NOT NULL CHECK (height > 0),
  size_bytes INTEGER NOT NULL CHECK (size_bytes > 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT uq_photos_user_position UNIQUE (user_id, position) DEFERRABLE INITIALLY DEFERRED
);

CREATE UNIQUE INDEX idx_photos_storage_key ON photos (storage_key);

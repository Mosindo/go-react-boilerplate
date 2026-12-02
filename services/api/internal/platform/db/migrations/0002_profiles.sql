-- Dating profiles, discovery preferences, interests and photos.
CREATE TABLE profiles (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  first_name TEXT NOT NULL,
  birthdate DATE NOT NULL,
  gender TEXT NOT NULL,
  bio TEXT NOT NULL DEFAULT '',
  city TEXT NOT NULL DEFAULT '',
  -- Coordinates are rounded server-side (~1 km grid) before storage; exact GPS is never persisted.
  lat_approx DOUBLE PRECISION NULL,
  lng_approx DOUBLE PRECISION NULL,
  location_updated_at TIMESTAMPTZ NULL,
  is_visible BOOLEAN NOT NULL DEFAULT TRUE,
  show_distance BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT chk_profiles_first_name CHECK (length(btrim(first_name)) BETWEEN 1 AND 40),
  CONSTRAINT chk_profiles_gender CHECK (gender IN ('woman', 'man', 'nonbinary')),
  CONSTRAINT chk_profiles_bio CHECK (length(bio) <= 500),
  CONSTRAINT chk_profiles_city CHECK (length(city) <= 80),
  CONSTRAINT chk_profiles_lat CHECK (lat_approx IS NULL OR lat_approx BETWEEN -90 AND 90),
  CONSTRAINT chk_profiles_lng CHECK (lng_approx IS NULL OR lng_approx BETWEEN -180 AND 180),
  CONSTRAINT chk_profiles_location_pair CHECK ((lat_approx IS NULL) = (lng_approx IS NULL))
);

CREATE INDEX idx_profiles_discovery ON profiles (gender, birthdate) WHERE is_visible;

CREATE TABLE preferences (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  interested_in TEXT[] NOT NULL,
  age_min SMALLINT NOT NULL DEFAULT 18,
  age_max SMALLINT NOT NULL DEFAULT 99,
  max_distance_km INTEGER NOT NULL DEFAULT 50,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT chk_preferences_interested_in CHECK (
    cardinality(interested_in) BETWEEN 1 AND 3
    AND interested_in <@ ARRAY['woman', 'man', 'nonbinary']::TEXT[]
  ),
  CONSTRAINT chk_preferences_age CHECK (age_min >= 18 AND age_max <= 99 AND age_min <= age_max),
  CONSTRAINT chk_preferences_distance CHECK (max_distance_km BETWEEN 1 AND 500)
);

CREATE TABLE interests (
  id SMALLINT PRIMARY KEY,
  slug TEXT NOT NULL UNIQUE,
  label TEXT NOT NULL
);

INSERT INTO interests (id, slug, label) VALUES
  (1, 'hiking', 'Randonnée'),
  (2, 'cooking', 'Cuisine'),
  (3, 'travel', 'Voyages'),
  (4, 'music', 'Musique'),
  (5, 'concerts', 'Concerts'),
  (6, 'cinema', 'Cinéma'),
  (7, 'series', 'Séries'),
  (8, 'reading', 'Lecture'),
  (9, 'writing', 'Écriture'),
  (10, 'photography', 'Photographie'),
  (11, 'art', 'Art & expos'),
  (12, 'theatre', 'Théâtre'),
  (13, 'dance', 'Danse'),
  (14, 'running', 'Course à pied'),
  (15, 'cycling', 'Vélo'),
  (16, 'climbing', 'Escalade'),
  (17, 'yoga', 'Yoga'),
  (18, 'fitness', 'Fitness'),
  (19, 'swimming', 'Natation'),
  (20, 'football', 'Football'),
  (21, 'tennis', 'Tennis'),
  (22, 'boardgames', 'Jeux de société'),
  (23, 'videogames', 'Jeux vidéo'),
  (24, 'wine', 'Vin'),
  (25, 'coffee', 'Café'),
  (26, 'gardening', 'Jardinage'),
  (27, 'animals', 'Animaux'),
  (28, 'volunteering', 'Bénévolat'),
  (29, 'tech', 'Tech'),
  (30, 'languages', 'Langues'),
  (31, 'meditation', 'Méditation'),
  (32, 'food', 'Bonnes adresses');

CREATE TABLE user_interests (
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  interest_id SMALLINT NOT NULL REFERENCES interests(id) ON DELETE CASCADE,
  PRIMARY KEY (user_id, interest_id)
);

CREATE INDEX idx_user_interests_interest ON user_interests (interest_id);

CREATE TABLE photos (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  storage_key TEXT NOT NULL,
  mime_type TEXT NOT NULL,
  size_bytes INTEGER NOT NULL,
  width INTEGER NOT NULL,
  height INTEGER NOT NULL,
  position SMALLINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT chk_photos_position CHECK (position BETWEEN 0 AND 5),
  CONSTRAINT chk_photos_mime CHECK (mime_type IN ('image/jpeg')),
  CONSTRAINT chk_photos_size CHECK (size_bytes > 0),
  CONSTRAINT uq_photos_user_position UNIQUE (user_id, position) DEFERRABLE INITIALLY DEFERRED
);

CREATE UNIQUE INDEX idx_photos_storage_key ON photos (storage_key);
CREATE INDEX idx_photos_user_created_at ON photos (user_id, created_at DESC);

-- Great-circle distance in kilometres between two (already approximate) coordinates.
CREATE FUNCTION approx_distance_km(lat1 DOUBLE PRECISION, lng1 DOUBLE PRECISION, lat2 DOUBLE PRECISION, lng2 DOUBLE PRECISION)
RETURNS DOUBLE PRECISION
LANGUAGE SQL
IMMUTABLE
PARALLEL SAFE
AS $$
  SELECT 2 * 6371 * asin(sqrt(
    power(sin(radians(lat2 - lat1) / 2), 2)
    + cos(radians(lat1)) * cos(radians(lat2)) * power(sin(radians(lng2 - lng1) / 2), 2)
  ))
$$;

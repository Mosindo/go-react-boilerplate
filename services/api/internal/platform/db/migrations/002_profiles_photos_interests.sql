-- Dating profile, preferences, privacy settings, photos and interests.
CREATE TABLE profiles (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  first_name TEXT NOT NULL,
  birthdate DATE NOT NULL,
  gender TEXT NOT NULL,
  bio TEXT NOT NULL DEFAULT '',
  occupation TEXT NOT NULL DEFAULT '',
  relationship_goal TEXT NOT NULL DEFAULT 'unsure',
  city TEXT NOT NULL DEFAULT '',
  -- Coordinates are rounded server-side (~1 km grid) and never returned to other users.
  latitude DOUBLE PRECISION NULL,
  longitude DOUBLE PRECISION NULL,
  location_updated_at TIMESTAMPTZ NULL,
  interested_in TEXT[] NOT NULL DEFAULT '{}',
  age_min SMALLINT NOT NULL DEFAULT 18,
  age_max SMALLINT NOT NULL DEFAULT 99,
  max_distance_km SMALLINT NOT NULL DEFAULT 50,
  discoverable BOOLEAN NOT NULL DEFAULT TRUE,
  show_distance BOOLEAN NOT NULL DEFAULT TRUE,
  last_active_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT profiles_first_name_length CHECK (char_length(first_name) BETWEEN 1 AND 40),
  CONSTRAINT profiles_gender_valid CHECK (gender IN ('woman', 'man', 'nonbinary')),
  CONSTRAINT profiles_bio_length CHECK (char_length(bio) <= 500),
  CONSTRAINT profiles_occupation_length CHECK (char_length(occupation) <= 60),
  CONSTRAINT profiles_city_length CHECK (char_length(city) <= 80),
  CONSTRAINT profiles_goal_valid CHECK (relationship_goal IN ('long_term', 'short_term', 'friendship', 'unsure')),
  CONSTRAINT profiles_interested_in_valid CHECK (interested_in <@ ARRAY['woman', 'man', 'nonbinary']::TEXT[]),
  CONSTRAINT profiles_age_range_valid CHECK (age_min >= 18 AND age_max <= 99 AND age_min <= age_max),
  CONSTRAINT profiles_distance_valid CHECK (max_distance_km BETWEEN 1 AND 500),
  CONSTRAINT profiles_location_pair CHECK ((latitude IS NULL) = (longitude IS NULL)),
  CONSTRAINT profiles_latitude_range CHECK (latitude IS NULL OR latitude BETWEEN -90 AND 90),
  CONSTRAINT profiles_longitude_range CHECK (longitude IS NULL OR longitude BETWEEN -180 AND 180)
);

CREATE INDEX profiles_discoverable_gender_birthdate_idx
  ON profiles (gender, birthdate)
  WHERE discoverable;

CREATE INDEX profiles_discoverable_geo_idx
  ON profiles (latitude, longitude)
  WHERE discoverable AND latitude IS NOT NULL;

CREATE TABLE photos (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  position SMALLINT NOT NULL,
  storage_key TEXT NOT NULL,
  mime_type TEXT NOT NULL,
  size_bytes INTEGER NOT NULL,
  width INTEGER NOT NULL,
  height INTEGER NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT photos_position_range CHECK (position BETWEEN 0 AND 5),
  CONSTRAINT photos_size_positive CHECK (size_bytes > 0),
  CONSTRAINT photos_user_position_key UNIQUE (user_id, position) DEFERRABLE INITIALLY DEFERRED
);

CREATE UNIQUE INDEX photos_storage_key_key ON photos (storage_key);

CREATE TABLE interests (
  id SMALLSERIAL PRIMARY KEY,
  slug TEXT NOT NULL UNIQUE,
  label TEXT NOT NULL
);

CREATE TABLE user_interests (
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  interest_id SMALLINT NOT NULL REFERENCES interests(id) ON DELETE CASCADE,
  PRIMARY KEY (user_id, interest_id)
);

CREATE INDEX user_interests_interest_idx ON user_interests (interest_id, user_id);

-- Reference catalog (not user data).
INSERT INTO interests (slug, label) VALUES
  ('hiking', 'Randonnée'),
  ('running', 'Course à pied'),
  ('yoga', 'Yoga'),
  ('climbing', 'Escalade'),
  ('cycling', 'Vélo'),
  ('swimming', 'Natation'),
  ('football', 'Football'),
  ('dance', 'Danse'),
  ('cooking', 'Cuisine'),
  ('baking', 'Pâtisserie'),
  ('wine', 'Vin'),
  ('coffee', 'Café'),
  ('brunch', 'Brunch'),
  ('travel', 'Voyages'),
  ('road_trips', 'Road trips'),
  ('camping', 'Camping'),
  ('reading', 'Lecture'),
  ('writing', 'Écriture'),
  ('poetry', 'Poésie'),
  ('cinema', 'Cinéma'),
  ('series', 'Séries'),
  ('theatre', 'Théâtre'),
  ('museums', 'Musées'),
  ('photography', 'Photographie'),
  ('painting', 'Peinture'),
  ('design', 'Design'),
  ('music', 'Musique'),
  ('concerts', 'Concerts'),
  ('festivals', 'Festivals'),
  ('jazz', 'Jazz'),
  ('electro', 'Électro'),
  ('video_games', 'Jeux vidéo'),
  ('board_games', 'Jeux de société'),
  ('tech', 'Tech'),
  ('science', 'Sciences'),
  ('languages', 'Langues'),
  ('volunteering', 'Bénévolat'),
  ('gardening', 'Jardinage'),
  ('animals', 'Animaux'),
  ('meditation', 'Méditation'),
  ('fashion', 'Mode'),
  ('vegan', 'Cuisine végétale');

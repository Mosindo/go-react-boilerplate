CREATE TABLE profiles (
  user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  first_name TEXT NOT NULL,
  birth_date DATE NOT NULL,
  gender TEXT NOT NULL,
  bio TEXT NOT NULL DEFAULT '',
  job_title TEXT NOT NULL DEFAULT '',
  city TEXT NOT NULL DEFAULT '',
  looking_for TEXT NOT NULL DEFAULT 'unsure',
  -- Coarse coordinates only (rounded to ~1 km). Exact positions are never stored.
  latitude DOUBLE PRECISION NULL,
  longitude DOUBLE PRECISION NULL,
  location_updated_at TIMESTAMPTZ NULL,
  -- Discovery preferences.
  interested_in TEXT[] NOT NULL,
  age_min SMALLINT NOT NULL DEFAULT 18,
  age_max SMALLINT NOT NULL DEFAULT 99,
  max_distance_km SMALLINT NOT NULL DEFAULT 50,
  -- Privacy.
  is_visible BOOLEAN NOT NULL DEFAULT TRUE,
  last_active_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT chk_profiles_gender CHECK (gender IN ('woman', 'man', 'nonbinary')),
  CONSTRAINT chk_profiles_looking_for CHECK (looking_for IN ('serious', 'casual', 'friends', 'unsure')),
  CONSTRAINT chk_profiles_interested_in CHECK (
    cardinality(interested_in) BETWEEN 1 AND 3
    AND interested_in <@ ARRAY['woman', 'man', 'nonbinary']::TEXT[]
  ),
  CONSTRAINT chk_profiles_age_range CHECK (age_min >= 18 AND age_max <= 99 AND age_min <= age_max),
  CONSTRAINT chk_profiles_distance CHECK (max_distance_km BETWEEN 1 AND 500),
  CONSTRAINT chk_profiles_location CHECK (
    (latitude IS NULL AND longitude IS NULL)
    OR (latitude BETWEEN -90 AND 90 AND longitude BETWEEN -180 AND 180)
  ),
  CONSTRAINT chk_profiles_first_name CHECK (length(first_name) BETWEEN 1 AND 40),
  CONSTRAINT chk_profiles_bio CHECK (length(bio) <= 500)
);

CREATE INDEX idx_profiles_discovery
  ON profiles (gender, birth_date)
  WHERE is_visible = TRUE;

CREATE INDEX idx_profiles_location
  ON profiles (latitude, longitude)
  WHERE is_visible = TRUE AND latitude IS NOT NULL;

CREATE TABLE interests (
  slug TEXT PRIMARY KEY,
  label TEXT NOT NULL,
  category TEXT NOT NULL,
  position SMALLINT NOT NULL DEFAULT 0
);

INSERT INTO interests (slug, label, category, position) VALUES
  ('hiking', 'Randonnée', 'Plein air', 1),
  ('climbing', 'Escalade', 'Plein air', 2),
  ('cycling', 'Vélo', 'Plein air', 3),
  ('camping', 'Camping', 'Plein air', 4),
  ('gardening', 'Jardinage', 'Plein air', 5),
  ('running', 'Course à pied', 'Sport', 10),
  ('yoga', 'Yoga', 'Sport', 11),
  ('swimming', 'Natation', 'Sport', 12),
  ('fitness', 'Fitness', 'Sport', 13),
  ('football', 'Football', 'Sport', 14),
  ('tennis', 'Tennis', 'Sport', 15),
  ('dance', 'Danse', 'Sport', 16),
  ('cooking', 'Cuisine', 'Gastronomie', 20),
  ('baking', 'Pâtisserie', 'Gastronomie', 21),
  ('wine', 'Vin', 'Gastronomie', 22),
  ('coffee', 'Café', 'Gastronomie', 23),
  ('vegetarian', 'Cuisine végétarienne', 'Gastronomie', 24),
  ('brunch', 'Brunch', 'Gastronomie', 25),
  ('music', 'Musique', 'Culture', 30),
  ('concerts', 'Concerts', 'Culture', 31),
  ('cinema', 'Cinéma', 'Culture', 32),
  ('series', 'Séries', 'Culture', 33),
  ('reading', 'Lecture', 'Culture', 34),
  ('theatre', 'Théâtre', 'Culture', 35),
  ('museums', 'Musées', 'Culture', 36),
  ('photography', 'Photographie', 'Créativité', 40),
  ('drawing', 'Dessin', 'Créativité', 41),
  ('writing', 'Écriture', 'Créativité', 42),
  ('diy', 'Bricolage', 'Créativité', 43),
  ('fashion', 'Mode', 'Créativité', 44),
  ('travel', 'Voyages', 'Style de vie', 50),
  ('board_games', 'Jeux de société', 'Style de vie', 51),
  ('video_games', 'Jeux vidéo', 'Style de vie', 52),
  ('animals', 'Animaux', 'Style de vie', 53),
  ('volunteering', 'Bénévolat', 'Style de vie', 54),
  ('meditation', 'Méditation', 'Style de vie', 55),
  ('languages', 'Langues', 'Style de vie', 56),
  ('tech', 'Tech', 'Style de vie', 57),
  ('science', 'Sciences', 'Style de vie', 58),
  ('nightlife', 'Sorties', 'Style de vie', 59);

CREATE TABLE user_interests (
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  interest_slug TEXT NOT NULL REFERENCES interests(slug) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (user_id, interest_slug)
);

CREATE TABLE photos (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  storage_key TEXT NOT NULL,
  position SMALLINT NOT NULL,
  width INT NOT NULL,
  height INT NOT NULL,
  size_bytes BIGINT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT chk_photos_position CHECK (position BETWEEN 0 AND 5),
  CONSTRAINT uq_photos_user_position UNIQUE (user_id, position) DEFERRABLE INITIALLY IMMEDIATE
);

CREATE UNIQUE INDEX idx_photos_storage_key ON photos (storage_key);
CREATE INDEX idx_photos_user_created_at ON photos (user_id, created_at DESC);

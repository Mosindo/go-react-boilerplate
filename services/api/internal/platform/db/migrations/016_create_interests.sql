-- Interest catalog (reference data, not demo data) and the user <-> interest link.
CREATE TABLE IF NOT EXISTS interests (
  id SMALLSERIAL PRIMARY KEY,
  slug TEXT NOT NULL UNIQUE,
  label TEXT NOT NULL,
  category TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS user_interests (
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  interest_id SMALLINT NOT NULL REFERENCES interests(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (user_id, interest_id)
);

CREATE INDEX IF NOT EXISTS idx_user_interests_interest
  ON user_interests (interest_id, user_id);

INSERT INTO interests (slug, label, category) VALUES
  ('hiking', 'Randonnée', 'outdoors'),
  ('climbing', 'Escalade', 'outdoors'),
  ('cycling', 'Vélo', 'outdoors'),
  ('running', 'Course à pied', 'sport'),
  ('yoga', 'Yoga', 'sport'),
  ('swimming', 'Natation', 'sport'),
  ('football', 'Football', 'sport'),
  ('tennis', 'Tennis', 'sport'),
  ('fitness', 'Fitness', 'sport'),
  ('dance', 'Danse', 'sport'),
  ('cooking', 'Cuisine', 'food'),
  ('baking', 'Pâtisserie', 'food'),
  ('wine', 'Vin', 'food'),
  ('coffee', 'Café', 'food'),
  ('vegetarian', 'Cuisine végétarienne', 'food'),
  ('restaurants', 'Restaurants', 'food'),
  ('travel', 'Voyages', 'lifestyle'),
  ('gardening', 'Jardinage', 'lifestyle'),
  ('pets', 'Animaux', 'lifestyle'),
  ('volunteering', 'Bénévolat', 'lifestyle'),
  ('meditation', 'Méditation', 'lifestyle'),
  ('fashion', 'Mode', 'lifestyle'),
  ('music', 'Musique', 'culture'),
  ('concerts', 'Concerts', 'culture'),
  ('cinema', 'Cinéma', 'culture'),
  ('series', 'Séries', 'culture'),
  ('reading', 'Lecture', 'culture'),
  ('theatre', 'Théâtre', 'culture'),
  ('museums', 'Musées', 'culture'),
  ('photography', 'Photographie', 'creative'),
  ('painting', 'Peinture', 'creative'),
  ('writing', 'Écriture', 'creative'),
  ('crafts', 'Loisirs créatifs', 'creative'),
  ('instrument', 'Jouer d''un instrument', 'creative'),
  ('video_games', 'Jeux vidéo', 'games'),
  ('board_games', 'Jeux de société', 'games'),
  ('tech', 'Tech', 'mind'),
  ('science', 'Sciences', 'mind'),
  ('languages', 'Langues', 'mind'),
  ('podcasts', 'Podcasts', 'mind'),
  ('politics', 'Actualité', 'mind'),
  ('spirituality', 'Spiritualité', 'mind')
ON CONFLICT (slug) DO NOTHING;

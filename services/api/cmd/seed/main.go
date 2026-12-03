// Command seed fills a development database with clearly identified demo
// members so the app can be tried without inviting real people.
//
// Every demo account:
//   - has users.is_demo = TRUE (shown as "Profil démo" in the app),
//   - uses an e-mail on the reserved .invalid TLD (demo+N@demo.lueur.invalid),
//   - has a bio starting with "[Démo]".
//
// The command refuses to run when APP_ENV=production. Use -reset to delete
// every demo account (and all their data) before seeding.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"log"
	"math"
	"math/rand"
	"os"
	"strings"
	"time"

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/geo"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const DemoPassword = "DemoLueur2026"

type demo struct {
	name, gender string
	interested   []string
	age          int
	bio          string
	interests    []string
}

var demos = []demo{
	{"Camille", "woman", []string{"man"}, 29, "Toujours partante pour un brunch puis une expo.", []string{"brunch", "museums", "photography"}},
	{"Léa", "woman", []string{"man", "woman"}, 26, "Je cours le matin, je lis le soir.", []string{"running", "reading", "coffee"}},
	{"Inès", "woman", []string{"man"}, 31, "Cuisine du monde et randonnées le week-end.", []string{"cooking", "hiking", "travel"}},
	{"Manon", "woman", []string{"woman"}, 27, "Concerts, vinyles et longues discussions.", []string{"concerts", "music", "wine"}},
	{"Sarah", "woman", []string{"man"}, 34, "Architecte, amoureuse des villes et des cafés.", []string{"design", "coffee", "travel"}},
	{"Jade", "woman", []string{"man", "nonbinary"}, 24, "Yoga, plantes et séries coréennes.", []string{"yoga", "gardening", "series"}},
	{"Chloé", "woman", []string{"man"}, 38, "Je cherche quelqu'un avec qui refaire le monde.", []string{"theatre", "reading", "wine"}},
	{"Nora", "woman", []string{"man", "woman"}, 30, "Escalade le samedi, jeux de société le dimanche.", []string{"climbing", "board-games", "nature"}},
	{"Lucas", "man", []string{"woman"}, 28, "Développeur le jour, guitariste le soir.", []string{"tech", "music", "concerts"}},
	{"Hugo", "man", []string{"woman"}, 32, "Vélo, voyages et bonne cuisine.", []string{"cycling", "travel", "cooking"}},
	{"Nathan", "man", []string{"woman", "man"}, 25, "Photographe amateur, curieux de tout.", []string{"photography", "art", "museums"}},
	{"Karim", "man", []string{"woman"}, 35, "Prof de sciences, fan de podcasts.", []string{"science", "podcasts", "running"}},
	{"Théo", "man", []string{"man"}, 29, "Cinéphile et cuisinier du dimanche.", []string{"cinema", "cooking", "wine"}},
	{"Antoine", "man", []string{"woman"}, 41, "Surf en été, ski en hiver.", []string{"surf", "ski", "nature"}},
	{"Yanis", "man", []string{"woman"}, 23, "Football, jeux vidéo et amis.", []string{"football", "gaming", "music"}},
	{"Paul", "man", []string{"woman", "nonbinary"}, 30, "Bénévole, randonneur et lecteur.", []string{"volunteering", "hiking", "reading"}},
	{"Alex", "nonbinary", []string{"woman", "man", "nonbinary"}, 27, "Danse, mode et cafés cachés.", []string{"dance", "fashion", "coffee"}},
	{"Sacha", "nonbinary", []string{"woman", "nonbinary"}, 33, "Illustration, animaux et méditation.", []string{"art", "animals", "meditation"}},
}

func main() {
	reset := flag.Bool("reset", false, "delete every demo account before seeding")
	lat := flag.Float64("lat", 48.8566, "latitude around which demo members are placed")
	lng := flag.Float64("lng", 2.3522, "longitude around which demo members are placed")
	flag.Parse()

	if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		log.Fatal("refusing to seed demo data when APP_ENV=production")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./data/uploads"
	}

	ctx := context.Background()
	pool, err := db.ConnectWithRetry(ctx, databaseURL, 30*time.Second, time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := db.RunMigrations(ctx, pool); err != nil {
		log.Fatal(err)
	}
	store, err := storage.NewLocalStore(uploadDir)
	if err != nil {
		log.Fatal(err)
	}

	if *reset {
		if err := deleteDemo(ctx, pool, store); err != nil {
			log.Fatal(err)
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(DemoPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	rng := rand.New(rand.NewSource(42))
	ids := make([]string, len(demos))
	for i, d := range demos {
		id, err := seedMember(ctx, pool, store, rng, i+1, d, string(hash), *lat, *lng)
		if err != nil {
			log.Fatalf("seed %s: %v", d.name, err)
		}
		ids[i] = id
	}

	// Camille (1) and Lucas (9) already matched and chatted, so the chat can be
	// tried immediately by logging in as demo+1@demo.lueur.invalid.
	if err := seedConversation(ctx, pool, ids[0], ids[8]); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Seeded %d demo members (password: %s).\n", len(demos), DemoPassword)
	fmt.Println("Log in with demo+1@demo.lueur.invalid … demo+18@demo.lueur.invalid")
}

func deleteDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Store) error {
	rows, err := pool.Query(ctx, `SELECT p.storage_key FROM photos p JOIN users u ON u.id = p.user_id WHERE u.is_demo`)
	if err != nil {
		return err
	}
	var keys []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			rows.Close()
			return err
		}
		keys = append(keys, k)
	}
	rows.Close()
	tag, err := pool.Exec(ctx, `DELETE FROM users WHERE is_demo`)
	if err != nil {
		return err
	}
	for _, k := range keys {
		_ = store.Delete(k)
	}
	fmt.Printf("Deleted %d demo accounts.\n", tag.RowsAffected())
	return nil
}

func seedMember(ctx context.Context, pool *pgxpool.Pool, store storage.Store, rng *rand.Rand, n int, d demo, hash string, lat, lng float64) (string, error) {
	email := fmt.Sprintf("demo+%d@demo.lueur.invalid", n)
	var id string
	var existing bool
	err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, email).Scan(&id)
	if err == nil {
		existing = true
	}
	if existing {
		return id, nil
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, is_demo) VALUES ($1, $2, TRUE) RETURNING id
	`, email, hash).Scan(&id); err != nil {
		return "", err
	}
	birthdate := time.Now().AddDate(-d.age, -rng.Intn(11), -rng.Intn(27))
	// Spread members up to ~15 km around the centre.
	angle := rng.Float64() * 2 * math.Pi
	dist := rng.Float64() * 15
	mLat := geo.RoundCoordinate(lat + dist/111*math.Cos(angle))
	mLng := geo.RoundCoordinate(lng + dist/(111*math.Cos(lat*math.Pi/180))*math.Sin(angle))
	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, city, latitude, longitude, location_updated_at, last_active_at)
		VALUES ($1, $2, $3, $4, $5, 'Démo', $6, $7, NOW(), NOW() - make_interval(hours => $8))
	`, id, d.name, birthdate, d.gender, "[Démo] "+d.bio, mLat, mLng, rng.Intn(72)); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, min_age, max_age, max_distance_km)
		VALUES ($1, $2, 18, 60, 50)
	`, id, d.interested); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO user_interests (user_id, interest_id) SELECT $1, id FROM interests WHERE slug = ANY($2::text[])
	`, id, d.interests); err != nil {
		return "", err
	}
	for pos := 0; pos < 2; pos++ {
		data, w, h, err := demoPhoto(n*10 + pos)
		if err != nil {
			return "", err
		}
		key, err := storage.NewKey()
		if err != nil {
			return "", err
		}
		if err := store.Put(key, data); err != nil {
			return "", err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO photos (user_id, storage_key, mime_type, size_bytes, width, height, position)
			VALUES ($1, $2, 'image/jpeg', $3, $4, $5, $6)
		`, id, key, len(data), w, h, pos); err != nil {
			return "", err
		}
	}
	return id, tx.Commit(ctx)
}

func seedConversation(ctx context.Context, pool *pgxpool.Pool, a, b string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, direction) VALUES ($1, $2, 'like'), ($2, $1, 'like')
		ON CONFLICT DO NOTHING
	`, a, b); err != nil {
		return err
	}
	var matchID string
	err = tx.QueryRow(ctx, `
		INSERT INTO matches (user_a_id, user_b_id) VALUES (LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid))
		ON CONFLICT (user_a_id, user_b_id) DO NOTHING RETURNING id
	`, a, b).Scan(&matchID)
	if err != nil {
		return tx.Commit(ctx) // already seeded
	}
	lines := []struct {
		from, body string
	}{
		{b, "Salut Camille ! Ton brunch idéal, c'est sucré ou salé ?"},
		{a, "Salé, sans hésiter 😄 Et toi, quel concert t'a marqué récemment ?"},
		{b, "Un petit groupe de jazz dans un bar du 11e, c'était génial."},
	}
	for _, l := range lines {
		if _, err := tx.Exec(ctx, `INSERT INTO messages (match_id, sender_id, body) VALUES ($1, $2, $3)`, matchID, l.from, l.body); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE matches SET last_message_at = NOW() WHERE id = $1`, matchID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// demoPhoto renders an abstract warm gradient: demo members never use
// photos of real people.
func demoPhoto(seed int) ([]byte, int, int, error) {
	const w, h = 600, 800
	rng := rand.New(rand.NewSource(int64(seed)))
	c1 := color.RGBA{uint8(150 + rng.Intn(100)), uint8(60 + rng.Intn(90)), uint8(60 + rng.Intn(80)), 255}
	c2 := color.RGBA{uint8(30 + rng.Intn(60)), uint8(20 + rng.Intn(50)), uint8(50 + rng.Intn(80)), 255}
	cx, cy, r := float64(150+rng.Intn(300)), float64(200+rng.Intn(400)), float64(120+rng.Intn(120))
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		t := float64(y) / h
		for x := 0; x < w; x++ {
			base := color.RGBA{
				uint8(float64(c1.R)*(1-t) + float64(c2.R)*t),
				uint8(float64(c1.G)*(1-t) + float64(c2.G)*t),
				uint8(float64(c1.B)*(1-t) + float64(c2.B)*t), 255,
			}
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			if d < r {
				k := 0.25 * (1 - d/r)
				base.R = uint8(math.Min(255, float64(base.R)+255*k))
				base.G = uint8(math.Min(255, float64(base.G)+200*k))
				base.B = uint8(math.Min(255, float64(base.B)+150*k))
			}
			img.Set(x, y, base)
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); err != nil {
		return nil, 0, 0, err
	}
	return buf.Bytes(), w, h, nil
}

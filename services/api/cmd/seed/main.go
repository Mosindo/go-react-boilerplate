// Command seed fills a development database with clearly labelled demo
// profiles so the app can be tried alone.
//
// Demo accounts are flagged users.is_demo = TRUE, use the reserved
// ".invalid" e-mail domain (RFC 2606, can never receive mail), get abstract
// generated pictures (never photos of real people) and display a
// "Profil de démonstration" badge in the app. The command refuses to run
// when APP_ENV=production.
//
//	go run ./cmd/seed -count 24 -lat 48.8566 -lng 2.3522 -like-email me@example.com
//	go run ./cmd/seed -reset
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"log"
	"math"
	mrand "math/rand"
	"os"
	"strings"
	"time"

	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const demoDomain = "demo.braise.invalid"

var (
	womenNames = []string{"Camille", "Léa", "Manon", "Chloé", "Inès", "Jade", "Louise", "Zoé", "Alice", "Nina", "Sarah", "Lina"}
	menNames   = []string{"Lucas", "Hugo", "Louis", "Nathan", "Gabriel", "Arthur", "Jules", "Adam", "Théo", "Noah", "Paul", "Malik"}
	nbNames    = []string{"Sacha", "Charlie", "Alex", "Eden", "Noa", "Andréa"}
	jobs       = []string{"Architecte", "Infirmier·e", "Développeur·se", "Professeur·e", "Graphiste", "Libraire", "Chef·fe de projet", "Photographe", "Ingénieur·e", "Musicien·ne", ""}
	bios       = []string{
		"Toujours partant·e pour un café en terrasse et une longue balade.",
		"Fan de cuisine du monde. Je cherche quelqu'un pour tester de nouvelles adresses.",
		"Randonnées le week-end, séries le soir. Équilibre parfait.",
		"J'adore les concerts en petit comité et les discussions qui durent tard.",
		"Curieux·se de tout, surtout des gens. Parle-moi de ton dernier coup de cœur.",
		"Entre deux voyages, je jardine sur mon balcon.",
		"Je collectionne les jeux de société et les mauvais jeux de mots.",
	}
)

func main() {
	count := flag.Int("count", 24, "number of demo profiles to create")
	lat := flag.Float64("lat", 48.8566, "latitude of the demo area")
	lng := flag.Float64("lng", 2.3522, "longitude of the demo area")
	radius := flag.Float64("radius", 15, "spread radius in km")
	likeEmail := flag.String("like-email", "", "make every demo profile like this account (instant matches when you like them back)")
	reset := flag.Bool("reset", false, "delete every demo profile and exit")
	flag.Parse()

	if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		log.Fatal("refusing to seed demo data with APP_ENV=production")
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
	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := db.RunMigrations(ctx, pool); err != nil {
		log.Fatal(err)
	}
	store, err := storage.NewLocal(uploadDir)
	if err != nil {
		log.Fatal(err)
	}

	if err := removeDemo(ctx, pool, store); err != nil {
		log.Fatal(err)
	}
	if *reset {
		log.Println("demo profiles removed")
		return
	}

	password := os.Getenv("SEED_DEMO_PASSWORD")
	if password == "" {
		buf := make([]byte, 9)
		rand.Read(buf)
		password = "Demo-" + base64.RawURLEncoding.EncodeToString(buf) + "1"
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}

	var interestIDs []int
	rows, err := pool.Query(ctx, `SELECT id FROM interests ORDER BY id`)
	if err != nil {
		log.Fatal(err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int16])
	if err != nil {
		log.Fatal(err)
	}
	for _, id := range ids {
		interestIDs = append(interestIDs, int(id))
	}

	var likeTarget string
	if *likeEmail != "" {
		err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, strings.ToLower(strings.TrimSpace(*likeEmail))).Scan(&likeTarget)
		if err != nil {
			log.Fatalf("like-email %q: %v", *likeEmail, err)
		}
	}

	rng := mrand.New(mrand.NewSource(42))
	genders := []string{"woman", "man", "nonbinary"}
	for i := 0; i < *count; i++ {
		gender := genders[i%3]
		if i%7 == 6 {
			gender = "nonbinary"
		} else if gender == "nonbinary" {
			gender = []string{"woman", "man"}[rng.Intn(2)]
		}
		name := pick(rng, map[string][]string{"woman": womenNames, "man": menNames, "nonbinary": nbNames}[gender])
		email := fmt.Sprintf("demo%02d@%s", i+1, demoDomain)
		age := 21 + rng.Intn(25)
		birthdate := time.Now().AddDate(-age, -rng.Intn(11), -rng.Intn(27))
		dLat, dLng := randomOffset(rng, *lat, *radius)
		interestedIn := []string{"woman", "man", "nonbinary"}
		switch rng.Intn(3) {
		case 0:
			interestedIn = []string{"woman"}
		case 1:
			interestedIn = []string{"man"}
		}
		if err := createDemo(ctx, pool, store, rng, demoUser{
			email: email, hash: string(hash), name: name, gender: gender, birthdate: birthdate,
			lat: profiles.SnapCoordinate(*lat + dLat), lng: profiles.SnapCoordinate(*lng + dLng),
			interestedIn: interestedIn, interests: pickInts(rng, interestIDs, 3+rng.Intn(4)),
			likeTarget: likeTarget, hue: float64(i) / float64(*count),
		}); err != nil {
			log.Fatalf("create %s: %v", email, err)
		}
	}
	log.Printf("created %d demo profiles (%s) around %.4f,%.4f", *count, "*@"+demoDomain, *lat, *lng)
	log.Printf("demo password: %s", password)
}

type demoUser struct {
	email, hash, name, gender string
	birthdate                 time.Time
	lat, lng                  float64
	interestedIn              []string
	interests                 []int
	likeTarget                string
	hue                       float64
}

func createDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Storage, rng *mrand.Rand, u demoUser) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, is_demo, last_active_at) VALUES ($1, $2, TRUE, NOW() - ($3 || ' hours')::interval)
		RETURNING id
	`, u.email, u.hash, fmt.Sprint(rng.Intn(72))).Scan(&id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, city, latitude, longitude, location_updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, 'Zone démo', $7, $8, NOW())
	`, id, u.name, u.birthdate, u.gender, pick(rng, bios), pick(rng, jobs), u.lat, u.lng); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, age_min, age_max, max_distance_km) VALUES ($1, $2, 18, 60, 100)
	`, id, u.interestedIn); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO user_interests (user_id, interest_id) SELECT $1, unnest($2::smallint[])`, id, u.interests); err != nil {
		return err
	}
	for pos := 0; pos < 2+rng.Intn(2); pos++ {
		data, w, h := abstractPicture(rng, u.hue+float64(pos)*0.08)
		key, err := storage.NewKey()
		if err != nil {
			return err
		}
		if err := store.Put(ctx, key, data); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO photos (user_id, storage_key, width, height, size_bytes, position) VALUES ($1, $2, $3, $4, $5, $6)
		`, id, key, w, h, len(data), pos); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `SELECT refresh_profile_completeness($1)`, id); err != nil {
		return err
	}
	if u.likeTarget != "" {
		if _, err := tx.Exec(ctx, `INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, 'like')`, id, u.likeTarget); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// removeDemo deletes demo accounts (cascading to all their data) and their
// picture files. Real accounts are never touched: both the flag and the
// reserved domain must match.
func removeDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Storage) error {
	rows, err := pool.Query(ctx, `
		SELECT ph.storage_key FROM photos ph JOIN users u ON u.id = ph.user_id
		WHERE u.is_demo AND u.email LIKE '%@' || $1
	`, demoDomain)
	if err != nil {
		return err
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `DELETE FROM users WHERE is_demo AND email LIKE '%@' || $1`, demoDomain); err != nil {
		return err
	}
	for _, key := range keys {
		_ = store.Delete(ctx, key)
	}
	return nil
}

func pick(rng *mrand.Rand, values []string) string { return values[rng.Intn(len(values))] }

func pickInts(rng *mrand.Rand, values []int, n int) []int {
	perm := rng.Perm(len(values))
	out := make([]int, 0, n)
	for i := 0; i < n && i < len(perm); i++ {
		out = append(out, values[perm[i]])
	}
	return out
}

func randomOffset(rng *mrand.Rand, lat, radiusKm float64) (float64, float64) {
	r := radiusKm * math.Sqrt(rng.Float64())
	theta := rng.Float64() * 2 * math.Pi
	dLat := r * math.Cos(theta) / 111.0
	dLng := r * math.Sin(theta) / (111.32 * math.Cos(lat*math.Pi/180))
	return dLat, dLng
}

// abstractPicture renders a warm gradient with soft circles: obviously not a
// photograph of anyone.
func abstractPicture(rng *mrand.Rand, hue float64) ([]byte, int, int) {
	const w, h = 720, 960
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	c1 := hsl(math.Mod(hue, 1), 0.55, 0.55)
	c2 := hsl(math.Mod(hue+0.12, 1), 0.6, 0.25)
	type blob struct{ x, y, r float64 }
	blobs := make([]blob, 4)
	for i := range blobs {
		blobs[i] = blob{rng.Float64() * w, rng.Float64() * h, 120 + rng.Float64()*220}
	}
	for y := 0; y < h; y++ {
		t := float64(y) / h
		for x := 0; x < w; x++ {
			r := lerp(c1.R, c2.R, t)
			g := lerp(c1.G, c2.G, t)
			b := lerp(c1.B, c2.B, t)
			for _, bl := range blobs {
				d := math.Hypot(float64(x)-bl.x, float64(y)-bl.y)
				if d < bl.r {
					k := 0.18 * (1 - d/bl.r)
					r, g, b = r+(255-r)*k, g+(255-g)*k, b+(255-b)*k
				}
			}
			img.Set(x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80})
	return buf.Bytes(), w, h
}

func lerp(a, b uint8, t float64) float64 { return float64(a) + (float64(b)-float64(a))*t }

func hsl(h, s, l float64) color.RGBA {
	f := func(n float64) uint8 {
		k := math.Mod(n+h*12, 12)
		a := s * math.Min(l, 1-l)
		v := l - a*math.Max(-1, math.Min(math.Min(k-3, 9-k), 1))
		return uint8(v * 255)
	}
	return color.RGBA{f(0), f(8), f(4), 255}
}

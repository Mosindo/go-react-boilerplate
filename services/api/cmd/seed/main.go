// Command seed fills a development database with clearly-flagged demo
// members (users.is_demo = TRUE, emails on the reserved .invalid TLD) so the
// app can be tried end to end. It refuses to run when APP_ENV=production.
//
//	go run ./cmd/seed            # (re)create the demo dataset
//	go run ./cmd/seed -purge     # only delete existing demo members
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
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/geo"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const demoDomain = "demo.lueur.invalid"

type demoPerson struct {
	name   string
	gender string
	wants  []string
}

var crowd = []demoPerson{
	{"Camille", "woman", []string{"man"}}, {"Léa", "woman", []string{"man"}}, {"Manon", "woman", []string{"man", "woman"}},
	{"Inès", "woman", []string{"man"}}, {"Chloé", "woman", []string{"woman"}}, {"Sarah", "woman", []string{"man"}},
	{"Jade", "woman", []string{"man", "nonbinary"}}, {"Louise", "woman", []string{"man"}}, {"Zoé", "woman", []string{"man", "woman"}},
	{"Lucas", "man", []string{"woman"}}, {"Hugo", "man", []string{"woman"}}, {"Nathan", "man", []string{"woman", "man"}},
	{"Karim", "man", []string{"woman"}}, {"Théo", "man", []string{"man"}}, {"Malik", "man", []string{"woman"}},
	{"Antoine", "man", []string{"woman", "nonbinary"}}, {"Yanis", "man", []string{"woman"}}, {"Paul", "man", []string{"woman"}},
	{"Sacha", "nonbinary", []string{"woman", "man", "nonbinary"}}, {"Alix", "nonbinary", []string{"woman", "nonbinary"}},
}

var bios = []string{
	"Toujours partant·e pour un café en terrasse et une longue balade.",
	"Je cuisine mieux que je ne chante, mais je chante quand même.",
	"Amoureux·se des petites librairies et des grands espaces.",
	"Week-ends en rando, semaines en mode métro-boulot-concerts.",
	"Je cherche quelqu'un avec qui refaire le monde autour d'un brunch.",
	"Fan de jeux de société, de vieux films et de nouvelles rencontres.",
	"Je collectionne les plantes et les playlists.",
	"Curieux·se de tout, surtout des gens.",
}

var jobs = []string{"Infirmière", "Développeur", "Architecte", "Professeure", "Graphiste", "Chef de projet", "Photographe", "Étudiant", "Libraire", "Ingénieure", ""}

var interestPool = []string{"travel", "hiking", "cooking", "music", "concerts", "cinema", "reading", "art", "photography", "running", "yoga", "climbing", "board-games", "coffee", "wine", "animals", "nature", "theatre"}

func main() {
	purgeOnly := flag.Bool("purge", false, "only delete existing demo members")
	flag.Parse()

	if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") {
		log.Fatal("seed refused: APP_ENV=production. Demo members must never be created in production.")
	}
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	uploadDir := os.Getenv("UPLOAD_DIR")
	if strings.TrimSpace(uploadDir) == "" {
		uploadDir = "./data/uploads"
	}
	password := os.Getenv("SEED_DEMO_PASSWORD")
	if password == "" {
		password = "DemoPassword1"
	}
	centerLat := envFloat("SEED_CENTER_LAT", 48.8566)
	centerLng := envFloat("SEED_CENTER_LNG", 2.3522)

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

	removed, err := purge(ctx, pool, store)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("removed %d existing demo members", removed)
	if *purgeOnly {
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(42, 7))

	// Two ready-to-use accounts that are compatible with each other.
	testers := []demoPerson{{"Alex", "woman", []string{"man"}}, {"Sam", "man", []string{"woman"}}}
	var testerIDs []string
	for i, p := range testers {
		email := fmt.Sprintf("%s@%s", strings.ToLower(p.name), demoDomain)
		id, err := createMember(ctx, pool, store, rng, email, string(hash), p, i, centerLat, centerLng)
		if err != nil {
			log.Fatal(err)
		}
		testerIDs = append(testerIDs, id)
	}

	var crowdIDs []string
	for i, p := range crowd {
		email := fmt.Sprintf("membre%02d@%s", i+1, demoDomain)
		id, err := createMember(ctx, pool, store, rng, email, string(hash), p, i+len(testers), centerLat, centerLng)
		if err != nil {
			log.Fatal(err)
		}
		crowdIDs = append(crowdIDs, id)
	}

	// Half of the compatible crowd already likes each tester, so liking them
	// back produces an instant match.
	likes := 0
	for _, testerID := range testerIDs {
		for i, id := range crowdIDs {
			if i%2 == 0 {
				tag, err := pool.Exec(ctx, `
					INSERT INTO swipes (swiper_id, target_id, action)
					SELECT $1, $2, 'like'
					FROM profiles a JOIN preferences ap ON ap.user_id = a.user_id,
					     profiles b JOIN preferences bp ON bp.user_id = b.user_id
					WHERE a.user_id = $1 AND b.user_id = $2
					  AND b.gender = ANY(ap.interested_in) AND a.gender = ANY(bp.interested_in)
					ON CONFLICT DO NOTHING
				`, id, testerID)
				if err != nil {
					log.Fatal(err)
				}
				likes += int(tag.RowsAffected())
			}
		}
	}

	log.Printf("created %d demo members (%d pending likes on the tester accounts)", len(testers)+len(crowd), likes)
	log.Printf("log in with alex@%s or sam@%s, password %q", demoDomain, demoDomain, password)
}

func purge(ctx context.Context, pool *pgxpool.Pool, store *storage.LocalStore) (int, error) {
	rows, err := pool.Query(ctx, `SELECT p.storage_key FROM photos p JOIN users u ON u.id = p.user_id WHERE u.is_demo`)
	if err != nil {
		return 0, err
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, err
	}
	tag, err := pool.Exec(ctx, `DELETE FROM users WHERE is_demo`)
	if err != nil {
		return 0, err
	}
	for _, k := range keys {
		_ = store.Delete(k)
	}
	return int(tag.RowsAffected()), nil
}

func createMember(ctx context.Context, pool *pgxpool.Pool, store *storage.LocalStore, rng *rand.Rand, email, hash string, p demoPerson, idx int, lat, lng float64) (string, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, is_demo, last_active_at)
		VALUES ($1, $2, TRUE, NOW() - make_interval(hours => $3))
		RETURNING id
	`, email, hash, rng.IntN(72)).Scan(&id); err != nil {
		return "", err
	}

	age := 22 + rng.IntN(18)
	birth := time.Now().AddDate(-age, -rng.IntN(11), -rng.IntN(27))
	// Spread members within ~15 km of the centre.
	angle := rng.Float64() * 2 * math.Pi
	dist := rng.Float64() * 15
	mLat := lat + dist/111*math.Sin(angle)
	mLng := lng + dist/(111*math.Cos(lat*math.Pi/180))*math.Cos(angle)

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, city, latitude, longitude, location_updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, 'Paris', $7, $8, NOW())
	`, id, p.name, birth.Format(time.DateOnly), p.gender, bios[idx%len(bios)], jobs[idx%len(jobs)], geo.Snap(mLat), geo.Snap(mLng)); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, age_min, age_max, max_distance_km)
		VALUES ($1, $2, 18, 60, 50)
	`, id, p.wants); err != nil {
		return "", err
	}
	for _, k := range rng.Perm(len(interestPool))[:3+rng.IntN(4)] {
		if _, err := tx.Exec(ctx, `INSERT INTO user_interests (user_id, interest_slug) VALUES ($1, $2)`, id, interestPool[k]); err != nil {
			return "", err
		}
	}

	photoCount := 1 + rng.IntN(3)
	for pos := 0; pos < photoCount; pos++ {
		data := placeholderPhoto(idx*7 + pos)
		var photoID string
		if err := tx.QueryRow(ctx, `SELECT gen_random_uuid()::text`).Scan(&photoID); err != nil {
			return "", err
		}
		key := photoID + ".jpg"
		if err := store.Put(key, data); err != nil {
			return "", err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO photos (id, user_id, storage_key, position, width, height, size_bytes)
			VALUES ($1, $2, $3, $4, 600, 800, $5)
		`, photoID, id, key, pos, len(data)); err != nil {
			return "", err
		}
	}
	return id, tx.Commit(ctx)
}

// placeholderPhoto draws an abstract warm gradient with a soft silhouette so
// demo members are visibly not real people.
func placeholderPhoto(seed int) []byte {
	const w, h = 600, 800
	palettes := [][2]color.RGBA{
		{{0xF6, 0xA6, 0x7E, 255}, {0x7A, 0x2E, 0x4D, 255}},
		{{0xF2, 0xC9, 0x7D, 255}, {0xB4, 0x4B, 0x3C, 255}},
		{{0xC9, 0xB6, 0xE4, 255}, {0x3E, 0x2C, 0x5A, 255}},
		{{0x9F, 0xD3, 0xC7, 255}, {0x2D, 0x4F, 0x5C, 255}},
		{{0xF4, 0xB6, 0xC2, 255}, {0x6B, 0x2D, 0x3F, 255}},
	}
	pal := palettes[seed%len(palettes)]
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	cx, headY, bodyY := float64(w)/2, float64(h)*0.42, float64(h)*0.95
	for y := 0; y < h; y++ {
		t := float64(y) / h
		for x := 0; x < w; x++ {
			c := color.RGBA{
				R: lerp(pal[0].R, pal[1].R, t), G: lerp(pal[0].G, pal[1].G, t), B: lerp(pal[0].B, pal[1].B, t), A: 255,
			}
			dx := float64(x) - cx
			head := math.Hypot(dx, float64(y)-headY) < 110
			body := math.Hypot(dx/1.25, float64(y)-bodyY) < 230
			if head || body {
				c = color.RGBA{R: lerp(c.R, 255, 0.35), G: lerp(c.G, 255, 0.35), B: lerp(c.B, 255, 0.35), A: 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 82})
	return buf.Bytes()
}

func lerp(a, b uint8, t float64) uint8 {
	return uint8(float64(a) + (float64(b)-float64(a))*t)
}

func envFloat(key string, fallback float64) float64 {
	if v, err := strconv.ParseFloat(strings.TrimSpace(os.Getenv(key)), 64); err == nil {
		return v
	}
	return fallback
}

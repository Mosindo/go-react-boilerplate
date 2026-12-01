// Command seed inserts clearly-labelled demonstration members so the app can
// be tried locally. It refuses to run when APP_ENV=production.
//
// Demo members are flagged with users.is_demo = TRUE, use e-mails under the
// reserved ".invalid" TLD, and their bio starts with "[Démo]".
//
// Usage (from services/api):
//
//	go run ./cmd/seed                         # 24 demo members around Paris
//	go run ./cmd/seed -count 40 -lat 45.76 -lng 4.84
//	go run ./cmd/seed -likes-for you@example.com   # half of them already like you
//	go run ./cmd/seed -reset                  # delete every demo member
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"math/rand"
	"os"
	"strings"
	"time"

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/media"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var firstNames = map[string][]string{
	"woman":     {"Camille", "Léa", "Inès", "Chloé", "Manon", "Sarah", "Jade", "Louise", "Emma", "Zoé", "Nina", "Alice"},
	"man":       {"Lucas", "Hugo", "Nathan", "Théo", "Louis", "Gabriel", "Arthur", "Jules", "Adam", "Raphaël", "Malo", "Sacha"},
	"nonbinary": {"Charlie", "Alex", "Sam", "Eden", "Noa", "Andréa"},
}

var bios = []string{
	"Amateur·rice de brunchs le dimanche et de longues balades.",
	"Toujours partant·e pour un concert improvisé.",
	"Je cherche quelqu'un avec qui refaire le monde autour d'un café.",
	"Fan de randonnée, de bons livres et de soirées jeux.",
	"Je cuisine mieux que je ne chante, promis.",
	"Curieux·se de tout, surtout des gens.",
}

var occupations = []string{"Architecte", "Infirmier·ère", "Développeur·se", "Professeur·e", "Photographe", "Chef·fe de projet", "Étudiant·e", "Graphiste"}
var goals = []string{"long_term", "short_term", "friendship", "unsure"}
var interestSlugs = []string{"hiking", "cooking", "music", "concerts", "cinema", "reading", "travel", "photography", "art", "yoga", "running", "board_games", "coffee", "wine", "nature", "animals"}

func main() {
	count := flag.Int("count", 24, "number of demo members to create")
	lat := flag.Float64("lat", 48.8566, "center latitude")
	lng := flag.Float64("lng", 2.3522, "center longitude")
	radius := flag.Float64("radius", 15, "spread radius in km")
	likesFor := flag.String("likes-for", "", "e-mail of a real account that half of the demo members will like")
	reset := flag.Bool("reset", false, "delete all demo members and exit")
	flag.Parse()

	if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		log.Fatal("refusing to seed demo data when APP_ENV=production")
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./data/uploads"
	}

	ctx := context.Background()
	pool, err := db.ConnectWithRetry(ctx, dbURL, 30*time.Second, time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := db.RunMigrations(ctx, pool); err != nil {
		log.Fatal(err)
	}
	storage, err := media.NewLocalStorage(uploadDir)
	if err != nil {
		log.Fatal(err)
	}

	if *reset {
		n, err := deleteDemo(ctx, pool, storage)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("deleted %d demo members", n)
		return
	}

	password := os.Getenv("SEED_PASSWORD")
	if password == "" {
		password = "Demo12345"
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}

	var likeTarget string
	if *likesFor != "" {
		err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1 AND is_demo = FALSE`, strings.ToLower(strings.TrimSpace(*likesFor))).Scan(&likeTarget)
		if err != nil {
			log.Fatalf("account %q not found: %v", *likesFor, err)
		}
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	genders := []string{"woman", "man", "woman", "man", "nonbinary"}
	created := 0
	for i := 0; i < *count; i++ {
		gender := genders[i%len(genders)]
		names := firstNames[gender]
		name := names[rng.Intn(len(names))]
		email := fmt.Sprintf("demo-%d-%d@demo.accord.invalid", time.Now().Unix(), i)
		age := 21 + rng.Intn(24)
		birthdate := time.Now().AddDate(-age, -rng.Intn(11), -rng.Intn(27))
		plat, plng := scatter(rng, *lat, *lng, *radius)

		userID, err := createMember(ctx, pool, storage, rng, member{
			email: email, hash: string(hash), name: name, gender: gender, birthdate: birthdate,
			lat: plat, lng: plng,
		})
		if err != nil {
			log.Fatalf("create demo member: %v", err)
		}
		if likeTarget != "" && i%2 == 0 {
			if _, err := pool.Exec(ctx, `INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, 'like') ON CONFLICT DO NOTHING`, userID, likeTarget); err != nil {
				log.Fatal(err)
			}
		}
		created++
	}
	log.Printf("created %d demo members (password %q)", created, password)
}

type member struct {
	email, hash, name, gender string
	birthdate                 time.Time
	lat, lng                  float64
}

func createMember(ctx context.Context, pool *pgxpool.Pool, storage media.Storage, rng *rand.Rand, m member) (string, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, organization_id, is_demo)
		VALUES ($1, $2, (SELECT id FROM organizations WHERE slug = 'default'), TRUE)
		RETURNING id
	`, m.email, m.hash).Scan(&userID); err != nil {
		return "", err
	}
	bio := "[Démo] " + bios[rng.Intn(len(bios))]
	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, occupation, relationship_goal, city, latitude, longitude, location_updated_at, last_active_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'Démo', ROUND($8::numeric, 2), ROUND($9::numeric, 2), NOW(), NOW() - make_interval(hours => $10))
	`, userID, m.name, m.birthdate, m.gender, bio, occupations[rng.Intn(len(occupations))], goals[rng.Intn(len(goals))], m.lat, m.lng, rng.Intn(72)); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO preferences (user_id, max_distance_km) VALUES ($1, 100)`, userID); err != nil {
		return "", err
	}
	picked := rng.Perm(len(interestSlugs))[:3+rng.Intn(3)]
	slugs := make([]string, len(picked))
	for i, p := range picked {
		slugs[i] = interestSlugs[p]
	}
	if _, err := tx.Exec(ctx, `INSERT INTO user_interests (user_id, interest_id) SELECT $1, id FROM interests WHERE slug = ANY($2::text[])`, userID, slugs); err != nil {
		return "", err
	}

	for pos := 0; pos < 2; pos++ {
		raw := avatar(rng, 600, 800)
		img, err := media.ProcessPhoto(raw)
		if err != nil {
			return "", err
		}
		key, err := media.NewPhotoKey()
		if err != nil {
			return "", err
		}
		if err := storage.Save(ctx, key, img.Data); err != nil {
			return "", err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO photos (user_id, storage_key, position, width, height, size_bytes)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, userID, key, pos, img.Width, img.Height, len(img.Data)); err != nil {
			return "", err
		}
	}
	return userID, tx.Commit(ctx)
}

func deleteDemo(ctx context.Context, pool *pgxpool.Pool, storage media.Storage) (int64, error) {
	rows, err := pool.Query(ctx, `SELECT p.storage_key FROM photos p JOIN users u ON u.id = p.user_id WHERE u.is_demo`)
	if err != nil {
		return 0, err
	}
	var keys []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			rows.Close()
			return 0, err
		}
		keys = append(keys, k)
	}
	rows.Close()
	tag, err := pool.Exec(ctx, `DELETE FROM users WHERE is_demo`)
	if err != nil {
		return 0, err
	}
	for _, k := range keys {
		_ = storage.Delete(ctx, k)
	}
	return tag.RowsAffected(), nil
}

// scatter returns a random point within radiusKm of the center.
func scatter(rng *rand.Rand, lat, lng, radiusKm float64) (float64, float64) {
	r := radiusKm * math.Sqrt(rng.Float64())
	theta := rng.Float64() * 2 * math.Pi
	dLat := r * math.Cos(theta) / 111.0
	dLng := r * math.Sin(theta) / (111.0 * math.Cos(lat*math.Pi/180))
	return lat + dLat, lng + dLng
}

// avatar draws an abstract, warm-toned portrait placeholder (gradient and a
// soft silhouette) so demo profiles have real image files without shipping
// third-party pictures.
func avatar(rng *rand.Rand, w, h int) []byte {
	palette := [][2]color.RGBA{
		{{0xE8, 0x6A, 0x4F, 255}, {0x3B, 0x1F, 0x2B, 255}},
		{{0xF2, 0xB7, 0x7C, 255}, {0x6B, 0x2E, 0x3A, 255}},
		{{0x8F, 0xB9, 0x9C, 255}, {0x24, 0x3B, 0x36, 255}},
		{{0xC9, 0x8B, 0xB9, 255}, {0x35, 0x22, 0x4A, 255}},
		{{0x7F, 0xA7, 0xD9, 255}, {0x1E, 0x2A, 0x45, 255}},
	}
	pair := palette[rng.Intn(len(palette))]
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	cx, headY, headR := float64(w)/2, float64(h)*0.42, float64(w)*0.18
	shoulderY := float64(h) * 0.95
	for y := 0; y < h; y++ {
		t := float64(y) / float64(h)
		base := lerp(pair[0], pair[1], t)
		for x := 0; x < w; x++ {
			c := base
			dx, dy := float64(x)-cx, float64(y)-headY
			inHead := dx*dx+dy*dy < headR*headR
			sx, sy := (float64(x)-cx)/(float64(w)*0.38), (float64(y)-shoulderY)/(float64(h)*0.32)
			inBody := sx*sx+sy*sy < 1
			if inHead || inBody {
				c = lerp(c, color.RGBA{255, 248, 240, 255}, 0.28)
			}
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func lerp(a, b color.RGBA, t float64) color.RGBA {
	mix := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255}
}

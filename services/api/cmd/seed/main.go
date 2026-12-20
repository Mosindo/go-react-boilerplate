// Command seed creates demonstration accounts for local testing.
//
// Demo accounts are flagged with users.is_demo, use the reserved
// "@demo.meetsme.invalid" email domain (".invalid" can never be a real
// mailbox), say so in their bio and have abstract generated pictures instead
// of photos of people. The command refuses to run when APP_ENV=production.
//
//	go run ./cmd/seed            # create demo profiles around Paris
//	go run ./cmd/seed -purge     # delete every demo account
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
	"os"
	"strings"
	"time"

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/imageproc"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	demoDomain   = "demo.meetsme.invalid"
	demoPassword = "Demo12345"
)

type demo struct {
	name, gender, goal, city, job string
	age                           int
	interestedIn                  []string
	interests                     []string
	dLat, dLon                    float64
	hue                           float64
}

var demos = []demo{
	{"Camille", "woman", "long_term", "Paris", "Architecte", 29, []string{"man", "woman"}, []string{"travel", "art", "coffee"}, 0.01, 0.02, 12},
	{"Léa", "woman", "undecided", "Paris", "Infirmière", 26, []string{"man"}, []string{"yoga", "cooking", "series"}, -0.03, 0.01, 340},
	{"Inès", "woman", "friendship", "Montreuil", "Développeuse", 31, []string{"woman", "nonbinary"}, []string{"tech", "climbing", "board_games"}, 0.02, 0.08, 280},
	{"Chloé", "woman", "long_term", "Boulogne", "Avocate", 34, []string{"man"}, []string{"wine", "theatre", "running"}, -0.01, -0.08, 20},
	{"Sarah", "woman", "short_term", "Paris", "Photographe", 27, []string{"man", "woman"}, []string{"photography", "concerts", "surf"}, 0.04, -0.02, 200},
	{"Lucas", "man", "long_term", "Paris", "Professeur", 30, []string{"woman"}, []string{"reading", "hiking", "cinema"}, 0.00, 0.03, 160},
	{"Hugo", "man", "undecided", "Vincennes", "Chef cuisinier", 28, []string{"woman"}, []string{"cooking", "wine", "football"}, -0.02, 0.09, 40},
	{"Nathan", "man", "friendship", "Paris", "Musicien", 25, []string{"woman", "man"}, []string{"music", "concerts", "gaming"}, 0.03, 0.00, 260},
	{"Karim", "man", "long_term", "Saint-Denis", "Ingénieur", 33, []string{"woman"}, []string{"cycling", "tech", "travel"}, 0.08, 0.02, 120},
	{"Thomas", "man", "short_term", "Paris", "Designer", 32, []string{"man"}, []string{"art", "fashion", "dance"}, -0.04, 0.04, 300},
	{"Alex", "nonbinary", "undecided", "Paris", "Illustrateur·rice", 27, []string{"woman", "man", "nonbinary"}, []string{"art", "animals", "meditation"}, 0.01, -0.04, 180},
	{"Sam", "nonbinary", "long_term", "Ivry", "Libraire", 35, []string{"woman", "nonbinary"}, []string{"reading", "gardening", "volunteering"}, -0.06, 0.03, 90},
}

func main() {
	purge := flag.Bool("purge", false, "delete all demo accounts and exit")
	lat := flag.Float64("lat", 48.8566, "latitude of the demo area")
	lon := flag.Float64("lon", 2.3522, "longitude of the demo area")
	flag.Parse()

	if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") {
		log.Fatal("refusing to seed demo data when APP_ENV=production")
	}
	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./data/uploads"
	}

	ctx := context.Background()
	pool, err := db.Connect(ctx, dsn)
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

	if err := purgeDemo(ctx, pool, store); err != nil {
		log.Fatal(err)
	}
	if *purge {
		log.Print("demo accounts deleted")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(demoPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	for _, d := range demos {
		if err := createDemo(ctx, pool, store, d, string(hash), *lat, *lon); err != nil {
			log.Fatalf("seed %s: %v", d.name, err)
		}
	}
	log.Printf("created %d demo profiles (emails <name>@%s, password %s)", len(demos), demoDomain, demoPassword)
}

func purgeDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Store) error {
	rows, err := pool.Query(ctx, `
		SELECT ph.storage_key FROM photos ph JOIN users u ON u.id = ph.user_id WHERE u.is_demo
	`)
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
	if _, err := pool.Exec(ctx, `DELETE FROM users WHERE is_demo`); err != nil {
		return err
	}
	for _, k := range keys {
		_ = store.Delete(k)
	}
	return nil
}

func createDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Store, d demo, hash string, lat, lon float64) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	email := strings.ToLower(asciiName(d.name)) + "@" + demoDomain
	var userID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, is_demo) VALUES ($1, $2, TRUE) RETURNING id
	`, email, hash).Scan(&userID); err != nil {
		return err
	}
	birth := time.Now().AddDate(-d.age, -2, 0)
	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, city, job_title, relationship_goal, latitude, longitude, location_updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, round($9::numeric, 2), round($10::numeric, 2), NOW())
	`, userID, d.name, birth, d.gender,
		"Profil de démonstration — ce compte n'appartient à personne.", d.city, d.job, d.goal, lat+d.dLat, lon+d.dLon); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, min_age, max_age, max_distance_km) VALUES ($1, $2, 18, 60, 100)
	`, userID, d.interestedIn); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO user_interests (user_id, interest_id) SELECT $1, id FROM interests WHERE slug = ANY($2)
	`, userID, d.interests); err != nil {
		return err
	}
	for i := 0; i < 2; i++ {
		img, err := imageproc.Process(gradient(d.hue + float64(i*35)))
		if err != nil {
			return err
		}
		key, err := storage.NewKey()
		if err != nil {
			return err
		}
		if err := store.Put(key, img.Data); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO photos (user_id, storage_key, position, width, height, size_bytes) VALUES ($1, $2, $3, $4, $5, $6)
		`, userID, key, i, img.Width, img.Height, len(img.Data)); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// gradient renders an abstract warm gradient: demo profiles never use
// pictures of real people.
func gradient(hue float64) []byte {
	const w, h = 600, 800
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := float64(y)/h*0.7 + float64(x)/w*0.3
			r, g, b := hsl(math.Mod(hue+t*40, 360), 0.55, 0.35+0.3*t)
			img.Set(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func hsl(h, s, l float64) (uint8, uint8, uint8) {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return uint8((r + m) * 255), uint8((g + m) * 255), uint8((b + m) * 255)
}

func asciiName(s string) string {
	return strings.NewReplacer("é", "e", "è", "e", "ê", "e", "ï", "i", "î", "i", "à", "a", "ç", "c").Replace(s)
}

func init() {
	log.SetFlags(0)
	log.SetPrefix(fmt.Sprintf("[seed %s] ", time.Now().Format("15:04:05")))
}

// Command seed creates clearly-labelled demo profiles for local testing.
//
// Demo accounts use the reserved ".invalid" TLD, are flagged users.is_demo
// (the app shows a "Profil démo" badge) and the command refuses to run with
// APP_ENV=production.
//
//	go run ./cmd/seed                         # 24 demo profiles around Paris
//	go run ./cmd/seed -like you@example.com   # half of them already like you
//	go run ./cmd/seed -purge                  # remove every demo profile
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"log"
	"math"
	mrand "math/rand/v2"
	"os"
	"strings"
	"time"

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type demoPerson struct {
	name   string
	gender string
	likes  []string
	job    string
	bio    string
}

var people = []demoPerson{
	{"Camille", "woman", []string{"man"}, "Architecte", "Toujours partante pour un brunch ou une expo photo."},
	{"Léa", "woman", []string{"man", "woman"}, "Infirmière", "Randonnées le week-end, séries le soir."},
	{"Manon", "woman", []string{"man"}, "Professeure de musique", "Je joue du piano et je cherche quelqu'un pour les concerts."},
	{"Inès", "woman", []string{"woman"}, "Data analyst", "Cuisine du monde et jeux de société."},
	{"Chloé", "woman", []string{"man"}, "Journaliste", "Curieuse de tout, surtout des bonnes adresses."},
	{"Sarah", "woman", []string{"man", "nonbinary"}, "Kinésithérapeute", "Yoga le matin, café en terrasse l'après-midi."},
	{"Jade", "woman", []string{"man"}, "Graphiste", "Je dessine, je voyage, je recommence."},
	{"Louise", "woman", []string{"man", "woman"}, "Avocate", "Fan de théâtre et de longues balades."},
	{"Alice", "woman", []string{"man"}, "Ingénieure", "Escalade, podcasts et pâtisserie."},
	{"Emma", "woman", []string{"man"}, "Libraire", "Lectrice compulsive, cherche partenaire de lecture."},
	{"Lucas", "man", []string{"woman"}, "Chef de projet", "Vélo, cuisine italienne et concerts."},
	{"Hugo", "man", []string{"woman"}, "Photographe", "Toujours un appareil à la main."},
	{"Louis", "man", []string{"woman", "man"}, "Développeur", "Jeux vidéo, randonnée et bons restaurants."},
	{"Gabriel", "man", []string{"woman"}, "Médecin", "Je cours le dimanche et je cuisine le samedi."},
	{"Arthur", "man", []string{"man"}, "Comédien", "Théâtre, cinéma et soirées entre amis."},
	{"Jules", "man", []string{"woman"}, "Boulanger", "Levé tôt, mais toujours partant pour un dîner."},
	{"Nathan", "man", []string{"woman"}, "Enseignant", "Passionné d'histoire et de voyages."},
	{"Raphaël", "man", []string{"woman", "nonbinary"}, "Musicien", "Guitare, vinyles et marchés du dimanche."},
	{"Adam", "man", []string{"woman"}, "Pompier", "Sportif, bon vivant, amoureux des animaux."},
	{"Théo", "man", []string{"woman"}, "Biologiste", "Plongée, sciences et documentaires."},
	{"Sacha", "nonbinary", []string{"woman", "man", "nonbinary"}, "Illustratrice", "Peinture, jardinage et thé."},
	{"Charlie", "nonbinary", []string{"woman", "nonbinary"}, "Barista", "Je connais les meilleurs cafés de la ville."},
	{"Alex", "nonbinary", []string{"man", "nonbinary"}, "Traducteur", "Langues, voyages et cuisine végétarienne."},
	{"Noa", "woman", []string{"man"}, "Danseuse", "La danse, c'est ma façon de parler."},
}

var palettes = [][2]color.RGBA{
	{{0xE8, 0x73, 0x5A, 255}, {0xF6, 0xC1, 0x9E, 255}},
	{{0x6B, 0x4E, 0x71, 255}, {0xD8, 0xA7, 0xB1, 255}},
	{{0x2F, 0x5D, 0x62, 255}, {0xA7, 0xC4, 0xA0, 255}},
	{{0x8C, 0x5E, 0x58, 255}, {0xE9, 0xD5, 0xCA, 255}},
	{{0x3D, 0x40, 0x5B, 255}, {0xF1, 0x96, 0x7F, 255}},
}

func main() {
	likeEmail := flag.String("like", "", "email of an existing account that half of the demo profiles will like")
	purge := flag.Bool("purge", false, "only delete existing demo profiles")
	flag.Parse()

	if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		log.Fatal("refusing to seed demo data with APP_ENV=production")
	}
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./data/uploads"
	}
	password := os.Getenv("SEED_DEMO_PASSWORD")
	if password == "" {
		password = "DemoPassword1"
	}
	centerLat, centerLng := envFloat("SEED_LAT", 48.8566), envFloat("SEED_LNG", 2.3522)

	ctx := context.Background()
	pool, err := db.ConnectWithRetry(ctx, dbURL, 15*time.Second, time.Second)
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

	removed, err := purgeDemo(ctx, pool, store)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("removed %d existing demo profiles", removed)
	if *purge {
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}

	var likeTarget string
	if *likeEmail != "" {
		err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1 AND NOT is_demo`, strings.ToLower(strings.TrimSpace(*likeEmail))).Scan(&likeTarget)
		if err != nil {
			log.Fatalf("account %s not found: create it in the app first", *likeEmail)
		}
	}

	rng := mrand.New(mrand.NewPCG(42, 7))
	var interestIDs []int
	rows, err := pool.Query(ctx, `SELECT id FROM interests ORDER BY id`)
	if err != nil {
		log.Fatal(err)
	}
	for rows.Next() {
		var id int
		_ = rows.Scan(&id)
		interestIDs = append(interestIDs, id)
	}
	rows.Close()

	for i, p := range people {
		email := fmt.Sprintf("demo+%02d@meetsme.invalid", i+1)
		age := 22 + rng.IntN(20)
		birthdate := time.Now().AddDate(-age, -rng.IntN(11), -rng.IntN(27)).Format("2006-01-02")
		// Spread profiles within ~15 km of the center, already on the ~1 km grid.
		lat := math.Round((centerLat+(rng.Float64()-0.5)*0.25)*100) / 100
		lng := math.Round((centerLng+(rng.Float64()-0.5)*0.35)*100) / 100

		tx, err := pool.Begin(ctx)
		if err != nil {
			log.Fatal(err)
		}
		var userID string
		if err := tx.QueryRow(ctx, `
			INSERT INTO users (email, password_hash, is_demo, last_active_at)
			VALUES ($1, $2, TRUE, NOW() - make_interval(hours => $3))
			RETURNING id
		`, email, string(hash), rng.IntN(96)).Scan(&userID); err != nil {
			log.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, city, latitude, longitude, location_updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, 'Paris', $7, $8, NOW())
		`, userID, p.name, birthdate, p.gender, p.bio, p.job, lat, lng); err != nil {
			log.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO preferences (user_id, interested_in, age_min, age_max, max_distance_km)
			VALUES ($1, $2, 18, 60, 80)
		`, userID, p.likes); err != nil {
			log.Fatal(err)
		}
		picked := map[int]bool{}
		for len(picked) < 4 && len(interestIDs) > 0 {
			picked[interestIDs[rng.IntN(len(interestIDs))]] = true
		}
		for id := range picked {
			if _, err := tx.Exec(ctx, `INSERT INTO user_interests (user_id, interest_id) VALUES ($1, $2)`, userID, id); err != nil {
				log.Fatal(err)
			}
		}
		for pos := 0; pos < 2; pos++ {
			data := demoPhoto(rng, i+pos)
			key := newKey()
			if err := store.Put(ctx, key, data); err != nil {
				log.Fatal(err)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO photos (user_id, position, storage_key, mime_type, width, height, size_bytes)
				VALUES ($1, $2, $3, 'image/jpeg', 720, 960, $4)
			`, userID, pos, key, len(data)); err != nil {
				log.Fatal(err)
			}
		}
		if likeTarget != "" && i%2 == 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, 'like')
				ON CONFLICT DO NOTHING
			`, userID, likeTarget); err != nil {
				log.Fatal(err)
			}
		}
		if err := tx.Commit(ctx); err != nil {
			log.Fatal(err)
		}
	}
	log.Printf("created %d demo profiles (password for demo+NN@meetsme.invalid: from SEED_DEMO_PASSWORD or the documented default)", len(people))
}

func purgeDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Storage) (int, error) {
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
		_ = store.Delete(ctx, k)
	}
	return int(tag.RowsAffected()), nil
}

// demoPhoto renders an abstract, obviously synthetic portrait placeholder.
func demoPhoto(rng *mrand.Rand, variant int) []byte {
	const w, h = 720, 960
	pal := palettes[variant%len(palettes)]
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	cx, cy := float64(w)/2, float64(h)*0.42
	headR := 150.0
	bodyR := 300.0
	for y := 0; y < h; y++ {
		t := float64(y) / h
		for x := 0; x < w; x++ {
			c := lerp(pal[0], pal[1], t)
			dx, dy := float64(x)-cx, float64(y)-cy
			if dx*dx+dy*dy < headR*headR {
				c = lerp(color.RGBA{255, 245, 235, 255}, pal[1], 0.25)
			}
			bx, by := float64(x)-cx, float64(y)-(float64(h)+120)
			if bx*bx+by*by < bodyR*bodyR*1.4 {
				c = lerp(pal[0], color.RGBA{30, 25, 35, 255}, 0.35)
			}
			img.SetRGBA(x, y, c)
		}
	}
	// A few soft dots so each photo differs.
	for i := 0; i < 6; i++ {
		px, py, r := rng.IntN(w), rng.IntN(h/3), 10+rng.IntN(30)
		for y := py - r; y < py+r; y++ {
			for x := px - r; x < px+r; x++ {
				if x >= 0 && y >= 0 && x < w && y < h && (x-px)*(x-px)+(y-py)*(y-py) < r*r {
					img.SetRGBA(x, y, lerp(img.RGBAAt(x, y), color.RGBA{255, 255, 255, 255}, 0.3))
				}
			}
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 82})
	return buf.Bytes()
}

func lerp(a, b color.RGBA, t float64) color.RGBA {
	return color.RGBA{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
		A: 255,
	}
}

func newKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return "photos/" + hex.EncodeToString(b) + ".jpg"
}

func envFloat(key string, fallback float64) float64 {
	var v float64
	if _, err := fmt.Sscanf(os.Getenv(key), "%g", &v); err != nil {
		return fallback
	}
	return v
}

// Command seed creates clearly-labelled demonstration profiles for local
// testing. It refuses to run when APP_ENV=production.
//
// Demo accounts:
//   - use the reserved, non-routable domain demo.lueur.invalid;
//   - have users.is_demo = TRUE, shown as a "Profil de démonstration" badge;
//   - use generated abstract artwork, never pictures of real people.
//
// Usage:
//
//	go run ./cmd/seed                      # 24 profiles around Paris
//	go run ./cmd/seed -lat 45.76 -lon 4.84 # around Lyon
//	go run ./cmd/seed -like you@example.com  # half of them already like you
//	go run ./cmd/seed -purge               # remove every demo account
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
	mathrand "math/rand/v2"
	"os"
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

type persona struct {
	name, gender, job, bio string
}

var personas = []persona{
	{"Léa", "woman", "Architecte", "Toujours partante pour une expo ou un brunch qui s'éternise."},
	{"Hugo", "man", "Développeur", "Je cuisine mieux que je ne code. Enfin, presque."},
	{"Chloé", "woman", "Infirmière", "Randonnées le week-end, séries le soir."},
	{"Lucas", "man", "Professeur de musique", "Guitare, vinyles et longues balades."},
	{"Manon", "woman", "Photographe", "Je cherche la plus belle lumière de la ville."},
	{"Nathan", "man", "Chef de projet", "Fan de jeux de société et de bons restos."},
	{"Inès", "woman", "Avocate", "Escalade le jeudi, cinéma le dimanche."},
	{"Théo", "man", "Kiné", "Coureur du dimanche, cuisinier du samedi."},
	{"Camille", "nonbinary", "Illustrateur·rice", "Dessins, chats et café serré."},
	{"Jade", "woman", "Designer", "Voyager léger, rire beaucoup."},
	{"Louis", "man", "Ingénieur", "Vélo, sciences et documentaires."},
	{"Sarah", "woman", "Journaliste", "Toujours un livre dans le sac."},
	{"Gabriel", "man", "Pâtissier", "Je ramène toujours le dessert."},
	{"Alice", "woman", "Vétérinaire", "Les animaux d'abord, puis le reste."},
	{"Arthur", "man", "Comédien", "Théâtre, impro et fous rires."},
	{"Eden", "nonbinary", "Bibliothécaire", "Poésie, jardinage et thé."},
	{"Zoé", "woman", "Data scientist", "Les chiffres le jour, la danse le soir."},
	{"Jules", "man", "Menuisier", "Je fabrique des choses avec mes mains."},
	{"Lina", "woman", "Sage-femme", "Nature, yoga et bonnes ondes."},
	{"Adam", "man", "Barista", "Je vous ferai le meilleur flat white."},
	{"Rose", "woman", "Traductrice", "Cinq langues, un seul accent."},
	{"Noah", "man", "Pompier", "Sportif et grand sensible."},
	{"Lou", "woman", "Fleuriste", "Les fleurs disent tout."},
	{"Sacha", "nonbinary", "Musicien·ne", "Concerts, festivals et nuits blanches."},
}

func main() {
	count := flag.Int("count", 24, "number of demo profiles (max 24)")
	lat := flag.Float64("lat", 48.8566, "latitude of the area to populate")
	lon := flag.Float64("lon", 2.3522, "longitude of the area to populate")
	radius := flag.Float64("radius", 15, "spread radius in km")
	likeEmail := flag.String("like", "", "e-mail of an existing account that half of the demo profiles will like")
	purge := flag.Bool("purge", false, "only delete existing demo accounts")
	flag.Parse()

	if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		log.Fatal("refusing to seed demo data with APP_ENV=production")
	}
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	storageDir := os.Getenv("STORAGE_DIR")
	if storageDir == "" {
		storageDir = "./data/uploads"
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
	store, err := storage.NewLocalStore(storageDir)
	if err != nil {
		log.Fatal(err)
	}

	removed, err := purgeDemo(ctx, pool, store)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("removed %d previous demo accounts", removed)
	if *purge {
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

	var likeUserID string
	if *likeEmail != "" {
		err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, strings.ToLower(strings.TrimSpace(*likeEmail))).Scan(&likeUserID)
		if err != nil {
			log.Fatalf("account %s not found: %v", *likeEmail, err)
		}
	}

	n := min(*count, len(personas))
	rng := mathrand.New(mathrand.NewPCG(42, uint64(time.Now().UnixNano())))
	for i := 0; i < n; i++ {
		p := personas[i]
		id, err := createDemo(ctx, pool, store, rng, i, p, string(hash), *lat, *lon, *radius)
		if err != nil {
			log.Fatalf("create %s: %v", p.name, err)
		}
		if likeUserID != "" && i%2 == 0 {
			if _, err := pool.Exec(ctx, `
				INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, 'like') ON CONFLICT DO NOTHING
			`, id, likeUserID); err != nil {
				log.Fatal(err)
			}
		}
	}
	log.Printf("created %d demo profiles (password %q, e-mails demo-N@%s)", n, password, demoDomain)
}

func purgeDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Store) (int, error) {
	rows, err := pool.Query(ctx, `
		SELECT ph.storage_key FROM photos ph JOIN users u ON u.id = ph.user_id WHERE u.is_demo
	`)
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
		_ = store.Delete(ctx, k)
	}
	return int(tag.RowsAffected()), nil
}

func createDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Store, rng *mathrand.Rand, i int, p persona, hash string, lat, lon, radius float64) (string, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id string
	email := fmt.Sprintf("demo-%d@%s", i+1, demoDomain)
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, is_demo, last_active_at)
		VALUES ($1, $2, TRUE, NOW() - make_interval(hours => $3))
		RETURNING id
	`, email, hash, rng.IntN(96)).Scan(&id); err != nil {
		return "", err
	}

	age := 22 + rng.IntN(20)
	birthdate := time.Now().AddDate(-age, -rng.IntN(11), -rng.IntN(27))
	angle := rng.Float64() * 2 * math.Pi
	dist := math.Sqrt(rng.Float64()) * radius
	pLat := lat + dist/111*math.Sin(angle)
	pLon := lon + dist/(111*math.Cos(lat*math.Pi/180))*math.Cos(angle)
	pLat, pLon = geo.Coarsen(pLat, pLon)

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, city, latitude, longitude, location_updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, 'Démo', $7, $8, NOW())
	`, id, p.name, birthdate, p.gender, p.bio, p.job, pLat, pLon); err != nil {
		return "", err
	}

	// Everyone in the demo set is open to every gender so any tester finds matches.
	if _, err := tx.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, age_min, age_max, max_distance_km)
		VALUES ($1, ARRAY['woman','man','nonbinary'], 18, 99, 100)
	`, id); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO user_interests (user_id, interest_id)
		SELECT $1, id FROM interests ORDER BY random() LIMIT $2
	`, id, 3+rng.IntN(4)); err != nil {
		return "", err
	}

	for pos := 0; pos < 2; pos++ {
		data := artwork(rng, 720, 960)
		suffix := make([]byte, 16)
		_, _ = rand.Read(suffix)
		key := "photos/" + id + "/" + hex.EncodeToString(suffix) + ".jpg"
		if err := store.Put(ctx, key, bytes.NewReader(data)); err != nil {
			return "", err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO photos (user_id, position, storage_key, mime_type, size_bytes, width, height)
			VALUES ($1, $2, $3, 'image/jpeg', $4, 720, 960)
		`, id, pos, key, len(data)); err != nil {
			return "", err
		}
	}
	return id, tx.Commit(ctx)
}

// artwork renders an abstract warm gradient with soft discs: obviously not a
// photograph of a person.
func artwork(rng *mathrand.Rand, w, h int) []byte {
	palette := [][3]float64{{226, 114, 91}, {244, 162, 97}, {131, 56, 236}, {42, 157, 143}, {233, 196, 106}, {88, 24, 69}}
	a := palette[rng.IntN(len(palette))]
	b := palette[rng.IntN(len(palette))]
	type disc struct{ x, y, r float64 }
	discs := make([]disc, 4)
	for i := range discs {
		discs[i] = disc{rng.Float64() * float64(w), rng.Float64() * float64(h), 60 + rng.Float64()*180}
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		t := float64(y) / float64(h)
		for x := 0; x < w; x++ {
			c := [3]float64{}
			for k := 0; k < 3; k++ {
				c[k] = a[k]*(1-t) + b[k]*t
			}
			for _, d := range discs {
				dx, dy := float64(x)-d.x, float64(y)-d.y
				if dist := math.Sqrt(dx*dx + dy*dy); dist < d.r {
					glow := 0.25 * (1 - dist/d.r)
					for k := 0; k < 3; k++ {
						c[k] = c[k]*(1-glow) + 255*glow
					}
				}
			}
			img.Set(x, y, color.RGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), 255})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80})
	return buf.Bytes()
}

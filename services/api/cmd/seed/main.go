// Command seed creates clearly-flagged demo members for local development.
//
// Demo accounts have users.is_demo = TRUE, an e-mail under the reserved ".invalid" TLD and
// a visible "Profil de démonstration" badge in the app. The API never shows them when
// APP_ENV=production, and this command refuses to run in production.
package main

import (
	"bytes"
	"context"
	crand "crypto/rand"
	"encoding/hex"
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

	"example.com/api/internal/features/photos"
	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type demo struct {
	name, gender, bio, city string
	age                     int
	seeking                 []string
	interests               []int
}

var demos = []demo{
	{"Camille", "woman", "Toujours partante pour un brunch ou une expo photo.", "Paris 11e", 29, []string{"man", "woman"}, []int{10, 11, 25}},
	{"Hugo", "man", "Ingénieur le jour, pianiste le soir. Cherche quelqu'un qui rit à mes blagues nulles.", "Paris 18e", 32, []string{"woman"}, []int{4, 5, 29}},
	{"Inès", "woman", "Randonneuse du dimanche, lectrice compulsive.", "Montreuil", 27, []string{"man"}, []int{1, 8, 26}},
	{"Lucas", "man", "Cuisine italienne, vélo, et vieux films.", "Paris 10e", 30, []string{"woman"}, []int{2, 6, 15}},
	{"Manon", "woman", "Danseuse amatrice, bénévole, curieuse de tout.", "Vincennes", 26, []string{"man", "nonbinary"}, []int{13, 28, 30}},
	{"Noah", "man", "Grimpeur, amateur de café de spécialité.", "Paris 20e", 28, []string{"woman", "man"}, []int{16, 25, 3}},
	{"Sacha", "nonbinary", "Illustrateur·ice, jeux de société et longues balades.", "Pantin", 31, []string{"woman", "man", "nonbinary"}, []int{11, 22, 1}},
	{"Léa", "woman", "Yoga le matin, séries le soir.", "Boulogne", 34, []string{"man"}, []int{17, 7, 24}},
	{"Thomas", "man", "Prof d'histoire, fan de théâtre et de bonnes tables.", "Paris 5e", 36, []string{"woman"}, []int{12, 32, 8}},
	{"Jade", "woman", "Photographe, toujours un appareil à la main.", "Saint-Denis", 25, []string{"woman"}, []int{10, 3, 5}},
	{"Mathis", "man", "Coureur, nageur, et cuisinier du dimanche.", "Issy", 29, []string{"man"}, []int{14, 19, 2}},
	{"Clara", "woman", "J'adore les marchés, les chats et les langues étrangères.", "Paris 14e", 30, []string{"man", "woman"}, []int{27, 30, 32}},
	{"Adam", "man", "Développeur, gamer, apprenti jardinier.", "Ivry", 27, []string{"woman", "nonbinary"}, []int{23, 29, 26}},
	{"Zoé", "woman", "Musicienne, je cherche quelqu'un pour aller aux concerts.", "Paris 3e", 28, []string{"man", "nonbinary"}, []int{4, 5, 9}},
	{"Nina", "woman", "Méditation, vin nature et voyages en train.", "Paris 9e", 33, []string{"man"}, []int{31, 24, 3}},
	{"Gabriel", "man", "Tennis, cinéma d'auteur, et dîners entre amis.", "Neuilly", 35, []string{"woman"}, []int{21, 6, 2}},
}

func main() {
	likeEmail := flag.String("like-email", "", "make every demo member like this existing account (to test matching alone)")
	password := flag.String("password", envOr("SEED_PASSWORD", "Demo12345"), "password for demo accounts")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.IsProduction() {
		log.Fatal("refusing to seed demo data with APP_ENV=production")
	}
	ctx := context.Background()
	pool, err := db.ConnectWithRetry(ctx, cfg.DatabaseURL, 30*time.Second, time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := db.RunMigrations(ctx, pool); err != nil {
		log.Fatal(err)
	}
	store, err := storage.NewLocalStore(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}

	if err := removeDemoUsers(ctx, pool, store); err != nil {
		log.Fatal(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}

	rng := rand.New(rand.NewSource(42))
	ids := make([]string, 0, len(demos))
	for i, d := range demos {
		id, err := createDemo(ctx, pool, store, rng, i, d, string(hash))
		if err != nil {
			log.Fatalf("create %s: %v", d.name, err)
		}
		ids = append(ids, id)
	}
	fmt.Printf("Created %d demo members (password: %s). Logins: demo1@demo.lueur.invalid … demo%d@demo.lueur.invalid\n", len(ids), *password, len(ids))

	if *likeEmail != "" {
		var target string
		if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, strings.ToLower(strings.TrimSpace(*likeEmail))).Scan(&target); err != nil {
			log.Fatalf("account %s not found: %v", *likeEmail, err)
		}
		for _, id := range ids {
			if _, err := pool.Exec(ctx, `INSERT INTO swipes (from_user_id, to_user_id, action) VALUES ($1, $2, 'like') ON CONFLICT DO NOTHING`, id, target); err != nil {
				log.Fatal(err)
			}
		}
		fmt.Printf("Every demo member now likes %s: like them back in the app to get matches.\n", *likeEmail)
	}
}

func removeDemoUsers(ctx context.Context, pool *pgxpool.Pool, store storage.Store) error {
	rows, err := pool.Query(ctx, `SELECT ph.storage_key FROM photos ph JOIN users u ON u.id = ph.user_id WHERE u.is_demo`)
	if err != nil {
		return err
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `DELETE FROM users WHERE is_demo`); err != nil {
		return err
	}
	for _, k := range keys {
		_ = store.Delete(ctx, k)
	}
	return nil
}

func createDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Store, rng *rand.Rand, i int, d demo, hash string) (string, error) {
	var id string
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		email := fmt.Sprintf("demo%d@demo.lueur.invalid", i+1)
		activeAgo := time.Duration(rng.Intn(72)) * time.Hour
		if err := tx.QueryRow(ctx, `
			INSERT INTO users (email, password_hash, is_demo, last_active_at) VALUES ($1, $2, TRUE, NOW() - $3::interval)
			RETURNING id
		`, email, hash, fmt.Sprintf("%d seconds", int(activeAgo.Seconds()))).Scan(&id); err != nil {
			return err
		}
		birth := time.Now().AddDate(-d.age, -rng.Intn(11), -rng.Intn(27))
		lat := 48.8566 + (rng.Float64()-0.5)*0.12
		lng := 2.3522 + (rng.Float64()-0.5)*0.18
		if _, err := tx.Exec(ctx, `
			INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, city, lat_approx, lng_approx, location_updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, round($7::numeric, 2), round($8::numeric, 2), NOW())
		`, id, d.name, birth, d.gender, d.bio, d.city, lat, lng); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO preferences (user_id, interested_in, age_min, age_max, max_distance_km) VALUES ($1, $2, 18, 60, 100)
		`, id, d.seeking); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO user_interests (user_id, interest_id) SELECT $1, unnest($2::smallint[])`, id, d.interests); err != nil {
			return err
		}
		for pos := 0; pos < 2; pos++ {
			img, err := photos.ProcessImage(artwork(rng, i*7+pos))
			if err != nil {
				return err
			}
			buf := make([]byte, 16)
			if _, err := crand.Read(buf); err != nil {
				return err
			}
			key := hex.EncodeToString(buf) + ".jpg"
			if err := store.Put(ctx, key, img.Data); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO photos (user_id, storage_key, mime_type, size_bytes, width, height, position)
				VALUES ($1, $2, 'image/jpeg', $3, $4, $5, $6)
			`, id, key, len(img.Data), img.Width, img.Height, pos); err != nil {
				return err
			}
		}
		return nil
	})
	return id, err
}

// artwork renders an abstract warm gradient with soft circles: obviously not a real
// person, so demo profiles can never be mistaken for genuine members.
func artwork(rng *rand.Rand, seed int) []byte {
	const w, h = 600, 800
	palette := [][3]float64{{233, 120, 92}, {245, 189, 130}, {121, 88, 140}, {64, 110, 120}, {238, 160, 160}, {180, 200, 160}}
	a := palette[seed%len(palette)]
	b := palette[(seed+2)%len(palette)]
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	type circle struct{ x, y, r float64 }
	circles := make([]circle, 4)
	for i := range circles {
		circles[i] = circle{rng.Float64() * w, rng.Float64() * h, 80 + rng.Float64()*180}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := (float64(x)/w + float64(y)/h) / 2
			light := 0.0
			for _, c := range circles {
				d := math.Hypot(float64(x)-c.x, float64(y)-c.y)
				if d < c.r {
					light += 0.12 * (1 - d/c.r)
				}
			}
			px := func(i int) uint8 {
				v := a[i]*(1-t) + b[i]*t
				v = v + (255-v)*light
				return uint8(math.Min(255, v))
			}
			img.Set(x, y, color.RGBA{px(0), px(1), px(2), 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

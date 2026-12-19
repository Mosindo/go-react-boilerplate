// Command seed creates clearly-labelled demo accounts for local testing.
//
// Demo users are flagged users.is_demo = true, use the reserved
// "demo.lueur.invalid" e-mail domain (RFC 2606: never deliverable), show a
// "Démo" badge in the app and are hidden from real users unless the API runs
// with SHOW_DEMO_PROFILES=true. The command refuses to run in production.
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

	"example.com/api/internal/features/photos"
	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const demoDomain = "demo.lueur.invalid"

type persona struct {
	name   string
	gender string
	bio    string
	job    string
}

var personas = []persona{
	{"Camille", "woman", "Toujours partante pour une expo ou un brunch qui s'éternise.", "Architecte"},
	{"Léa", "woman", "Randonnées le week-end, romans policiers le soir.", "Infirmière"},
	{"Inès", "woman", "Je cuisine mieux que je ne chante, promis.", "Cheffe de projet"},
	{"Manon", "woman", "Amoureuse des marchés, du café filtre et des vieux films.", "Photographe"},
	{"Sarah", "woman", "Escalade, voyages en train et playlists interminables.", "Développeuse"},
	{"Chloé", "woman", "On se fait un concert ?", "Professeure"},
	{"Jade", "woman", "Yoga le matin, jeux de société le soir.", "Kinésithérapeute"},
	{"Nora", "woman", "Curieuse de tout, surtout des bonnes adresses.", "Journaliste"},
	{"Lucas", "man", "Vélo, cinéma coréen et pâtes fraîches maison.", "Ingénieur"},
	{"Hugo", "man", "Je connais tous les bons spots de pique-nique.", "Paysagiste"},
	{"Thomas", "man", "Guitare, randonnée et discussions jusqu'à 2 h du matin.", "Médecin"},
	{"Nathan", "man", "Grand lecteur, petit danseur.", "Libraire"},
	{"Karim", "man", "Football le dimanche, musées le samedi.", "Comptable"},
	{"Louis", "man", "Toujours un appareil photo argentique dans la poche.", "Graphiste"},
	{"Adam", "man", "Je fais le meilleur café de la ville (selon moi).", "Barista"},
	{"Jules", "man", "Course à pied, podcasts et brunchs.", "Avocat"},
	{"Alex", "nonbinary", "Théâtre, jardinage urbain et bonnes ondes.", "Comédien·ne"},
	{"Sacha", "nonbinary", "Toujours un plan pour le week-end.", "Designer"},
	{"Charlie", "nonbinary", "Bénévole, rêveur·se, amateur·rice de thé.", "Éducateur·rice"},
	{"Maël", "nonbinary", "Langues étrangères et cuisine du monde.", "Traducteur·rice"},
}

var palettes = [][2]color.RGBA{
	{{142, 59, 101, 255}, {242, 166, 90, 255}},
	{{46, 64, 87, 255}, {214, 140, 120, 255}},
	{{90, 50, 90, 255}, {230, 200, 160, 255}},
	{{36, 82, 80, 255}, {240, 190, 120, 255}},
	{{120, 40, 60, 255}, {250, 220, 200, 255}},
}

func main() {
	count := flag.Int("count", 20, "number of demo profiles to create (max 20)")
	likeEmail := flag.String("like", "", "e-mail of an existing account every demo profile will like (instant matches when you like them back)")
	lat := flag.Float64("lat", 48.8566, "latitude around which demo profiles are placed")
	lng := flag.Float64("lng", 2.3522, "longitude around which demo profiles are placed")
	password := flag.String("password", "DemoPass2026", "password of the demo accounts")
	reset := flag.Bool("reset", false, "delete existing demo accounts first")
	flag.Parse()

	if strings.EqualFold(os.Getenv("APP_ENV"), config.EnvProduction) {
		log.Fatal("refusing to seed demo data when APP_ENV=production")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	secret := os.Getenv("JWT_SECRET")
	if databaseURL == "" || secret == "" {
		log.Fatal("DATABASE_URL and JWT_SECRET must be set (same values as the API)")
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
	store, err := storage.NewLocal(uploadDir)
	if err != nil {
		log.Fatal(err)
	}
	photoService := photos.NewService(photos.NewPGRepository(pool), store, media.NewSigner([]byte(secret)))

	if *reset {
		if err := deleteDemo(ctx, pool, store); err != nil {
			log.Fatal(err)
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}

	n := *count
	if n > len(personas) {
		n = len(personas)
	}
	rng := rand.New(rand.NewSource(42))
	created := 0
	ids := make([]string, 0, n)
	for i := 0; i < n; i++ {
		p := personas[i]
		email := fmt.Sprintf("%s.%02d@%s", strings.ToLower(asciiName(p.name)), i+1, demoDomain)
		var userID string
		err := pool.QueryRow(ctx, `
			INSERT INTO users (email, password_hash, is_demo) VALUES ($1, $2, TRUE)
			ON CONFLICT (email) DO NOTHING RETURNING id
		`, email, string(hash)).Scan(&userID)
		if err != nil {
			continue // already seeded
		}
		age := 22 + rng.Intn(22)
		birth := time.Now().AddDate(-age, -rng.Intn(11), -rng.Intn(27))
		dLat := (rng.Float64() - 0.5) * 0.3
		dLng := (rng.Float64() - 0.5) * 0.4
		if _, err := pool.Exec(ctx, `
			INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, city, latitude, longitude, location_updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, 'Démo', $7, $8, NOW())
		`, userID, p.name, birth.Format("2006-01-02"), p.gender, p.bio, p.job,
			math.Round((*lat+dLat)*100)/100, math.Round((*lng+dLng)*100)/100); err != nil {
			log.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO preferences (user_id, interested_in, age_min, age_max, max_distance_km)
			VALUES ($1, ARRAY['woman','man','nonbinary'], 18, 99, 100)
		`, userID); err != nil {
			log.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO user_interests (user_id, interest_id)
			SELECT $1, id FROM interests ORDER BY md5(id::text || $2) LIMIT 4
		`, userID, p.name); err != nil {
			log.Fatal(err)
		}
		for k := 0; k < 2; k++ {
			img, err := demoImage(rng, palettes[(i+k)%len(palettes)])
			if err != nil {
				log.Fatal(err)
			}
			if _, err := photoService.Upload(ctx, userID, img); err != nil {
				log.Fatal(err)
			}
		}
		ids = append(ids, userID)
		created++
	}

	if *likeEmail != "" {
		var targetID string
		if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, strings.ToLower(strings.TrimSpace(*likeEmail))).Scan(&targetID); err != nil {
			log.Fatalf("account %s not found: register it in the app first", *likeEmail)
		}
		tag, err := pool.Exec(ctx, `
			INSERT INTO swipes (swiper_id, target_id, direction)
			SELECT id, $1, 'like' FROM users WHERE is_demo AND id <> $1
			ON CONFLICT DO NOTHING
		`, targetID)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("%d demo profiles now like %s", tag.RowsAffected(), *likeEmail)
	}

	log.Printf("created %d demo profiles (password %q, e-mails *@%s)", created, *password, demoDomain)
	if len(ids) > 0 {
		log.Print("remember: real accounts only see demo profiles when the API runs with SHOW_DEMO_PROFILES=true")
	}
}

func deleteDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Storage) error {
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
		_ = store.Delete(ctx, k)
	}
	log.Printf("deleted %d demo accounts", tag.RowsAffected())
	return nil
}

func asciiName(name string) string {
	r := strings.NewReplacer("é", "e", "è", "e", "ë", "e", "ï", "i", "î", "i", "ô", "o", "ç", "c", "à", "a")
	return r.Replace(strings.ToLower(name))
}

// demoImage paints an abstract gradient so demo photos can never be mistaken
// for a real person.
func demoImage(rng *rand.Rand, pal [2]color.RGBA) ([]byte, error) {
	const w, h = 720, 960
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		t := float64(y) / h
		c := color.RGBA{
			R: uint8(float64(pal[0].R)*(1-t) + float64(pal[1].R)*t),
			G: uint8(float64(pal[0].G)*(1-t) + float64(pal[1].G)*t),
			B: uint8(float64(pal[0].B)*(1-t) + float64(pal[1].B)*t),
			A: 255,
		}
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	for k := 0; k < 3; k++ {
		cx, cy, r := rng.Intn(w), rng.Intn(h), 80+rng.Intn(160)
		for y := cy - r; y < cy+r; y++ {
			for x := cx - r; x < cx+r; x++ {
				if x < 0 || y < 0 || x >= w || y >= h || (x-cx)*(x-cx)+(y-cy)*(y-cy) > r*r {
					continue
				}
				o := img.RGBAAt(x, y)
				img.SetRGBA(x, y, color.RGBA{R: uint8(int(o.R)*3/4 + 64), G: uint8(int(o.G)*3/4 + 64), B: uint8(int(o.B)*3/4 + 64), A: 255})
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

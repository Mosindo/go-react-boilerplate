// Command seed creates clearly-labelled demo profiles for local testing.
//
// Demo accounts use the reserved .invalid TLD, are flagged is_demo (the app
// shows a "Démo" badge) and the command refuses to run when
// APP_ENV=production. Re-running it replaces the previous demo data.
//
//	go run ./cmd/seed                         # 24 demo profiles around Paris
//	go run ./cmd/seed -lat 45.76 -lon 4.84    # around Lyon
//	go run ./cmd/seed -likes you@example.com  # half of them already like you
//	go run ./cmd/seed -reset                  # only delete demo data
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

	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/geo"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const demoDomain = "@demo.meetsme.invalid"

type demo struct {
	name, gender, job, goal, bio string
	interestedIn                 []string
	interests                    []string
}

var demos = []demo{
	{"Camille", "woman", "Architecte", "serious", "Amoureuse des marchés du dimanche et des longues balades au bord de l'eau.", []string{"man"}, []string{"travel", "art", "coffee", "hiking"}},
	{"Lucas", "man", "Développeur", "serious", "Je cuisine mieux que je ne chante. Promis.", []string{"woman"}, []string{"cooking", "tech", "running", "music"}},
	{"Inès", "woman", "Infirmière", "unsure", "Toujours partante pour un concert improvisé.", []string{"man", "woman"}, []string{"concerts", "festivals", "dance", "travel"}},
	{"Hugo", "man", "Professeur d'histoire", "serious", "Passionné de vieux films et de cafés qui sentent bon.", []string{"woman"}, []string{"cinema", "history", "coffee", "reading"}},
	{"Léa", "woman", "Photographe", "casual", "Je cherche quelqu'un avec qui explorer la ville à vélo.", []string{"man"}, []string{"photography", "cycling", "brunch", "art"}},
	{"Nathan", "man", "Kiné", "serious", "Sportif le matin, plaid et séries le soir.", []string{"woman"}, []string{"fitness", "series", "climbing", "cooking"}},
	{"Sarah", "woman", "Juriste", "serious", "Fan de jeux de société, imbattable au Code Names.", []string{"man"}, []string{"board_games", "wine", "reading", "travel"}},
	{"Alex", "nonbinary", "Graphiste", "friendship", "Design, plantes vertes et playlists pour chaque humeur.", []string{"woman", "man", "nonbinary"}, []string{"design", "gardening", "music", "podcasts"}},
	{"Chloé", "woman", "Chef de projet", "unsure", "Yoga le matin, karaoké le vendredi soir.", []string{"man"}, []string{"yoga", "karaoke", "brunch", "beach"}},
	{"Thomas", "man", "Ingénieur", "serious", "Randonneur du dimanche, toujours un thermos de thé dans le sac.", []string{"woman"}, []string{"hiking", "mountains", "nature", "photography"}},
	{"Manon", "woman", "Étudiante en médecine", "casual", "Je parle trop vite et je ris trop fort.", []string{"man", "woman"}, []string{"comedy", "series", "running", "cats"}},
	{"Julien", "man", "Musicien", "unsure", "Guitariste, j'écris des chansons sur les gens qui ne répondent pas.", []string{"woman"}, []string{"music", "concerts", "writing", "coffee"}},
	{"Emma", "woman", "Vétérinaire", "serious", "Mon chien a déjà validé ton profil.", []string{"man"}, []string{"dogs", "animals", "nature", "cooking"}},
	{"Maxime", "man", "Chef cuisinier", "serious", "Je te prépare des pâtes fraîches au deuxième rendez-vous.", []string{"woman"}, []string{"cooking", "wine", "travel", "football"}},
	{"Clara", "woman", "Traductrice", "friendship", "Je parle quatre langues, mais je préfère l'humour.", []string{"man", "woman"}, []string{"languages", "reading", "travel", "theatre"}},
	{"Antoine", "man", "Pompier", "serious", "Calme, fiable, et étonnamment bon en pâtisserie.", []string{"woman"}, []string{"swimming", "cooking", "volunteering", "skiing"}},
	{"Zoé", "woman", "Designer UX", "casual", "Chasseuse de brunchs et de friperies.", []string{"man"}, []string{"design", "fashion", "brunch", "art"}},
	{"Louis", "man", "Journaliste", "unsure", "Curieux de tout, surtout de ton avis sur l'ananas sur la pizza.", []string{"woman", "man"}, []string{"politics", "podcasts", "writing", "tennis"}},
	{"Jade", "woman", "Danseuse", "serious", "La vie est trop courte pour ne pas danser en cuisine.", []string{"man"}, []string{"dance", "music", "yoga", "festivals"}},
	{"Paul", "man", "Data scientist", "serious", "Je calcule la probabilité qu'on se plaise : elle est élevée.", []string{"woman"}, []string{"science", "gaming", "climbing", "coffee"}},
	{"Lina", "woman", "Libraire", "serious", "Dis-moi ton livre préféré, je te dirai qui tu es.", []string{"man", "woman"}, []string{"reading", "writing", "coffee", "cinema"}},
	{"Noah", "man", "Surfeur & barista", "casual", "Je suis plus souvent dans l'eau que sur mon téléphone.", []string{"woman"}, []string{"surfing", "beach", "coffee", "travel"}},
	{"Sam", "nonbinary", "Illustrateur·rice", "unsure", "Dessins, chats et thé glacé.", []string{"woman", "man", "nonbinary"}, []string{"art", "cats", "gaming", "series"}},
	{"Rose", "woman", "Sage-femme", "serious", "Je cherche une belle histoire, simple et sincère.", []string{"man"}, []string{"meditation", "nature", "cooking", "spirituality"}},
}

var palettes = [][2]color.RGBA{
	{{0xE0, 0x7A, 0x5F, 255}, {0x3D, 0x26, 0x3A, 255}},
	{{0xF2, 0xCC, 0x8F, 255}, {0x81, 0xB2, 0x9A, 255}},
	{{0x9C, 0x6B, 0x98, 255}, {0x2B, 0x2D, 0x42, 255}},
	{{0xF4, 0xA2, 0x61, 255}, {0x26, 0x46, 0x53, 255}},
	{{0xE9, 0xC4, 0x6A, 255}, {0xC0, 0x5C, 0x4A, 255}},
	{{0xA8, 0xDA, 0xDC, 255}, {0x45, 0x7B, 0x9D, 255}},
}

func main() {
	lat := flag.Float64("lat", 48.8566, "latitude of the demo area center")
	lon := flag.Float64("lon", 2.3522, "longitude of the demo area center")
	likes := flag.String("likes", "", "email of an existing account that half of the demo profiles will like")
	reset := flag.Bool("reset", false, "only delete existing demo data")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.IsProduction() {
		log.Fatal("refusing to seed demo data when APP_ENV=production")
	}
	password := os.Getenv("SEED_PASSWORD")
	if password == "" {
		password = "DemoPassword1"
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
	store, err := storage.NewLocal(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}

	if err := deleteDemoData(ctx, pool, store); err != nil {
		log.Fatal(err)
	}
	if *reset {
		log.Print("demo data deleted")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	rng := rand.New(rand.NewSource(42))
	var ids []string
	for i, d := range demos {
		id, err := createDemo(ctx, pool, store, rng, i, d, string(hash), *lat, *lon)
		if err != nil {
			log.Fatalf("create %s: %v", d.name, err)
		}
		ids = append(ids, id)
	}
	log.Printf("created %d demo profiles (emails demo1..demo%d%s, password from SEED_PASSWORD or %q)", len(ids), len(ids), demoDomain, "DemoPassword1")

	if *likes != "" {
		n, err := likeAccount(ctx, pool, ids, strings.ToLower(strings.TrimSpace(*likes)))
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("%d demo profiles now like %s: like them back to get matches", n, *likes)
	}
}

func deleteDemoData(ctx context.Context, pool *pgxpool.Pool, store storage.Storage) error {
	rows, err := pool.Query(ctx, `
		SELECT ph.storage_key FROM photos ph JOIN users u ON u.id = ph.user_id WHERE u.email LIKE '%' || $1
	`, demoDomain)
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
	if _, err := pool.Exec(ctx, `DELETE FROM users WHERE email LIKE '%' || $1`, demoDomain); err != nil {
		return err
	}
	for _, k := range keys {
		_ = store.Delete(ctx, k)
	}
	return nil
}

func createDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Storage, rng *rand.Rand, i int, d demo, hash string, lat, lon float64) (string, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	email := fmt.Sprintf("demo%d%s", i+1, demoDomain)
	var id string
	if err := tx.QueryRow(ctx, `INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id`, email, hash).Scan(&id); err != nil {
		return "", err
	}

	age := 21 + rng.Intn(19)
	birthdate := time.Now().AddDate(-age, -rng.Intn(11), -rng.Intn(27))
	// Spread profiles 0.5-25 km around the center.
	dist := 0.5 + rng.Float64()*24.5
	angle := rng.Float64() * 2 * math.Pi
	pLat := geo.RoundCoordinate(lat + dist/111*math.Cos(angle))
	pLon := geo.RoundCoordinate(lon + dist/(111*math.Cos(lat*math.Pi/180))*math.Sin(angle))
	active := time.Now().Add(-time.Duration(rng.Intn(72)) * time.Hour)

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, relationship_goal, city,
		                      latitude, longitude, location_updated_at, is_demo, last_active_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, '', $8, $9, NOW(), TRUE, $10)
	`, id, d.name, birthdate, d.gender, d.bio, d.job, d.goal, pLat, pLon, active); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, age_min, age_max, max_distance_km) VALUES ($1, $2, 18, 60, 100)
	`, id, d.interestedIn); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO user_interests (user_id, interest_id) SELECT $1, id FROM interests WHERE slug = ANY($2)
	`, id, d.interests); err != nil {
		return "", err
	}

	for p := 0; p < 2; p++ {
		data, w, h, err := demoImage(palettes[(i+p)%len(palettes)], rng)
		if err != nil {
			return "", err
		}
		key := fmt.Sprintf("photos/%s/demo%02d%d.jpg", id, i, p)
		if err := store.Put(ctx, key, bytes.NewReader(data)); err != nil {
			return "", err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO photos (user_id, storage_key, mime_type, size_bytes, width, height, position)
			VALUES ($1, $2, 'image/jpeg', $3, $4, $5, $6)
		`, id, key, len(data), w, h, p); err != nil {
			return "", err
		}
	}
	return id, tx.Commit(ctx)
}

func likeAccount(ctx context.Context, pool *pgxpool.Pool, demoIDs []string, email string) (int, error) {
	var target string
	if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, email).Scan(&target); err != nil {
		return 0, fmt.Errorf("account %s not found: register it first", email)
	}
	count := 0
	for i, id := range demoIDs {
		if i%2 != 0 {
			continue
		}
		if _, err := pool.Exec(ctx, `INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, 'like') ON CONFLICT DO NOTHING`, id, target); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

// demoImage renders an abstract portrait-format artwork (gradient + sun).
// Demo profiles intentionally do not use pictures of real people.
func demoImage(p [2]color.RGBA, rng *rand.Rand) ([]byte, int, int, error) {
	const w, h = 800, 1000
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	cx, cy := 200+rng.Float64()*400, 250+rng.Float64()*300
	radius := 120 + rng.Float64()*80
	for y := 0; y < h; y++ {
		t := float64(y) / h
		base := color.RGBA{
			R: uint8(float64(p[0].R)*(1-t) + float64(p[1].R)*t),
			G: uint8(float64(p[0].G)*(1-t) + float64(p[1].G)*t),
			B: uint8(float64(p[0].B)*(1-t) + float64(p[1].B)*t),
			A: 255,
		}
		for x := 0; x < w; x++ {
			c := base
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			if d < radius {
				glow := 1 - d/radius
				c.R = uint8(math.Min(255, float64(c.R)+90*glow))
				c.G = uint8(math.Min(255, float64(c.G)+80*glow))
				c.B = uint8(math.Min(255, float64(c.B)+60*glow))
			}
			if y > h*7/10 {
				wave := math.Sin(float64(x)/60+float64(y)/40) * 12
				c.R = uint8(math.Max(0, float64(c.R)-20+wave))
				c.G = uint8(math.Max(0, float64(c.G)-20+wave))
				c.B = uint8(math.Max(0, float64(c.B)-10+wave))
			}
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); err != nil {
		return nil, 0, 0, err
	}
	return buf.Bytes(), w, h, nil
}

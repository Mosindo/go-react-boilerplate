// Command seed fills a development database with clearly-flagged demo members so the app can be
// tried end to end. It refuses to run when APP_ENV=production, every account it creates has
// is_demo=true and an email on the reserved ".invalid" TLD, and the API hides demo profiles from
// discovery in production.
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
	"time"

	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const demoPassword = "Demo12345"

type demoMember struct {
	email      string
	firstName  string
	gender     string
	age        int
	bio        string
	job        string
	interested []string
	interests  []int
	likesDemo  bool
}

var firstNames = map[string][]string{
	"woman":     {"Inès", "Chloé", "Léna", "Manon", "Sarah", "Jade", "Louise", "Nora", "Elsa", "Margaux"},
	"man":       {"Hugo", "Lucas", "Nathan", "Yanis", "Adam", "Théo", "Malik", "Paul", "Victor", "Sacha"},
	"nonbinary": {"Alex", "Charlie", "Eden", "Noa"},
}

var bios = []string{
	"Toujours partant·e pour un café en terrasse et une longue balade.",
	"Amoureux·se des marchés du dimanche et des playlists bien rangées.",
	"Je cherche quelqu'un avec qui refaire le monde autour d'un bon repas.",
	"Grimpe le week-end, lit beaucoup en semaine. Recommande-moi un livre ?",
	"Expos, concerts, et le meilleur brunch de la ville (je connais l'adresse).",
	"Plutôt randonnée au lever du soleil que soirée tardive.",
}

var jobs = []string{"Architecte", "Infirmier·e", "Développeur·se", "Graphiste", "Enseignant·e", "Chef·fe de projet", "Photographe", "Musicien·ne"}

func main() {
	lat := flag.Float64("lat", 48.8566, "latitude around which demo members are placed")
	lng := flag.Float64("lng", 2.3522, "longitude around which demo members are placed")
	count := flag.Int("count", 24, "number of demo members to create")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.IsProduction() {
		log.Fatal("seed refuses to run with APP_ENV=production")
	}

	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := db.RunMigrations(ctx, pool); err != nil {
		log.Fatal(err)
	}
	store, err := storage.NewLocalStorage(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}

	if err := purgeDemo(ctx, pool, store); err != nil {
		log.Fatal(err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(demoPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	rng := rand.New(rand.NewSource(42))

	members := []demoMember{
		{email: "demo@lueur.invalid", firstName: "Camille", gender: "woman", age: 29, bio: "Compte de démonstration principal.", job: "Product designer", interested: []string{"woman", "man", "nonbinary"}, interests: []int{1, 4, 21}},
		{email: "demo2@lueur.invalid", firstName: "Jules", gender: "man", age: 31, bio: "Second compte de démonstration : connectez-vous avec pour tester le chat à deux.", job: "Photographe", interested: []string{"woman"}, interests: []int{1, 10, 21}, likesDemo: true},
	}
	genders := []string{"woman", "man", "woman", "man", "nonbinary"}
	for i := 0; i < *count; i++ {
		gender := genders[i%len(genders)]
		names := firstNames[gender]
		members = append(members, demoMember{
			email:      fmt.Sprintf("member%02d@lueur.invalid", i+1),
			firstName:  names[(i/len(genders))%len(names)],
			gender:     gender,
			age:        21 + rng.Intn(20),
			bio:        bios[rng.Intn(len(bios))],
			job:        jobs[rng.Intn(len(jobs))],
			interested: []string{"woman", "man", "nonbinary"},
			interests:  pickInterests(rng),
			likesDemo:  i%2 == 0,
		})
	}

	ids := make(map[string]string, len(members))
	for i, m := range members {
		id, err := createMember(ctx, pool, store, m, string(hash), *lat, *lng, rng, i)
		if err != nil {
			log.Fatalf("create %s: %v", m.email, err)
		}
		ids[m.email] = id
	}

	demoID := ids["demo@lueur.invalid"]
	for _, m := range members {
		if m.likesDemo {
			if _, err := pool.Exec(ctx, `INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, 'like')`, ids[m.email], demoID); err != nil {
				log.Fatal(err)
			}
		}
	}

	log.Printf("seeded %d demo members around (%.4f, %.4f)", len(members), *lat, *lng)
	log.Printf("sign in with demo@lueur.invalid / %s (or demo2@lueur.invalid)", demoPassword)
	log.Printf("half of the demo members already like the main demo account: like them back to get a match")
}

func pickInterests(rng *rand.Rand) []int {
	perm := rng.Perm(36)
	n := 3 + rng.Intn(4)
	out := make([]int, n)
	for i := 0; i < n; i++ {
		out[i] = perm[i] + 1
	}
	return out
}

func purgeDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Storage) error {
	rows, err := pool.Query(ctx, `SELECT p.storage_key FROM photos p JOIN users u ON u.id = p.user_id WHERE u.is_demo`)
	if err != nil {
		return err
	}
	var keys []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			rows.Close()
			return err
		}
		keys = append(keys, key)
	}
	rows.Close()
	for _, key := range keys {
		_ = store.Delete(ctx, key)
	}
	_, err = pool.Exec(ctx, `DELETE FROM users WHERE is_demo`)
	return err
}

func createMember(ctx context.Context, pool *pgxpool.Pool, store storage.Storage, m demoMember, hash string, lat, lng float64, rng *rand.Rand, index int) (string, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, is_demo, last_active_at)
		VALUES ($1, $2, TRUE, NOW() - make_interval(hours => $3))
		RETURNING id
	`, m.email, hash, rng.Intn(72)).Scan(&id); err != nil {
		return "", err
	}

	// Scatter members within ~8 km, rounded like real locations.
	angle := rng.Float64() * 2 * math.Pi
	radius := rng.Float64() * 0.07
	memberLat := math.Round((lat+radius*math.Cos(angle))*100) / 100
	memberLng := math.Round((lng+radius*math.Sin(angle))*100) / 100
	birthdate := time.Now().AddDate(-m.age, -rng.Intn(11), -rng.Intn(27))

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, city, latitude, longitude, location_updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, 'Paris', $7, $8, NOW())
	`, id, m.firstName, birthdate, m.gender, "[Démo] "+m.bio, m.job, memberLat, memberLng); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, min_age, max_age, max_distance_km)
		VALUES ($1, $2, 18, 99, 100)
	`, id, m.interested); err != nil {
		return "", err
	}
	for _, interest := range m.interests {
		if _, err := tx.Exec(ctx, `INSERT INTO user_interests (user_id, interest_id) VALUES ($1, $2)`, id, interest); err != nil {
			return "", err
		}
	}

	photoCount := 1 + rng.Intn(3)
	for position := 0; position < photoCount; position++ {
		data := demoPhoto(index*7 + position)
		key, err := storage.NewKey()
		if err != nil {
			return "", err
		}
		if err := store.Put(ctx, key, data); err != nil {
			return "", err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO photos (user_id, storage_key, position, width, height, size_bytes)
			VALUES ($1, $2, $3, 600, 800, $4)
		`, id, key, position, len(data)); err != nil {
			return "", err
		}
	}
	return id, tx.Commit(ctx)
}

// demoPhoto renders an abstract warm gradient so demo profiles never use real people's faces.
func demoPhoto(seed int) []byte {
	const w, h = 600, 800
	palette := [][2]color.RGBA{
		{{255, 122, 89, 255}, {94, 42, 74, 255}},
		{{242, 194, 123, 255}, {120, 52, 64, 255}},
		{{180, 120, 220, 255}, {40, 30, 70, 255}},
		{{110, 190, 170, 255}, {30, 60, 80, 255}},
		{{250, 160, 140, 255}, {60, 40, 90, 255}},
	}
	pair := palette[seed%len(palette)]
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	cx, cy := float64(w)*(0.3+0.4*float64(seed%3)/2), float64(h)*0.38
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := float64(y) / h
			dx, dy := float64(x)-cx, float64(y)-cy
			glow := math.Max(0, 1-math.Sqrt(dx*dx+dy*dy)/260)
			mix := func(a, b uint8) uint8 {
				v := float64(a)*(1-t) + float64(b)*t + glow*60
				return uint8(math.Min(255, v))
			}
			img.Set(x, y, color.RGBA{mix(pair[0].R, pair[1].R), mix(pair[0].G, pair[1].G), mix(pair[0].B, pair[1].B), 255})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 82})
	return buf.Bytes()
}

// Command seed creates demonstration accounts for local development.
//
// Demo data is clearly separated from real data:
//   - every account uses the reserved domain "@demo.lueur.invalid" (RFC 2606,
//     can never receive mail nor belong to a real person);
//   - every bio starts with "[Démo]" so testers immediately recognize it;
//   - the command refuses to run when APP_ENV=production;
//   - `go run ./cmd/seed -purge` deletes every demo account and its files.
//
// Usage: DATABASE_URL=... go run ./cmd/seed [-count 24] [-lat 48.8566 -lon 2.3522] [-like you@mail.com] [-purge]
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

const (
	demoDomain   = "@demo.lueur.invalid"
	demoPassword = "Demo12345"
)

var (
	women = []string{"Camille", "Léa", "Manon", "Chloé", "Inès", "Sarah", "Jade", "Louise", "Emma", "Alice", "Nina", "Clara"}
	men   = []string{"Lucas", "Hugo", "Louis", "Nathan", "Gabriel", "Arthur", "Jules", "Adam", "Paul", "Théo", "Noé", "Victor"}
	nb    = []string{"Alex", "Sasha", "Charlie", "Eden"}
	bios  = []string{
		"Toujours partant·e pour un café en terrasse et une bonne discussion.",
		"Randonnées le week-end, cuisine italienne en semaine.",
		"Je cherche quelqu'un avec qui découvrir de nouveaux restaurants.",
		"Musique live, vinyles et longues balades au bord de l'eau.",
		"Passionné·e de photo argentique et de voyages en train.",
		"Lecteur·rice compulsif·ve, recommandations bienvenues !",
	}
	jobs  = []string{"Designer", "Infirmier·e", "Développeur·se", "Professeur·e", "Architecte", "Chef·fe de projet", "Photographe", ""}
	goals = []string{"long_term", "short_term", "friendship", "unsure"}
)

func main() {
	count := flag.Int("count", 24, "number of demo accounts to create")
	lat := flag.Float64("lat", 48.8566, "center latitude for demo profiles")
	lon := flag.Float64("lon", 2.3522, "center longitude for demo profiles")
	purge := flag.Bool("purge", false, "delete every demo account instead of creating them")
	likeEmail := flag.String("like", "", "make every demo account like this member (instant matches for manual testing)")
	flag.Parse()

	if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		log.Fatal("refusing to seed demo data when APP_ENV=production")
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

	if *purge {
		n, err := purgeDemo(ctx, pool, store)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("deleted %d demo accounts", n)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(demoPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	created := 0
	for i := 0; i < *count; i++ {
		ok, err := createDemo(ctx, pool, store, i, string(hash), *lat, *lon)
		if err != nil {
			log.Fatal(err)
		}
		if ok {
			created++
		}
	}
	log.Printf("created %d demo accounts (password %q, e-mails demo-N%s)", created, demoPassword, demoDomain)

	if *likeEmail != "" {
		tag, err := pool.Exec(ctx, `
			INSERT INTO swipes (swiper_user_id, target_user_id, action)
			SELECT d.id, m.id, 'like'
			FROM users d, users m
			WHERE d.email LIKE '%' || $1 AND m.email = lower(trim($2))
			ON CONFLICT DO NOTHING
		`, demoDomain, *likeEmail)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("%d demo accounts now like %s: liking them back creates a match", tag.RowsAffected(), *likeEmail)
	}
}

func createDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Storage, i int, hash string, lat, lon float64) (bool, error) {
	email := fmt.Sprintf("demo-%d%s", i+1, demoDomain)
	gender, name := pick(i)
	r := mrand.New(mrand.NewPCG(uint64(i), 42))

	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID string
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, organization_id)
		VALUES ($1, $2, (SELECT id FROM organizations WHERE slug = 'default'))
		ON CONFLICT (email) DO NOTHING
		RETURNING id
	`, email, hash).Scan(&userID)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return false, nil // already seeded
		}
		return false, err
	}

	age := 21 + r.IntN(25)
	birthdate := time.Now().AddDate(-age, -r.IntN(11), -r.IntN(27))
	// Scatter within ~15 km, rounded like real members (2 decimals).
	angle := r.Float64() * 2 * math.Pi
	dist := r.Float64() * 0.13
	pLat := math.Round((lat+dist*math.Cos(angle))*100) / 100
	pLon := math.Round((lon+dist*math.Sin(angle))*100) / 100

	if _, err := tx.Exec(ctx, `
		INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, city, relationship_goal, latitude, longitude, location_updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, 'Ville de démo', $7, $8, $9, NOW())
	`, userID, name, birthdate, gender, "[Démo] "+bios[i%len(bios)], jobs[i%len(jobs)], goals[i%len(goals)], pLat, pLon); err != nil {
		return false, err
	}
	interestedIn := []string{"woman", "man", "nonbinary"}
	if _, err := tx.Exec(ctx, `
		INSERT INTO preferences (user_id, interested_in, min_age, max_age, max_distance_km) VALUES ($1, $2, 18, 99, 100)
	`, userID, interestedIn); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO user_interests (user_id, interest_id)
		SELECT $1, id FROM interests ORDER BY md5(id::text || $2) LIMIT 4
	`, userID, email); err != nil {
		return false, err
	}

	for p := 0; p < 2; p++ {
		data, w, h := demoImage(i*7 + p)
		key := "photos/" + userID + "/" + randomHex() + ".jpg"
		if err := store.Put(ctx, key, data); err != nil {
			return false, err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO photos (user_id, storage_key, mime_type, size_bytes, width, height, position)
			VALUES ($1, $2, 'image/jpeg', $3, $4, $5, $6)
		`, userID, key, len(data), w, h, p); err != nil {
			return false, err
		}
	}
	return true, tx.Commit(ctx)
}

func purgeDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Storage) (int, error) {
	rows, err := pool.Query(ctx, `
		SELECT ph.storage_key FROM photos ph JOIN users u ON u.id = ph.user_id WHERE u.email LIKE '%' || $1
	`, demoDomain)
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
	tag, err := pool.Exec(ctx, `DELETE FROM users WHERE email LIKE '%' || $1`, demoDomain)
	if err != nil {
		return 0, err
	}
	for _, k := range keys {
		_ = store.Delete(ctx, k)
	}
	return int(tag.RowsAffected()), nil
}

func pick(i int) (string, string) {
	switch i % 5 {
	case 0, 2:
		return "woman", women[(i/5)%len(women)]
	case 1, 3:
		return "man", men[(i/5)%len(men)]
	default:
		return "nonbinary", nb[(i/5)%len(nb)]
	}
}

// demoImage renders an abstract warm gradient so demo profiles never use
// photos of real people.
func demoImage(seed int) ([]byte, int, int) {
	const w, h = 600, 800
	r := mrand.New(mrand.NewPCG(uint64(seed), 7))
	c1 := color.RGBA{uint8(150 + r.IntN(100)), uint8(60 + r.IntN(80)), uint8(40 + r.IntN(60)), 255}
	c2 := color.RGBA{uint8(40 + r.IntN(60)), uint8(20 + r.IntN(50)), uint8(50 + r.IntN(90)), 255}
	cx, cy := float64(r.IntN(w)), float64(r.IntN(h/2))
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy) / 900
			if d > 1 {
				d = 1
			}
			img.Set(x, y, color.RGBA{
				uint8(float64(c1.R)*(1-d) + float64(c2.R)*d),
				uint8(float64(c1.G)*(1-d) + float64(c2.G)*d),
				uint8(float64(c1.B)*(1-d) + float64(c2.B)*d),
				255,
			})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80})
	return buf.Bytes(), w, h
}

func randomHex() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

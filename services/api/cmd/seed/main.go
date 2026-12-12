// Command seed creates clearly-labelled demo profiles for local development.
//
// Demo accounts use the reserved ".invalid" email domain, are flagged with
// users.is_demo (shown as a "Demo" badge in the app), carry synthetic
// abstract images instead of faces, and the command refuses to run when
// APP_ENV=production.
//
//	go run ./cmd/seed                      # create 24 demo profiles
//	go run ./cmd/seed -reset               # delete demo profiles (and their files) first
//	go run ./cmd/seed -like-user me@x.com  # demo profiles compatible with you like you
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"time"

	"example.com/api/internal/features/photos"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/geo"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const demoDomain = "demo.lueur.invalid"

type demoPerson struct {
	name, gender string
	interested   []string
}

var people = []demoPerson{
	{"Camille", "woman", []string{"man"}}, {"Léa", "woman", []string{"man", "woman"}}, {"Inès", "woman", []string{"man"}},
	{"Chloé", "woman", []string{"woman"}}, {"Manon", "woman", []string{"man"}}, {"Sarah", "woman", []string{"man", "nonbinary"}},
	{"Jade", "woman", []string{"man"}}, {"Louise", "woman", []string{"woman", "nonbinary"}}, {"Nina", "woman", []string{"man"}},
	{"Lucas", "man", []string{"woman"}}, {"Hugo", "man", []string{"woman"}}, {"Nathan", "man", []string{"man"}},
	{"Karim", "man", []string{"woman"}}, {"Théo", "man", []string{"woman", "man"}}, {"Malik", "man", []string{"woman"}},
	{"Arthur", "man", []string{"woman"}}, {"Yanis", "man", []string{"man", "nonbinary"}}, {"Paul", "man", []string{"woman"}},
	{"Sacha", "nonbinary", []string{"woman", "man", "nonbinary"}}, {"Alex", "nonbinary", []string{"woman", "nonbinary"}},
	{"Charlie", "nonbinary", []string{"man", "nonbinary"}}, {"Eden", "nonbinary", []string{"woman", "man", "nonbinary"}},
	{"Noa", "woman", []string{"man", "woman", "nonbinary"}}, {"Elias", "man", []string{"woman", "nonbinary"}},
}

var bios = []string{
	"Weekend hikes, Sunday markets and too many cookbooks.",
	"Looking for someone to share long walks and short espressos.",
	"Amateur photographer, professional over-thinker.",
	"I will beat you at board games, then cook you dinner to apologise.",
	"Museums in the morning, concerts at night.",
	"Learning Italian, badly. Teach me something?",
	"Plant parent. Runner. Terrible at karaoke, love it anyway.",
	"Happiest near the sea or in a good bookshop.",
}

var palettes = [][2]color.RGBA{
	{{217, 101, 75, 255}, {246, 222, 214, 255}},
	{{94, 140, 106, 255}, {222, 236, 226, 255}},
	{{88, 101, 160, 255}, {220, 224, 244, 255}},
	{{193, 148, 64, 255}, {246, 236, 210, 255}},
	{{150, 82, 120, 255}, {240, 220, 232, 255}},
}

func main() {
	reset := flag.Bool("reset", false, "delete existing demo profiles first")
	count := flag.Int("count", len(people), "number of demo profiles to create (max 24)")
	likeUser := flag.String("like-user", "", "email of a real account that compatible demo profiles should like")
	flag.Parse()

	if strings.EqualFold(os.Getenv("APP_ENV"), "production") || os.Getenv("APP_ENV") == "" {
		log.Fatal("seed refuses to run unless APP_ENV=development (demo data must never reach production)")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	password := os.Getenv("SEED_PASSWORD")
	if password == "" {
		password = "LueurDemo2026"
	}
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./data/uploads"
	}
	centerLat, centerLng := envFloat("SEED_LATITUDE", 48.8566), envFloat("SEED_LONGITUDE", 2.3522)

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

	if *reset {
		removed, err := deleteDemoUsers(ctx, pool, store)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("removed %d demo profiles", removed)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	var interestIDs []int
	rows, err := pool.Query(ctx, `SELECT id FROM interests ORDER BY id`)
	if err != nil {
		log.Fatal(err)
	}
	interestIDs, err = pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		log.Fatal(err)
	}

	n := min(max(*count, 1), len(people))
	created := 0
	for i := 0; i < n; i++ {
		p := people[i]
		email := fmt.Sprintf("%s.%d@%s", strings.ToLower(asciiName(p.name)), i+1, demoDomain)
		ok, err := createDemo(ctx, pool, store, demoInput{
			person: p, email: email, hash: string(hash), index: i, interestIDs: interestIDs,
			lat: centerLat, lng: centerLng,
		})
		if err != nil {
			log.Fatalf("create %s: %v", email, err)
		}
		if ok {
			created++
		}
	}
	log.Printf("created %d demo profiles (password: %s, emails: *@%s)", created, password, demoDomain)

	if *likeUser != "" {
		liked, err := likeRealUser(ctx, pool, strings.ToLower(strings.TrimSpace(*likeUser)))
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("%d compatible demo profiles now like %s — swipe right on them to match", liked, *likeUser)
	}
}

type demoInput struct {
	person      demoPerson
	email, hash string
	index       int
	interestIDs []int
	lat, lng    float64
}

func createDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Store, in demoInput) (bool, error) {
	rng := rand.New(rand.NewPCG(uint64(in.index)+1, 42))
	age := 22 + rng.IntN(20)
	birthdate := time.Now().AddDate(-age, -rng.IntN(11), -rng.IntN(27))
	// Random point within ~25 km of the centre.
	angle := rng.Float64() * 2 * math.Pi
	dist := rng.Float64() * 25
	lat := geo.RoundCoordinate(in.lat + dist/111*math.Cos(angle))
	lng := geo.RoundCoordinate(in.lng + dist/(111*math.Cos(in.lat*math.Pi/180))*math.Sin(angle))

	var keys []string
	created := false
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var userID string
		err := tx.QueryRow(ctx, `
			INSERT INTO users (email, password_hash, is_demo) VALUES ($1, $2, TRUE)
			ON CONFLICT (email) DO NOTHING RETURNING id
		`, in.email, in.hash).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // already seeded
		}
		if err != nil {
			return err
		}
		created = true
		if _, err := tx.Exec(ctx, `
			INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, city, latitude, longitude, location_updated_at, last_active_at)
			VALUES ($1, $2, $3, $4, $5, 'Demo city', $6, $7, NOW(), NOW() - make_interval(hours => $8))
		`, userID, in.person.name, birthdate, in.person.gender, "[Demo profile] "+bios[in.index%len(bios)], lat, lng, rng.IntN(96)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO preferences (user_id, interested_in, min_age, max_age, max_distance_km) VALUES ($1, $2, 18, 60, 100)
		`, userID, in.person.interested); err != nil {
			return err
		}
		perm := rng.Perm(len(in.interestIDs))
		for _, idx := range perm[:3+rng.IntN(4)] {
			if _, err := tx.Exec(ctx, `INSERT INTO user_interests (user_id, interest_id) VALUES ($1, $2)`, userID, in.interestIDs[idx]); err != nil {
				return err
			}
		}
		for pos := 0; pos < 2; pos++ {
			processed, err := photos.ProcessUpload(syntheticImage(rng, in.index+pos))
			if err != nil {
				return err
			}
			key, err := storage.NewKey()
			if err != nil {
				return err
			}
			if err := store.Put(ctx, key, processed.Data); err != nil {
				return err
			}
			keys = append(keys, key)
			if _, err := tx.Exec(ctx, `
				INSERT INTO photos (user_id, storage_key, position, width, height, size_bytes) VALUES ($1, $2, $3, $4, $5, $6)
			`, userID, key, pos, processed.Width, processed.Height, len(processed.Data)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		for _, key := range keys {
			_ = store.Delete(ctx, key)
		}
	}
	return created, err
}

func deleteDemoUsers(ctx context.Context, pool *pgxpool.Pool, store storage.Store) (int64, error) {
	rows, err := pool.Query(ctx, `SELECT ph.storage_key FROM photos ph JOIN users u ON u.id = ph.user_id WHERE u.is_demo`)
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
	for _, key := range keys {
		_ = store.Delete(ctx, key)
	}
	return tag.RowsAffected(), nil
}

// likeRealUser makes every compatible demo profile like the given account.
func likeRealUser(ctx context.Context, pool *pgxpool.Pool, email string) (int64, error) {
	tag, err := pool.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, action)
		SELECT d.user_id, me.user_id, 'like'
		FROM users u
		JOIN profiles me ON me.user_id = u.id
		JOIN preferences mp ON mp.user_id = me.user_id
		JOIN profiles d ON TRUE
		JOIN users du ON du.id = d.user_id AND du.is_demo
		JOIN preferences dp ON dp.user_id = d.user_id
		WHERE u.email = $1 AND NOT u.is_demo
		  AND d.gender = ANY(mp.interested_in) AND me.gender = ANY(dp.interested_in)
		ON CONFLICT DO NOTHING
	`, email)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// syntheticImage draws an abstract gradient with soft circles: obviously not
// a real person.
func syntheticImage(rng *rand.Rand, seed int) []byte {
	const w, h = 600, 800
	pal := palettes[seed%len(palettes)]
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	type circle struct{ x, y, r float64 }
	circles := make([]circle, 4)
	for i := range circles {
		circles[i] = circle{rng.Float64() * w, rng.Float64() * h, 80 + rng.Float64()*160}
	}
	for y := 0; y < h; y++ {
		t := float64(y) / h
		for x := 0; x < w; x++ {
			c := lerp(pal[1], pal[0], t*0.8)
			for _, cl := range circles {
				d := math.Hypot(float64(x)-cl.x, float64(y)-cl.y)
				if d < cl.r {
					c = lerp(c, color.RGBA{255, 255, 255, 255}, 0.18*(1-d/cl.r))
				}
			}
			img.SetRGBA(x, y, c)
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

func asciiName(name string) string {
	r := strings.NewReplacer("é", "e", "è", "e", "ï", "i", "î", "i", "ç", "c")
	return r.Replace(name)
}

func envFloat(key string, fallback float64) float64 {
	var v float64
	if _, err := fmt.Sscanf(os.Getenv(key), "%g", &v); err != nil {
		return fallback
	}
	return v
}

// Command seed fills a development database with clearly identified demo
// members so the app can be tried end to end.
//
// Safety rules:
//   - refuses to run when APP_ENV=production;
//   - every demo account has users.is_demo = TRUE (shown as "Profil démo"
//     in the app) and an email on the reserved .invalid TLD;
//   - photos are generated abstract artwork, never pictures of real people;
//   - re-running replaces previous demo accounts only.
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
	"strings"
	"time"

	"example.com/api/internal/features/auth"
	"example.com/api/internal/features/photos"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const demoDomain = "demo.lueur.invalid"

type demoPerson struct {
	name   string
	gender string
	likes  []string
}

var people = []demoPerson{
	{"Camille", "woman", []string{"man"}}, {"Léa", "woman", []string{"man", "woman"}},
	{"Inès", "woman", []string{"man"}}, {"Manon", "woman", []string{"woman"}},
	{"Chloé", "woman", []string{"man"}}, {"Sarah", "woman", []string{"man", "nonbinary"}},
	{"Jade", "woman", []string{"man"}}, {"Louise", "woman", []string{"man", "woman"}},
	{"Lucas", "man", []string{"woman"}}, {"Hugo", "man", []string{"woman"}},
	{"Nathan", "man", []string{"man"}}, {"Théo", "man", []string{"woman", "man"}},
	{"Adam", "man", []string{"woman"}}, {"Karim", "man", []string{"woman"}},
	{"Jules", "man", []string{"woman", "nonbinary"}}, {"Malo", "man", []string{"woman"}},
	{"Alex", "nonbinary", []string{"woman", "man", "nonbinary"}}, {"Sacha", "nonbinary", []string{"woman", "nonbinary"}},
	{"Noa", "nonbinary", []string{"man", "nonbinary"}}, {"Eden", "nonbinary", []string{"woman", "man"}},
}

var bios = []string{
	"Toujours partant·e pour un café en terrasse et une bonne discussion.",
	"Amateur·rice de randonnées le week-end, de séries le soir.",
	"Je cuisine mieux que je ne chante, et je chante beaucoup.",
	"Curieux·se de tout, surtout des bonnes adresses.",
	"Plutôt concerts que boîtes, plutôt montagne que plage.",
	"À la recherche de quelqu'un avec qui refaire le monde.",
}

var jobs = []string{"Architecte", "Infirmier·e", "Développeur·se", "Professeur·e", "Graphiste", "Chef·fe de projet", "Étudiant·e", ""}

var interestPool = []string{"hiking", "cinema", "cooking", "travel", "music", "reading", "yoga", "coffee", "concerts", "photography", "board_games", "running", "wine", "museums", "gaming"}

var goals = []string{"long_term", "short_term", "friendship", "unsure"}

func main() {
	count := flag.Int("count", 20, "number of demo members to create (max 20)")
	lat := flag.Float64("lat", 48.8566, "latitude around which members are placed")
	lng := flag.Float64("lng", 2.3522, "longitude around which members are placed")
	radius := flag.Float64("radius-km", 15, "spread radius in km")
	password := flag.String("password", "DemoPassword1", "password shared by demo accounts")
	likeEmail := flag.String("likes-for", "", "email of a real test account that every demo member will like (instant matches)")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.IsProduction() {
		log.Fatal("refusing to seed demo data when APP_ENV=production")
	}
	if *count < 1 || *count > len(people) {
		log.Fatalf("count must be between 1 and %d", len(people))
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

	store, err := storage.NewLocalStore(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}
	signer := storage.NewSigner([]byte(cfg.MediaSecret), time.Hour)
	photosService := photos.NewService(photos.NewPGRepository(pool), store, signer)
	profilesService := profiles.NewService(profiles.NewPGRepository(pool), signer)

	if err := removeExistingDemo(ctx, pool, photosService); err != nil {
		log.Fatal(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}

	rng := rand.New(rand.NewSource(42))
	var ids []string
	for i := 0; i < *count; i++ {
		p := people[i]
		id, err := createMember(ctx, pool, profilesService, photosService, rng, p, i, string(hash), *lat, *lng, *radius)
		if err != nil {
			log.Fatalf("create %s: %v", p.name, err)
		}
		ids = append(ids, id)
	}

	if *likeEmail != "" {
		n, err := likeAccount(ctx, pool, ids, auth.NormalizeEmail(*likeEmail))
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%d demo members now like %s\n", n, *likeEmail)
	}
	fmt.Printf("seeded %d demo members (login: <prenom>@%s / %s)\n", len(ids), demoDomain, *password)
}

func removeExistingDemo(ctx context.Context, pool *pgxpool.Pool, ps *photos.Service) error {
	rows, err := pool.Query(ctx, `SELECT ph.storage_key FROM photos ph JOIN users u ON u.id = ph.user_id WHERE u.is_demo`)
	if err != nil {
		return err
	}
	var keys []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return err
		}
		keys = append(keys, k)
	}
	rows.Close()
	if _, err := pool.Exec(ctx, `DELETE FROM users WHERE is_demo`); err != nil {
		return err
	}
	ps.DeleteObjects(ctx, keys)
	return nil
}

func createMember(ctx context.Context, pool *pgxpool.Pool, ps *profiles.Service, phs *photos.Service, rng *rand.Rand,
	p demoPerson, i int, hash string, lat, lng, radius float64) (string, error) {
	email := fmt.Sprintf("%s@%s", asciiSlug(p.name), demoDomain)
	var id string
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, is_demo) VALUES ($1, $2, TRUE) RETURNING id
	`, email, hash).Scan(&id); err != nil {
		return "", err
	}

	age := 22 + rng.Intn(18)
	birthdate := time.Now().AddDate(-age, -rng.Intn(11), -rng.Intn(27)).Format(profiles.DateLayout)
	var picked []string
	for _, j := range rng.Perm(len(interestPool))[:3+rng.Intn(4)] {
		picked = append(picked, interestPool[j])
	}
	height := 155 + rng.Intn(40)
	if _, err := ps.UpdateProfile(ctx, id, profiles.UpdateProfileRequest{
		FirstName: p.name, Birthdate: birthdate, Gender: p.gender,
		Bio: bios[i%len(bios)], JobTitle: jobs[i%len(jobs)], HeightCm: &height,
		RelationshipGoal: goals[i%len(goals)], City: "Paris", Interests: picked,
	}); err != nil {
		return "", err
	}

	// Random point within the radius.
	dist := radius * math.Sqrt(rng.Float64())
	angle := rng.Float64() * 2 * math.Pi
	dLat := dist / 111.0 * math.Cos(angle)
	dLng := dist / (111.0 * math.Cos(lat*math.Pi/180)) * math.Sin(angle)
	plat, plng := lat+dLat, lng+dLng
	if _, err := ps.UpdateLocation(ctx, id, profiles.UpdateLocationRequest{Latitude: &plat, Longitude: &plng}); err != nil {
		return "", err
	}
	if _, err := ps.UpdatePreferences(ctx, id, profiles.UpdatePreferencesRequest{
		InterestedIn: p.likes, AgeMin: 18, AgeMax: 60, MaxDistanceKm: 100,
	}); err != nil {
		return "", err
	}

	for k := 0; k < 2+rng.Intn(2); k++ {
		if _, err := phs.Upload(ctx, id, bytes.NewReader(artwork(rng, p.name, k))); err != nil {
			return "", err
		}
	}
	// Spread activity so ranking has signal.
	_, err := pool.Exec(ctx, `UPDATE profiles SET last_active_at = NOW() - ($2 || ' hours')::interval WHERE user_id = $1`, id, fmt.Sprint(rng.Intn(240)))
	return id, err
}

func likeAccount(ctx context.Context, pool *pgxpool.Pool, demoIDs []string, email string) (int64, error) {
	tag, err := pool.Exec(ctx, `
		INSERT INTO swipes (actor_id, target_id, action)
		SELECT d, u.id, 'like' FROM unnest($1::uuid[]) d, users u
		WHERE u.email = $2 AND NOT u.is_demo
		ON CONFLICT DO NOTHING
	`, demoIDs, email)
	if err != nil {
		return 0, err
	}
	if tag.RowsAffected() == 0 {
		return 0, fmt.Errorf("no non-demo account found for %s (register it in the app first)", email)
	}
	return tag.RowsAffected(), nil
}

// artwork renders a warm abstract gradient with soft circles: obviously not
// a photograph of a person.
func artwork(rng *rand.Rand, seed string, variant int) []byte {
	const w, h = 720, 960
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	palettes := [][2]color.RGBA{
		{{0xE2, 0x72, 0x5B, 0xff}, {0x5B, 0x2A, 0x4D, 0xff}},
		{{0xF2, 0xB5, 0x6B, 0xff}, {0x8C, 0x3B, 0x4A, 0xff}},
		{{0x7A, 0x9E, 0x9F, 0xff}, {0x2E, 0x3A, 0x59, 0xff}},
		{{0xF4, 0xD1, 0xAE, 0xff}, {0xB5, 0x52, 0x6E, 0xff}},
	}
	pal := palettes[(len(seed)+variant)%len(palettes)]
	for y := 0; y < h; y++ {
		t := float64(y) / h
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{
				R: uint8(float64(pal[0].R)*(1-t) + float64(pal[1].R)*t),
				G: uint8(float64(pal[0].G)*(1-t) + float64(pal[1].G)*t),
				B: uint8(float64(pal[0].B)*(1-t) + float64(pal[1].B)*t),
				A: 0xff,
			})
		}
	}
	for c := 0; c < 5; c++ {
		cx, cy := rng.Intn(w), rng.Intn(h)
		r := 60 + rng.Intn(160)
		for y := cy - r; y < cy+r; y++ {
			for x := cx - r; x < cx+r; x++ {
				if x < 0 || y < 0 || x >= w || y >= h {
					continue
				}
				dx, dy := float64(x-cx), float64(y-cy)
				if dx*dx+dy*dy > float64(r*r) {
					continue
				}
				base := img.RGBAAt(x, y)
				img.SetRGBA(x, y, color.RGBA{
					R: uint8((int(base.R)*3 + 255) / 4), G: uint8((int(base.G)*3 + 240) / 4), B: uint8((int(base.B)*3 + 230) / 4), A: 0xff,
				})
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func asciiSlug(name string) string {
	r := strings.NewReplacer("é", "e", "è", "e", "ê", "e", "ë", "e", "à", "a", "â", "a", "î", "i", "ï", "i", "ô", "o", "ù", "u", "û", "u", "ç", "c", "É", "e")
	return strings.ToLower(r.Replace(name))
}

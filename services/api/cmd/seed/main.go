// Command seed creates clearly-labelled demo accounts so the app can be tried
// locally without inviting real people. Demo users:
//   - use the reserved domain demo.hearth.invalid (RFC 2606, never deliverable),
//   - are flagged users.is_demo = TRUE and shown with a "demo" badge in the app,
//   - have abstract generated pictures (no real faces),
//   - can be removed at any time with -purge.
//
// The command refuses to run when APP_ENV=production.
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

	authfeature "example.com/api/internal/features/auth"
	matchingfeature "example.com/api/internal/features/matching"
	notificationsfeature "example.com/api/internal/features/notifications"
	photosfeature "example.com/api/internal/features/photos"
	profilesfeature "example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5/pgxpool"
)

const demoDomain = "demo.hearth.invalid"

var (
	womenNames = []string{"Camille", "Léa", "Manon", "Inès", "Chloé", "Sarah", "Jade", "Louise", "Zoé", "Anaïs", "Clara", "Nina"}
	menNames   = []string{"Hugo", "Lucas", "Nathan", "Yanis", "Théo", "Adam", "Louis", "Gabriel", "Mathis", "Karim", "Paul", "Malo"}
	nbNames    = []string{"Alex", "Charlie", "Sacha", "Eden", "Noa", "Andrea"}
	bios       = []string{
		"Toujours partant·e pour un café en terrasse et une longue balade.",
		"Je cuisine mieux que je ne chante. Promis.",
		"Lecteur·rice compulsif·ve, à la recherche de quelqu'un pour partager des recommandations.",
		"Week-ends en montagne, semaines en ville. Et vous ?",
		"Amateur·rice de concerts, de brunchs et de discussions qui durent tard.",
		"Je collectionne les plantes et les mauvais jeux de mots.",
		"Curieux·se de tout, surtout des gens.",
		"On refait le monde autour d'un jeu de société ?",
	}
	palettes = [][2]color.RGBA{
		{{0xE2, 0x72, 0x5B, 0xFF}, {0xF6, 0xC1, 0x77, 0xFF}},
		{{0x6B, 0x4E, 0x71, 0xFF}, {0xE8, 0xA8, 0x7C, 0xFF}},
		{{0x2E, 0x4A, 0x62, 0xFF}, {0xC9, 0x7B, 0x63, 0xFF}},
		{{0x8C, 0x5E, 0x58, 0xFF}, {0xF2, 0xD0, 0xA4, 0xFF}},
		{{0x3D, 0x5A, 0x4C, 0xFF}, {0xE9, 0xB8, 0x72, 0xFF}},
	}
)

func main() {
	count := flag.Int("count", 24, "number of demo profiles to create")
	lat := flag.Float64("lat", 48.8566, "latitude around which demo profiles are placed")
	lon := flag.Float64("lon", 2.3522, "longitude around which demo profiles are placed")
	radius := flag.Float64("radius", 15, "max distance in km from (lat, lon)")
	likeEmail := flag.String("like-email", "", "email of YOUR account: half of the demo profiles will like it so you can match immediately")
	password := flag.String("password", "DemoPassword1", "password set on demo accounts")
	purge := flag.Bool("purge", false, "delete every demo account and exit")
	flag.Parse()

	if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") {
		log.Fatal("refusing to seed demo data when APP_ENV=production")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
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

	photosRepo := photosfeature.NewPGRepository(pool)
	photosService := photosfeature.NewService(photosRepo, store, media.NewSigner([]byte(cfg.JWTSecret), 6*time.Hour))

	if err := purgeDemo(ctx, pool, photosService); err != nil {
		log.Fatal(err)
	}
	if *purge {
		log.Println("demo accounts purged")
		return
	}

	authService := authfeature.NewService(authfeature.NewPGRepository(pool), []byte(cfg.JWTSecret))
	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(pool), photosService)
	notifications := notificationsfeature.NewService(notificationsfeature.NewPGRepository(pool), realtime.NopPublisher{})
	matching := matchingfeature.NewService(matchingfeature.NewPGRepository(pool), profilesService, notifications, realtime.NopPublisher{})

	interests, err := profilesService.Interests(ctx)
	if err != nil {
		log.Fatal(err)
	}

	var targetID string
	if *likeEmail != "" {
		if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, strings.ToLower(strings.TrimSpace(*likeEmail))).Scan(&targetID); err != nil {
			log.Fatalf("account %s not found: create it in the app first (%v)", *likeEmail, err)
		}
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	created := 0
	for i := 0; i < *count; i++ {
		gender, name := pickIdentity(rng, i)
		email := fmt.Sprintf("demo%02d@%s", i+1, demoDomain)
		_, user, err := authService.Register(ctx, email, *password, "seed", "")
		if err != nil {
			log.Fatalf("register %s: %v", email, err)
		}
		if _, err := pool.Exec(ctx, `UPDATE users SET is_demo = TRUE WHERE id = $1`, user.ID); err != nil {
			log.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, user.ID); err != nil {
			log.Fatal(err)
		}

		age := 22 + rng.Intn(24)
		birth := time.Now().AddDate(-age, -rng.Intn(11), -rng.Intn(27)).Format("2006-01-02")
		ids := make([]int, 0, 5)
		for _, idx := range rng.Perm(len(interests))[:3+rng.Intn(3)] {
			ids = append(ids, interests[idx].ID)
		}
		goal := profilesfeature.RelationshipGoals[rng.Intn(len(profilesfeature.RelationshipGoals))]
		height := 155 + rng.Intn(40)
		if _, err := profilesService.UpsertProfile(ctx, user.ID, profilesfeature.UpsertProfileRequest{
			FirstName:        name,
			Birthdate:        birth,
			Gender:           gender,
			Bio:              bios[rng.Intn(len(bios))],
			City:             "",
			HeightCm:         &height,
			RelationshipGoal: &goal,
			InterestIDs:      ids,
		}); err != nil {
			log.Fatalf("profile %s: %v", email, err)
		}
		if _, err := profilesService.UpsertPreferences(ctx, user.ID, profilesfeature.PreferencesRequest{
			InterestedIn:  []string{"woman", "man", "nonbinary"},
			AgeMin:        18,
			AgeMax:        60,
			MaxDistanceKm: 100,
		}); err != nil {
			log.Fatal(err)
		}
		for p := 0; p < 2+rng.Intn(2); p++ {
			if _, err := photosService.Upload(ctx, user.ID, demoPicture(rng)); err != nil {
				log.Fatalf("photo: %v", err)
			}
		}
		plat, plon := randomPoint(rng, *lat, *lon, *radius)
		if _, err := profilesService.SetLocation(ctx, user.ID, plat, plon); err != nil {
			log.Fatal(err)
		}
		if targetID != "" && i%2 == 0 {
			if _, err := matching.Decide(ctx, user.ID, targetID, matchingfeature.ActionLike); err != nil {
				log.Printf("demo like skipped for %s: %v", email, err)
			}
		}
		created++
	}
	log.Printf("created %d demo profiles (emails demoNN@%s, password %q)", created, demoDomain, *password)
	if targetID != "" {
		log.Printf("half of them liked %s: like them back in the app to get matches", *likeEmail)
	}
}

func purgeDemo(ctx context.Context, pool *pgxpool.Pool, photos *photosfeature.Service) error {
	rows, err := pool.Query(ctx, `SELECT id FROM users WHERE is_demo = TRUE`)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		keys, err := photos.ListUserStorageKeys(ctx, id)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, `
			DELETE FROM conversations c USING conversation_participants cp
			WHERE cp.conversation_id = c.id AND cp.user_id = $1
		`, id); err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, `DELETE FROM users WHERE id = $1 AND is_demo = TRUE`, id); err != nil {
			return err
		}
		photos.DeleteStorageKeys(ctx, keys)
	}
	if len(ids) > 0 {
		log.Printf("removed %d previous demo accounts", len(ids))
	}
	return nil
}

func pickIdentity(rng *rand.Rand, i int) (string, string) {
	switch i % 5 {
	case 0, 2:
		return "woman", womenNames[rng.Intn(len(womenNames))]
	case 1, 3:
		return "man", menNames[rng.Intn(len(menNames))]
	default:
		return "nonbinary", nbNames[rng.Intn(len(nbNames))]
	}
}

// randomPoint returns a point uniformly distributed in a disc of radius km.
func randomPoint(rng *rand.Rand, lat, lon, radiusKm float64) (float64, float64) {
	r := radiusKm * math.Sqrt(rng.Float64())
	theta := rng.Float64() * 2 * math.Pi
	dLat := (r * math.Cos(theta)) / 111.0
	dLon := (r * math.Sin(theta)) / (111.0 * math.Cos(lat*math.Pi/180))
	return lat + dLat, lon + dLon
}

// demoPicture renders an abstract warm gradient with soft shapes.
func demoPicture(rng *rand.Rand) []byte {
	const w, h = 720, 900
	pal := palettes[rng.Intn(len(palettes))]
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	cx, cy := float64(200+rng.Intn(320)), float64(250+rng.Intn(400))
	radius := float64(140 + rng.Intn(120))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := (float64(x)/w + float64(y)/h) / 2
			c := lerp(pal[0], pal[1], t)
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			if d < radius {
				glow := 0.35 * (1 - d/radius)
				c = lerp(c, color.RGBA{0xFF, 0xF4, 0xE8, 0xFF}, glow)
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
	return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 0xFF}
}

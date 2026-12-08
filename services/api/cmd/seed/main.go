// Command seed creates (or purges) demo profiles for local testing.
//
// Demo data is isolated from real data by construction:
//   - every demo account uses the reserved, non-routable domain @demo.lueur.invalid;
//   - every demo bio starts with "[Demo profile]" so nobody can mistake it for a person;
//   - the command refuses to run when APP_ENV=production.
//
// Usage:
//
//	go run ./cmd/seed -count 24 -lat 48.8566 -lng 2.3522 [-like-email you@example.com]
//	go run ./cmd/seed -purge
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
	discoveryfeature "example.com/api/internal/features/discovery"
	notificationsfeature "example.com/api/internal/features/notifications"
	photosfeature "example.com/api/internal/features/photos"
	profilesfeature "example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
)

const (
	demoDomain   = "@demo.lueur.invalid"
	demoPassword = "demo-password-1"
	demoBioTag   = "[Demo profile] "
)

var (
	womenNames = []string{"Camille", "Inès", "Chloé", "Manon", "Sarah", "Jade", "Louise", "Alice", "Nora", "Léna", "Zoé", "Maya"}
	menNames   = []string{"Lucas", "Hugo", "Nathan", "Karim", "Théo", "Louis", "Adam", "Jules", "Malik", "Paul", "Yanis", "Noé"}
	nbNames    = []string{"Sacha", "Charlie", "Alex", "Eden", "Noa", "Andrea"}
	jobs       = []string{"Architect", "Nurse", "Software engineer", "Teacher", "Photographer", "Chef", "Designer", "Researcher", "Musician", ""}
	bios       = []string{
		"Weekend hikes, weekday coffee. Looking for someone to share both.",
		"Amateur baker, professional overthinker. Tell me your favourite book.",
		"Moved here recently and keen to discover the city with good company.",
		"Climbing, cinema and long dinners with friends.",
		"I will probably ask about your playlist within five minutes.",
		"Museums on rainy days, the sea on sunny ones.",
	}
)

func main() {
	count := flag.Int("count", 24, "number of demo profiles to create")
	lat := flag.Float64("lat", 48.8566, "latitude around which demo profiles are placed")
	lng := flag.Float64("lng", 2.3522, "longitude around which demo profiles are placed")
	spread := flag.Float64("spread-km", 15, "radius in km around the center")
	likeEmail := flag.String("like-email", "", "make ~half of the demo profiles like this existing account (instant matches)")
	purge := flag.Bool("purge", false, "delete every demo profile and its photos instead of creating some")
	flag.Parse()

	if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		log.Fatal("refusing to seed demo data with APP_ENV=production")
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

	signer := storage.NewURLSigner([]byte(cfg.JWTSecret), time.Hour)
	hub := realtime.NewHub()
	photos := photosfeature.NewService(photosfeature.NewPGRepository(pool), store, signer)
	profiles := profilesfeature.NewService(profilesfeature.NewPGRepository(pool), signer)
	auth := authfeature.NewService(authfeature.NewPGRepository(pool), []byte(cfg.JWTSecret), mailer.LogMailer{}, nil)
	notifications := notificationsfeature.NewService(notificationsfeature.NewPGRepository(pool), hub)
	discovery := discoveryfeature.NewService(discoveryfeature.NewPGRepository(pool), profiles, notifications, hub)

	if *purge {
		rows, err := pool.Query(ctx, `SELECT id FROM users WHERE email LIKE '%'||$1`, demoDomain)
		if err != nil {
			log.Fatal(err)
		}
		var ids []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				log.Fatal(err)
			}
			ids = append(ids, id)
		}
		rows.Close()
		for _, id := range ids {
			keys, err := photos.CollectUserMedia(ctx, id)
			if err != nil {
				log.Fatal(err)
			}
			if _, err := pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id); err != nil {
				log.Fatal(err)
			}
			photos.PurgeMedia(ctx, keys)
		}
		log.Printf("purged %d demo profiles", len(ids))
		return
	}

	var targetID string
	if *likeEmail != "" {
		if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, authfeature.NormalizeEmail(*likeEmail)).Scan(&targetID); err != nil {
			log.Fatalf("-like-email: account %q not found", *likeEmail)
		}
	}

	var interestIDs []int
	rows, err := pool.Query(ctx, `SELECT id FROM interests`)
	if err != nil {
		log.Fatal(err)
	}
	for rows.Next() {
		var id int
		_ = rows.Scan(&id)
		interestIDs = append(interestIDs, id)
	}
	rows.Close()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	created, liked := 0, 0
	for i := 0; i < *count; i++ {
		gender, name := pickIdentity(rng, i)
		email := fmt.Sprintf("demo.%s.%d.%d%s", strings.ToLower(asciiOnly(name)), time.Now().Unix(), i, demoDomain)
		_, user, err := auth.Register(ctx, email, demoPassword, "seed", "")
		if err != nil {
			log.Fatalf("register %s: %v", email, err)
		}
		birth := time.Now().AddDate(-(21 + rng.Intn(20)), -rng.Intn(12), -rng.Intn(28)).Format(profilesfeature.BirthdateLayout)
		height := 155 + rng.Intn(40)
		goal := profilesfeature.RelationshipGoals[rng.Intn(len(profilesfeature.RelationshipGoals))]
		if _, err := profiles.UpdateMine(ctx, user.ID, profilesfeature.UpdateProfileRequest{
			FirstName:        name,
			Birthdate:        birth,
			Gender:           gender,
			Bio:              demoBioTag + bios[rng.Intn(len(bios))],
			JobTitle:         jobs[rng.Intn(len(jobs))],
			HeightCm:         &height,
			RelationshipGoal: &goal,
			City:             "Demo city",
		}); err != nil {
			log.Fatalf("profile %s: %v", email, err)
		}
		if _, err := profiles.UpdatePreferences(ctx, user.ID, profilesfeature.UpdatePreferencesRequest{
			InterestedIn: []string{"woman", "man", "nonbinary"}, AgeMin: 18, AgeMax: 99, MaxDistanceKm: 100,
		}); err != nil {
			log.Fatal(err)
		}
		rng.Shuffle(len(interestIDs), func(a, b int) { interestIDs[a], interestIDs[b] = interestIDs[b], interestIDs[a] })
		if _, err := profiles.SetInterests(ctx, user.ID, interestIDs[:3+rng.Intn(4)]); err != nil {
			log.Fatal(err)
		}
		dLat, dLng := offset(rng, *lat, *spread)
		if err := profiles.UpdateLocation(ctx, user.ID, *lat+dLat, *lng+dLng); err != nil {
			log.Fatal(err)
		}
		for p := 0; p < 1+rng.Intn(3); p++ {
			if _, err := photos.Upload(ctx, user.ID, demoPhoto(rng)); err != nil {
				log.Fatalf("photo %s: %v", email, err)
			}
		}
		created++
		if targetID != "" && i%2 == 0 {
			if _, err := discovery.Swipe(ctx, user.ID, targetID, discoveryfeature.ActionLike); err == nil {
				liked++
			}
		}
	}
	log.Printf("created %d demo profiles around %.4f,%.4f (%d liked %s). Password for all: %s", created, *lat, *lng, liked, *likeEmail, demoPassword)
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

func offset(rng *rand.Rand, lat, spreadKm float64) (float64, float64) {
	r := spreadKm * math.Sqrt(rng.Float64())
	theta := rng.Float64() * 2 * math.Pi
	dLat := r * math.Cos(theta) / 111.0
	dLng := r * math.Sin(theta) / (111.0 * math.Cos(lat*math.Pi/180))
	return dLat, dLng
}

// demoPhoto draws an abstract gradient portrait placeholder (no real faces).
func demoPhoto(rng *rand.Rand) []byte {
	w, h := 600, 750
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	base := float64(rng.Intn(360))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			hue := math.Mod(base+float64(y)/float64(h)*60, 360)
			r, g, b := hsl(hue, 0.45, 0.55+0.15*float64(x)/float64(w))
			dx, dy := float64(x-w/2), float64(y-h*2/5)
			if dx*dx+dy*dy < 110*110 || (y > h*3/5 && math.Abs(dx) < float64(y-h*3/5)*0.9+120) {
				r, g, b = r*0.75, g*0.75, b*0.75
			}
			img.Set(x, y, color.RGBA{R: uint8(r * 255), G: uint8(g * 255), B: uint8(b * 255), A: 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func hsl(h, s, l float64) (float64, float64, float64) {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return math.Min(1, r+m), math.Min(1, g+m), math.Min(1, b+m)
}

func asciiOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 128 {
			b.WriteRune(r)
		}
	}
	return b.String()
}

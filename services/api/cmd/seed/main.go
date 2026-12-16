// Command seed creates demonstration profiles for local testing.
//
// Demo accounts are unmistakable: emails end with @demo.meetsme.invalid (a
// reserved, non-routable domain), first names carry no real identity, bios start
// with "[Démo]" and photos are abstract generated gradients. The command refuses
// to run when APP_ENV=production and can remove everything it created.
//
//	go run ./cmd/seed                       # create 24 demo profiles around Paris
//	go run ./cmd/seed -like you@example.com # demo profiles also like this account
//	go run ./cmd/seed -purge                # delete every demo account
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
	"time"

	authfeature "example.com/api/internal/features/auth"
	photosfeature "example.com/api/internal/features/photos"
	profilesfeature "example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/media"
)

const (
	demoDomain   = "@demo.meetsme.invalid"
	demoPassword = "DemoPassword1"
)

var (
	womenNames = []string{"Alma", "Inès", "Jade", "Lina", "Maëlle", "Nora", "Romane", "Salomé", "Zoé", "Clémence", "Elsa", "Iris"}
	menNames   = []string{"Adam", "Basile", "Côme", "Eliott", "Gaspard", "Hugo", "Malo", "Nathan", "Sacha", "Théo", "Victor", "Yanis"}
	interests  = []string{"hiking", "coffee", "cinema", "cooking", "travel", "music", "reading", "yoga", "photography", "board_games", "concerts", "wine", "running", "museums"}
	goals      = []string{"long_term", "short_term", "friendship", "unsure"}
	jobs       = []string{"Architecte", "Infirmier·e", "Développeur·se", "Enseignant·e", "Graphiste", "Chef·fe de projet", "Libraire", ""}
)

func main() {
	count := flag.Int("count", 24, "number of demo profiles to create")
	likeEmail := flag.String("like", "", "email of an existing account that every demo profile will like")
	purge := flag.Bool("purge", false, "delete all demo accounts and exit")
	lat := flag.Float64("lat", 48.8566, "center latitude")
	lon := flag.Float64("lon", 2.3522, "center longitude")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.IsProduction() {
		log.Fatal("refusing to seed demo data when APP_ENV=production")
	}

	ctx := context.Background()
	pool, err := db.ConnectWithRetry(ctx, cfg.DatabaseURL, 10*time.Second, time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := db.RunMigrations(ctx, pool); err != nil {
		log.Fatal(err)
	}
	storage, err := media.NewStorage(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}

	secret := []byte(cfg.JWTSecret)
	signer := media.NewSigner(secret)
	photos := photosfeature.NewService(photosfeature.NewPGRepository(pool), storage, signer)
	auth := authfeature.NewService(authfeature.NewPGRepository(pool), secret, mailer.DiscardMailer{}, photos)
	profiles := profilesfeature.NewService(profilesfeature.NewPGRepository(pool), signer)

	if *purge {
		rows, err := pool.Query(ctx, `SELECT id FROM users WHERE email LIKE '%' || $1`, demoDomain)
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
			if err := auth.DeleteAccount(ctx, id, demoPassword); err != nil {
				log.Printf("delete %s: %v", id, err)
			}
		}
		fmt.Printf("deleted %d demo accounts\n", len(ids))
		return
	}

	var targetID string
	if *likeEmail != "" {
		if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, authfeature.NormalizeEmail(*likeEmail)).Scan(&targetID); err != nil {
			log.Fatalf("account %s not found: %v", *likeEmail, err)
		}
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	created := 0
	for i := 0; i < *count; i++ {
		gender, names, wants := "woman", womenNames, []string{"man"}
		switch i % 4 {
		case 1:
			gender, names, wants = "man", menNames, []string{"woman"}
		case 2:
			gender, names, wants = "woman", womenNames, []string{"man", "woman"}
		case 3:
			gender, names, wants = "man", menNames, []string{"woman", "man"}
		}
		name := names[rng.Intn(len(names))]
		email := fmt.Sprintf("demo%d-%d%s", time.Now().Unix(), i, demoDomain)
		_, user, err := auth.Register(ctx, email, demoPassword, "seed", "")
		if err != nil {
			log.Fatalf("register demo user: %v", err)
		}

		age := 21 + rng.Intn(25)
		birthdate := time.Now().AddDate(-age, -rng.Intn(11), -rng.Intn(27)).Format("2006-01-02")
		picked := map[string]bool{}
		for len(picked) < 3+rng.Intn(3) {
			picked[interests[rng.Intn(len(interests))]] = true
		}
		slugs := make([]string, 0, len(picked))
		for s := range picked {
			slugs = append(slugs, s)
		}
		if _, err := profiles.Upsert(ctx, user.ID, profilesfeature.UpsertProfileRequest{
			FirstName:        name,
			Birthdate:        birthdate,
			Gender:           gender,
			Bio:              "[Démo] Profil de démonstration généré automatiquement pour tester l'application.",
			Occupation:       jobs[rng.Intn(len(jobs))],
			RelationshipGoal: goals[rng.Intn(len(goals))],
			Interests:        slugs,
			InterestedIn:     wants,
		}); err != nil {
			log.Fatalf("profile: %v", err)
		}

		// Spread profiles within ~15 km of the center.
		angle := rng.Float64() * 2 * math.Pi
		dist := rng.Float64() * 15
		pLat := *lat + dist/111*math.Cos(angle)
		pLon := *lon + dist/(111*math.Cos(*lat*math.Pi/180))*math.Sin(angle)
		if _, err := profiles.UpdateLocation(ctx, user.ID, profilesfeature.LocationRequest{Latitude: &pLat, Longitude: &pLon, City: "Paris"}); err != nil {
			log.Fatalf("location: %v", err)
		}

		for p := 0; p < 1+rng.Intn(3); p++ {
			if _, err := photos.Upload(ctx, user.ID, gradientPNG(rng)); err != nil {
				log.Fatalf("photo: %v", err)
			}
		}

		if targetID != "" {
			if _, err := pool.Exec(ctx, `
				INSERT INTO swipes (swiper_id, target_id, direction) VALUES ($1, $2, 'like')
				ON CONFLICT DO NOTHING
			`, user.ID, targetID); err != nil {
				log.Fatalf("like: %v", err)
			}
		}
		created++
	}
	fmt.Printf("created %d demo profiles (password %q, emails *%s)\n", created, demoPassword, demoDomain)
}

// gradientPNG draws an abstract two-colour gradient: obviously not a person.
func gradientPNG(rng *rand.Rand) []byte {
	const w, h = 480, 600
	from := color.RGBA{uint8(120 + rng.Intn(120)), uint8(60 + rng.Intn(120)), uint8(60 + rng.Intn(140)), 255}
	to := color.RGBA{uint8(20 + rng.Intn(80)), uint8(20 + rng.Intn(80)), uint8(60 + rng.Intn(120)), 255}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		t := float64(y) / h
		for x := 0; x < w; x++ {
			s := t*0.8 + float64(x)/w*0.2
			img.Set(x, y, color.RGBA{
				uint8(float64(from.R)*(1-s) + float64(to.R)*s),
				uint8(float64(from.G)*(1-s) + float64(to.G)*s),
				uint8(float64(from.B)*(1-s) + float64(to.B)*s),
				255,
			})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

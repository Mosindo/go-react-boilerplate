// Command seed creates clearly flagged demonstration accounts so the app can
// be tried locally. Demo users have is_demo = true, use the reserved
// ".invalid" e-mail domain (RFC 2606) and are shown with a "Démo" badge.
// The command refuses to run when APP_ENV=production.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	authfeature "example.com/api/internal/features/auth"
	photosfeature "example.com/api/internal/features/photos"
	profilesfeature "example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
)

const demoDomain = "demo.braise.invalid"

type demoPerson struct {
	Name      string
	Gender    string
	Seeking   []string
	Age       int
	Job       string
	Bio       string
	Interests []string
	Palette   [2]color.RGBA
}

var people = []demoPerson{
	{"Camille", "woman", []string{"man"}, 29, "Architecte", "Toujours partante pour un marché le dimanche matin et une expo en semaine.", []string{"museums", "coffee", "hiking", "photography"}, [2]color.RGBA{{232, 96, 60, 255}, {94, 38, 54, 255}}},
	{"Lucas", "man", []string{"woman"}, 31, "Kiné", "Grimpeur du dimanche, cuisinier du lundi au samedi.", []string{"climbing", "cooking", "travel", "music"}, [2]color.RGBA{{70, 120, 110, 255}, {24, 40, 52, 255}}},
	{"Sarah", "woman", []string{"man", "woman"}, 27, "Data analyst", "Je cherche quelqu'un avec qui refaire le monde autour d'un jeu de société.", []string{"board_games", "tech", "series", "brunch"}, [2]color.RGBA{{210, 150, 80, 255}, {60, 34, 60, 255}}},
	{"Nicolas", "man", []string{"woman"}, 34, "Professeur de musique", "Pianiste, amateur de vieux films et de longues balades.", []string{"music", "cinema", "concerts", "reading"}, [2]color.RGBA{{120, 90, 160, 255}, {30, 24, 48, 255}}},
	{"Léa", "woman", []string{"man"}, 25, "Infirmière", "Rires faciles, cœur sur la main, passion pâtisserie.", []string{"baking", "dance", "animals", "festivals"}, [2]color.RGBA{{230, 120, 120, 255}, {80, 30, 40, 255}}},
	{"Thomas", "man", []string{"woman", "man"}, 30, "Développeur", "Vélo, café filtre et podcasts de sciences.", []string{"cycling", "coffee", "science", "tech"}, [2]color.RGBA{{60, 140, 170, 255}, {20, 36, 56, 255}}},
	{"Inès", "woman", []string{"man"}, 32, "Avocate", "Je parle trois langues et je rêve d'en apprendre une quatrième avec toi.", []string{"languages", "travel", "wine", "theatre"}, [2]color.RGBA{{190, 80, 110, 255}, {50, 20, 40, 255}}},
	{"Hugo", "man", []string{"woman"}, 28, "Chef de projet", "Trail le matin, ciné le soir.", []string{"running", "cinema", "camping", "football"}, [2]color.RGBA{{110, 150, 80, 255}, {30, 44, 30, 255}}},
	{"Alex", "nonbinary", []string{"woman", "man", "nonbinary"}, 26, "Illustrateur·rice", "Carnet de croquis toujours dans la poche.", []string{"painting", "writing", "museums", "gardening"}, [2]color.RGBA{{240, 170, 90, 255}, {90, 50, 30, 255}}},
	{"Manon", "woman", []string{"woman"}, 30, "Journaliste", "Curieuse de tout, surtout des gens.", []string{"reading", "writing", "yoga", "coffee"}, [2]color.RGBA{{200, 110, 160, 255}, {50, 26, 50, 255}}},
	{"Julie", "woman", []string{"woman", "nonbinary"}, 33, "Vétérinaire", "Chats, randonnée et soirées jeux.", []string{"animals", "hiking", "board_games", "wine"}, [2]color.RGBA{{150, 120, 200, 255}, {36, 30, 60, 255}}},
	{"Karim", "man", []string{"woman"}, 35, "Entrepreneur", "J'aime les projets un peu fous et les dîners qui durent.", []string{"cooking", "travel", "volunteering", "swimming"}, [2]color.RGBA{{200, 140, 60, 255}, {50, 30, 20, 255}}},
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.IsProduction() {
		return errors.New("refusing to seed demo accounts when APP_ENV=production")
	}
	lat := envFloat("SEED_LATITUDE", 48.8566)
	lng := envFloat("SEED_LONGITUDE", 2.3522)
	password := os.Getenv("SEED_PASSWORD")
	if password == "" {
		password = "DemoPassword1"
	}

	ctx := context.Background()
	pool, err := db.ConnectWithRetry(ctx, cfg.DatabaseURL, 30*time.Second, time.Second)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.RunMigrations(ctx, pool); err != nil {
		return err
	}
	store, err := storage.NewLocalStorage(cfg.UploadDir)
	if err != nil {
		return err
	}
	signer := storage.NewSigner([]byte(cfg.JWTSecret), time.Hour)
	authService := authfeature.NewService(authfeature.NewPGRepository(pool), []byte(cfg.JWTSecret), mailer.LogMailer{}, store, realtime.NewHub())
	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(pool), signer)
	photosService := photosfeature.NewService(photosfeature.NewPGRepository(pool), store, signer)

	created := 0
	for i, p := range people {
		email := fmt.Sprintf("%s@%s", strings.ToLower(asciiName(p.Name)), demoDomain)
		_, user, err := authService.Register(ctx, email, password, "seed", "")
		if errors.Is(err, authfeature.ErrEmailExists) {
			continue
		}
		if err != nil {
			return fmt.Errorf("register %s: %w", email, err)
		}
		if _, err := pool.Exec(ctx, `UPDATE users SET is_demo = TRUE WHERE id = $1`, user.ID); err != nil {
			return err
		}
		if err := profilesService.SaveProfile(ctx, user.ID, profilesfeature.ProfileInput{
			FirstName: p.Name,
			Birthdate: time.Now().AddDate(-p.Age, -(i % 11), -i).Format(time.DateOnly),
			Gender:    p.Gender,
			Bio:       p.Bio,
			JobTitle:  p.Job,
			City:      "Paris",
			Interests: p.Interests,
		}); err != nil {
			return fmt.Errorf("profile %s: %w", email, err)
		}
		if err := profilesService.SavePreferences(ctx, user.ID, profilesfeature.PreferencesInput{
			InterestedIn: p.Seeking, AgeMin: 18, AgeMax: 60, MaxDistanceKm: 100,
		}); err != nil {
			return err
		}
		angle := float64(i) * 2 * math.Pi / float64(len(people))
		radius := 0.02 + 0.01*float64(i%4)
		if err := profilesService.SetLocation(ctx, user.ID, lat+radius*math.Sin(angle), lng+radius*math.Cos(angle)); err != nil {
			return err
		}
		for n := 0; n < 2; n++ {
			if err := photosService.Add(ctx, user.ID, portrait(p.Palette, n)); err != nil {
				return fmt.Errorf("photo %s: %w", email, err)
			}
		}
		created++
	}

	// Every other demo account already likes Camille, so a tester signed in as
	// camille@demo.braise.invalid gets an instant match on each like.
	if _, err := pool.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, action)
		SELECT u2.id, u1.id, 'like' FROM users u1, users u2
		WHERE u1.email = $1 AND u2.email LIKE '%@' || $2 AND u2.id <> u1.id AND u2.email <> $1
		ON CONFLICT DO NOTHING
	`, "camille@"+demoDomain, demoDomain); err != nil {
		return err
	}

	log.Printf("seed done: %d demo accounts created (password: SEED_PASSWORD or the documented default), domain @%s", created, demoDomain)
	return nil
}

// portrait renders an abstract placeholder portrait (no real person).
func portrait(palette [2]color.RGBA, variant int) []byte {
	const w, h = 600, 800
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	cx, cy := float64(w)/2, float64(h)*0.42
	if variant == 1 {
		cx, cy = float64(w)*0.35, float64(h)*0.55
	}
	for y := 0; y < h; y++ {
		t := float64(y) / h
		for x := 0; x < w; x++ {
			c := mix(palette[0], palette[1], t)
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			if d < 150 {
				c = mix(c, color.RGBA{250, 236, 222, 255}, 0.55*(1-d/150))
			}
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t) }
	return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), 255}
}

func asciiName(name string) string {
	r := strings.NewReplacer("é", "e", "è", "e", "ë", "e", "ï", "i", "î", "i", "ç", "c", "É", "E")
	return r.Replace(name)
}

func envFloat(key string, fallback float64) float64 {
	if v, err := strconv.ParseFloat(os.Getenv(key), 64); err == nil {
		return v
	}
	return fallback
}

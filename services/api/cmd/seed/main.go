// Command seed creates clearly flagged demo members for local testing.
//
// Demo accounts use the reserved ".invalid" e-mail domain, are stored with
// users.is_demo = TRUE, show a "Démo" badge in the app, are hidden from real
// members in production, and this command refuses to run when APP_ENV=production.
//
//	go run ./cmd/seed                         # create demo members around Paris
//	go run ./cmd/seed -lat 45.76 -lon 4.84    # ...around another location
//	go run ./cmd/seed -likes me@example.com   # demo members like this account
//	go run ./cmd/seed -purge                  # delete every demo member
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
	"math/rand"
	"time"

	"example.com/api/internal/app"
	"example.com/api/internal/features/auth"
	"example.com/api/internal/features/matching"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	demoDomain   = "demo.invalid"
	demoPassword = "DemoPassword1"
)

type demo struct {
	slug, name, gender, lookingFor, job, bio string
	interestedIn                             []string
	age                                      int
	interests                                []string
	hue                                      float64
}

var demos = []demo{
	{"camille", "Camille", "woman", "serious", "Architecte", "Amoureuse des marchés du dimanche et des longues balades au bord de l'eau.", []string{"man"}, 29, []string{"hiking", "coffee", "museums", "photography"}, 12},
	{"lucas", "Lucas", "man", "serious", "Kiné", "Grimpeur du week-end, cuisinier du dimanche. Je cherche quelqu'un avec qui partager les deux.", []string{"woman"}, 31, []string{"climbing", "cooking", "travel"}, 200},
	{"ines", "Inès", "woman", "unsure", "Étudiante en médecine", "Entre deux gardes, je lis des polars et je teste des cafés.", []string{"man", "woman"}, 25, []string{"reading", "coffee", "yoga"}, 330},
	{"hugo", "Hugo", "man", "casual", "Développeur", "Jeux de société, synthés vintage et ramen. Pas forcément dans cet ordre.", []string{"woman"}, 27, []string{"board_games", "music", "tech"}, 160},
	{"sarah", "Sarah", "woman", "serious", "Journaliste", "Toujours partante pour un concert ou un week-end improvisé.", []string{"man"}, 33, []string{"concerts", "travel", "writing"}, 40},
	{"nathan", "Nathan", "man", "friends", "Professeur", "Nouveau dans le quartier, je cherche des gens avec qui courir et refaire le monde.", []string{"woman", "man"}, 35, []string{"running", "cinema", "languages"}, 260},
	{"lea", "Léa", "woman", "serious", "Pâtissière", "Je fais les meilleurs financiers de la ville (selon ma mère).", []string{"man"}, 28, []string{"baking", "gardening", "animals"}, 20},
	{"sam", "Sam", "nonbinary", "unsure", "Illustratrice·eur", "Carnets de croquis, thé fumé et expos un peu bizarres.", []string{"woman", "man", "nonbinary"}, 26, []string{"drawing", "museums", "series"}, 290},
	{"thomas", "Thomas", "man", "serious", "Ingénieur", "Vélo le matin, jazz le soir. J'aime les gens curieux.", []string{"woman"}, 32, []string{"cycling", "music", "science"}, 220},
	{"chloe", "Chloé", "woman", "casual", "Photographe", "Toujours un argentique dans le sac. On va voir le coucher de soleil ?", []string{"man"}, 30, []string{"photography", "travel", "wine"}, 350},
	{"karim", "Karim", "man", "serious", "Infirmier", "Bénévole le samedi, brunch le dimanche. Simple et sincère.", []string{"woman"}, 34, []string{"volunteering", "brunch", "football"}, 180},
	{"julie", "Julie", "woman", "friends", "Product designer", "Danse, méditation et playlists trop longues.", []string{"woman", "man"}, 27, []string{"dance", "meditation", "music"}, 300},
	{"antoine", "Antoine", "man", "unsure", "Chef", "Si tu aimes manger, on va bien s'entendre.", []string{"woman", "man"}, 38, []string{"cooking", "wine", "nightlife"}, 30},
	{"manon", "Manon", "woman", "serious", "Vétérinaire", "Deux chats, un jardin, beaucoup de patience.", []string{"man"}, 31, []string{"animals", "gardening", "hiking"}, 100},
}

func main() {
	lat := flag.Float64("lat", 48.8566, "center latitude for demo members")
	lon := flag.Float64("lon", 2.3522, "center longitude for demo members")
	likes := flag.String("likes", "", "e-mail of an existing account that every demo member will like")
	purge := flag.Bool("purge", false, "delete all demo members and exit")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.IsProduction() {
		log.Fatal("refusing to seed demo data when APP_ENV=production")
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
	svc := app.NewServices(app.Options{Pool: pool, JWTSecret: []byte(cfg.JWTSecret), Storage: store, Mailer: mailer.Log{}})

	if *purge {
		n, err := purgeDemo(ctx, pool, svc)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("deleted %d demo members", n)
		return
	}

	rng := rand.New(rand.NewSource(42))
	created := 0
	var ids []string
	for _, d := range demos {
		email := fmt.Sprintf("%s@%s", d.slug, demoDomain)
		user, err := svc.Auth.RegisterDemo(ctx, email, demoPassword)
		if errors.Is(err, auth.ErrEmailExists) {
			var id string
			if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, email).Scan(&id); err != nil {
				log.Fatal(err)
			}
			ids = append(ids, id)
			continue
		}
		if err != nil {
			log.Fatalf("create %s: %v", email, err)
		}
		ids = append(ids, user.ID)

		birth := time.Now().AddDate(-d.age, -rng.Intn(11), -rng.Intn(27)).Format("2006-01-02")
		if _, err := svc.Profiles.Upsert(ctx, user.ID, profiles.UpsertRequest{
			FirstName: d.name, BirthDate: birth, Gender: d.gender, Bio: d.bio, JobTitle: d.job,
			LookingFor: d.lookingFor, InterestedIn: d.interestedIn, AgeMin: 18, AgeMax: 99,
			MaxDistanceKm: 100, Interests: d.interests,
		}); err != nil {
			log.Fatalf("profile %s: %v", d.name, err)
		}
		// Spread members within ~15 km of the center.
		angle := rng.Float64() * 2 * math.Pi
		dist := 1 + rng.Float64()*14
		dLat := dist / 111 * math.Cos(angle)
		dLon := dist / (111 * math.Cos(*lat*math.Pi/180)) * math.Sin(angle)
		if err := svc.Profiles.SetLocation(ctx, user.ID, *lat+dLat, *lon+dLon); err != nil {
			log.Fatalf("location %s: %v", d.name, err)
		}
		for i := 0; i < 2; i++ {
			if _, err := svc.Photos.Upload(ctx, user.ID, avatar(d.hue+float64(i)*25, i)); err != nil {
				log.Fatalf("photo %s: %v", d.name, err)
			}
		}
		created++
	}
	log.Printf("demo members ready: %d created, %d total (password: %s, e-mails: <name>@%s)", created, len(ids), demoPassword, demoDomain)

	if *likes != "" {
		var targetID string
		if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, auth.NormalizeEmail(*likes)).Scan(&targetID); err != nil {
			log.Fatalf("account %s not found: %v", *likes, err)
		}
		liked := 0
		var lastErr error
		for _, id := range ids {
			if _, err := svc.Matching.Like(ctx, id, targetID); err == nil {
				liked++
			} else if !errors.Is(err, matching.ErrAlreadySwiped) {
				lastErr = err
			}
		}
		if errors.Is(lastErr, matching.ErrTargetUnavailable) {
			log.Fatalf("%s has no complete profile yet: finish onboarding in the app (profile + photo), then rerun", *likes)
		}
		log.Printf("%d demo members now like %s: like them back in the app to get matches", liked, *likes)
	}
}

func purgeDemo(ctx context.Context, pool *pgxpool.Pool, svc *app.Services) (int, error) {
	rows, err := pool.Query(ctx, `SELECT id FROM users WHERE is_demo`)
	if err != nil {
		return 0, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return 0, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		if err := svc.Auth.DeleteAccount(ctx, id, demoPassword); err != nil {
			return 0, err
		}
	}
	return len(ids), nil
}

// avatar renders an abstract gradient picture: obviously not a real person.
func avatar(hue float64, variant int) []byte {
	const w, h = 720, 900
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	top := hsl(hue, 0.55, 0.62)
	bottom := hsl(hue+40, 0.5, 0.32)
	for y := 0; y < h; y++ {
		t := float64(y) / h
		row := mix(top, bottom, t)
		for x := 0; x < w; x++ {
			img.Set(x, y, row)
		}
	}
	cx, cy, r := float64(w)/2, float64(h)*0.42, 150.0+float64(variant)*30
	light := hsl(hue+180, 0.35, 0.85)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			if d < r {
				img.Set(x, y, mix(img.RGBAAt(x, y), light, 0.55*(1-d/r)+0.2))
			}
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

func hsl(h, s, l float64) color.RGBA {
	h = math.Mod(h, 360) / 360
	hue := func(p, q, t float64) float64 {
		if t < 0 {
			t++
		}
		if t > 1 {
			t--
		}
		switch {
		case t < 1.0/6:
			return p + (q-p)*6*t
		case t < 0.5:
			return q
		case t < 2.0/3:
			return p + (q-p)*(2.0/3-t)*6
		}
		return p
	}
	q := l * (1 + s)
	if l >= 0.5 {
		q = l + s - l*s
	}
	p := 2*l - q
	return color.RGBA{uint8(hue(p, q, h+1.0/3) * 255), uint8(hue(p, q, h) * 255), uint8(hue(p, q, h-1.0/3) * 255), 255}
}

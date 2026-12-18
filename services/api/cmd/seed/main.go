// Command seed creates clearly-flagged demonstration members for local
// development and QA. It refuses to run when APP_ENV=production.
//
// Demo members use the reserved ".invalid" email domain (RFC 2606) so they can
// never belong to a real person, carry users.is_demo = true (shown as a "Démo"
// badge in the app) and get generated abstract pictures instead of real faces.
//
//	go run ./cmd/seed                         # create demo members
//	go run ./cmd/seed -likes-for you@mail.com # demo members pre-like you
//	go run ./cmd/seed -purge                  # delete every demo member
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
	"os"
	"strings"
	"time"

	authfeature "example.com/api/internal/features/auth"
	photosfeature "example.com/api/internal/features/photos"
	profilesfeature "example.com/api/internal/features/profiles"
	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5/pgxpool"
)

const demoDomain = "demo.lueur.invalid"

type demo struct {
	name, gender, birthdate, bio, job, city string
	interestedIn                            []string
	lat, lng                                float64
	interests                               []string
	hue                                     float64
}

var demos = []demo{
	{"Camille", "woman", "1995-03-14", "Grimpeuse le week-end, lectrice le soir. Je cherche quelqu'un pour partager un café et de longues balades.", "Architecte", "Paris 11e", []string{"man"}, 48.858, 2.379, []string{"climbing", "reading", "coffee"}, 12},
	{"Léa", "woman", "1992-07-02", "Amoureuse des marchés du dimanche et des concerts improvisés.", "Infirmière", "Paris 18e", []string{"man", "woman"}, 48.892, 2.344, []string{"concerts", "cooking", "travel"}, 340},
	{"Inès", "woman", "1998-11-20", "Entre deux séries, je prépare mon prochain voyage. Bonne humeur garantie.", "Designer", "Montreuil", []string{"man"}, 48.861, 2.443, []string{"series", "travel", "photography"}, 28},
	{"Sarah", "woman", "1990-01-09", "Yoga le matin, jazz le soir. J'aime les gens curieux et drôles.", "Professeure", "Boulogne", []string{"man", "nonbinary"}, 48.835, 2.241, []string{"yoga", "jazz", "museums"}, 300},
	{"Manon", "woman", "1996-05-30", "Cuisine du monde et jeux de société : je recrute pour la prochaine soirée.", "Cheffe de projet", "Paris 15e", []string{"man"}, 48.842, 2.292, []string{"boardgames", "cooking", "wine"}, 45},
	{"Chloé", "woman", "1993-09-12", "Je cours plus vite que mon ombre (enfin presque). Partante pour un 10 km ?", "Kiné", "Vincennes", []string{"woman"}, 48.847, 2.439, []string{"running", "brunch", "animals"}, 190},
	{"Thomas", "man", "1991-04-18", "Vélo, photo argentique et bonnes adresses. Toujours partant pour découvrir un nouveau quartier.", "Développeur", "Paris 10e", []string{"woman"}, 48.876, 2.360, []string{"cycling", "photography", "coffee"}, 210},
	{"Hugo", "man", "1994-12-03", "Musicien amateur, cuisinier passionné. Je fais le meilleur risotto de l'est parisien.", "Ingénieur son", "Paris 20e", []string{"woman"}, 48.864, 2.398, []string{"instrument", "cooking", "concerts"}, 160},
	{"Karim", "man", "1989-06-25", "Randonneur, lecteur de polars, fan de cinéma coréen.", "Juriste", "Saint-Denis", []string{"woman", "man"}, 48.936, 2.357, []string{"hiking", "cinema", "reading"}, 100},
	{"Lucas", "man", "1997-02-11", "Toujours une idée de sortie. On commence par un verre en terrasse ?", "Commercial", "Paris 9e", []string{"woman"}, 48.877, 2.337, []string{"wine", "football", "travel"}, 60},
	{"Antoine", "man", "1993-08-08", "Grand amateur de musées et de petits restos. Calme, attentif, un peu geek.", "Data analyst", "Issy", []string{"woman"}, 48.824, 2.273, []string{"museums", "tech", "videogames"}, 230},
	{"Nathan", "man", "1999-10-01", "Danseur hip-hop, je cherche une partenaire de fous rires.", "Étudiant", "Paris 13e", []string{"woman", "nonbinary"}, 48.829, 2.355, []string{"dance", "hiphop", "series"}, 280},
	{"Alex", "nonbinary", "1995-01-27", "Illustrateur·ice, jardinier·e urbain·e, curieux·se de tout.", "Illustrateur·ice", "Paris 19e", []string{"woman", "man", "nonbinary"}, 48.884, 2.381, []string{"painting", "gardening", "writing"}, 140},
	{"Sacha", "nonbinary", "1992-03-05", "Électro, méditation et tartines au miel. Parlons de nos derniers coups de cœur.", "Traducteur·ice", "Pantin", []string{"woman", "nonbinary"}, 48.894, 2.409, []string{"electro", "meditation", "languages"}, 260},
	{"Julien", "man", "1987-05-16", "Papa d'un chat, adepte du brunch et des balades en forêt.", "Pharmacien", "Saint-Mandé", []string{"woman"}, 48.842, 2.418, []string{"animals", "brunch", "hiking"}, 80},
	{"Emma", "woman", "1988-12-22", "Théâtre, vin nature et discussions jusqu'à pas d'heure.", "Comédienne", "Paris 3e", []string{"man", "woman"}, 48.863, 2.360, []string{"theatre", "wine", "writing"}, 0},
}

func main() {
	likesFor := flag.String("likes-for", "", "email of an existing account that every compatible demo member should like")
	purge := flag.Bool("purge", false, "delete every demo member and exit")
	password := flag.String("password", envOr("SEED_PASSWORD", "DemoLueur2026"), "password for demo accounts (development only)")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.IsProduction() {
		log.Fatal("refusing to seed demo data when APP_ENV=production")
	}

	ctx := context.Background()
	pool, err := db.ConnectWithRetry(ctx, cfg.DatabaseURL, 15*time.Second, time.Second)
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
	signer := media.NewSigner([]byte(cfg.JWTSecret))
	photos := photosfeature.NewService(photosfeature.NewPGRepository(pool), store, signer)
	auth := authfeature.NewService(authfeature.NewPGRepository(pool), []byte(cfg.JWTSecret), authfeature.Options{Purger: photos})

	if *purge {
		purgeDemo(ctx, pool, photos)
		return
	}

	profiles := profilesfeature.NewService(profilesfeature.NewPGRepository(pool), signer)
	interestIDs := loadInterestIDs(ctx, pool)

	created := 0
	for i, d := range demos {
		email := fmt.Sprintf("%s.%d@%s", strings.ToLower(asciiFold(d.name)), i+1, demoDomain)
		var exists bool
		_ = pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE email = $1)`, email).Scan(&exists)
		if exists {
			continue
		}
		_, user, err := auth.Register(ctx, email, *password, "seed", "")
		if err != nil {
			log.Fatalf("register %s: %v", email, err)
		}
		if _, err := pool.Exec(ctx, `UPDATE users SET is_demo = TRUE WHERE id = $1`, user.ID); err != nil {
			log.Fatal(err)
		}
		ids := make([]int, 0, len(d.interests))
		for _, slug := range d.interests {
			if id, ok := interestIDs[slug]; ok {
				ids = append(ids, id)
			}
		}
		if _, err := profiles.Upsert(ctx, user.ID, profilesfeature.UpsertProfileInput{
			FirstName: d.name, Birthdate: d.birthdate, Gender: d.gender,
			Bio: "[Profil de démonstration] " + d.bio, JobTitle: d.job, City: d.city, InterestIDs: ids,
		}); err != nil {
			log.Fatalf("profile %s: %v", d.name, err)
		}
		if _, err := profiles.UpdatePreferences(ctx, user.ID, profilesfeature.PreferencesInput{
			InterestedIn: d.interestedIn, MinAge: 18, MaxAge: 99, MaxDistanceKm: 100,
		}); err != nil {
			log.Fatal(err)
		}
		lat, lng := d.lat, d.lng
		if _, err := profiles.SetLocation(ctx, user.ID, profilesfeature.LocationInput{Latitude: &lat, Longitude: &lng}); err != nil {
			log.Fatal(err)
		}
		for v := 0; v < 2; v++ {
			if _, err := photos.Upload(ctx, user.ID, artwork(d.hue+float64(v*35), v)); err != nil {
				log.Fatalf("photo %s: %v", d.name, err)
			}
		}
		created++
	}
	log.Printf("demo members created: %d (password: %q, domain: %s)", created, *password, demoDomain)

	if *likesFor != "" {
		likeTarget(ctx, pool, strings.ToLower(strings.TrimSpace(*likesFor)))
	}
}

func likeTarget(ctx context.Context, pool *pgxpool.Pool, email string) {
	var targetID string
	if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, email).Scan(&targetID); err != nil {
		log.Fatalf("account %s not found: create it in the app first", email)
	}
	tag, err := pool.Exec(ctx, `
		INSERT INTO swipes (swiper_id, target_id, action)
		SELECT u.id, $1, 'like'
		FROM users u
		JOIN profiles p ON p.user_id = u.id
		LEFT JOIN profiles t ON t.user_id = $1
		WHERE u.is_demo AND u.id <> $1
		  AND (t.gender IS NULL OR t.gender = ANY((SELECT interested_in FROM preferences WHERE user_id = u.id)))
		ON CONFLICT DO NOTHING
	`, targetID)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("%d demo members now like %s: like them back to get matches", tag.RowsAffected(), email)
}

func purgeDemo(ctx context.Context, pool *pgxpool.Pool, photos *photosfeature.Service) {
	rows, err := pool.Query(ctx, `SELECT id FROM users WHERE is_demo`)
	if err != nil {
		log.Fatal(err)
	}
	var ids []string
	for rows.Next() {
		var id string
		_ = rows.Scan(&id)
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		keys, _ := photos.StorageKeysForUser(ctx, id)
		if _, err := pool.Exec(ctx, `DELETE FROM conversations c WHERE EXISTS (SELECT 1 FROM conversation_participants cp WHERE cp.conversation_id = c.id AND cp.user_id = $1)`, id); err != nil {
			log.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `DELETE FROM users WHERE id = $1 AND is_demo`, id); err != nil {
			log.Fatal(err)
		}
		photos.DeleteObjects(ctx, keys)
	}
	log.Printf("demo members deleted: %d", len(ids))
}

func loadInterestIDs(ctx context.Context, pool *pgxpool.Pool) map[string]int {
	rows, err := pool.Query(ctx, `SELECT slug, id FROM interests`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var slug string
		var id int
		_ = rows.Scan(&slug, &id)
		out[slug] = id
	}
	return out
}

// artwork renders an abstract gradient picture so no real face is ever used.
func artwork(hue float64, variant int) []byte {
	const w, h = 720, 960
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	c1 := hsl(hue, 0.55, 0.62)
	c2 := hsl(hue+40, 0.5, 0.28)
	cx, cy := float64(w)*0.5, float64(h)*(0.38+0.1*float64(variant))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := float64(y) / h
			r := lerp(c1.R, c2.R, t)
			g := lerp(c1.G, c2.G, t)
			b := lerp(c1.B, c2.B, t)
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			if d < 190 {
				k := 0.35 * (1 - d/190)
				r, g, b = r+(255-r)*k, g+(255-g)*k, b+(255-b)*k
			}
			img.Set(x, y, color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

type rgb struct{ R, G, B float64 }

func hsl(h, s, l float64) rgb {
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
	return rgb{hue(p, q, h+1.0/3) * 255, hue(p, q, h) * 255, hue(p, q, h-1.0/3) * 255}
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func asciiFold(s string) string {
	replacer := strings.NewReplacer("é", "e", "è", "e", "ê", "e", "ë", "e", "à", "a", "ï", "i", "î", "i", "ô", "o", "ç", "c", "É", "E", "Î", "I")
	return replacer.Replace(s)
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// Command seed creates clearly labelled demo members for local testing.
//
// Demo accounts are flagged users.is_demo = true, use the reserved
// ".invalid" e-mail domain, carry a "Profil de démonstration" bio and
// synthetic illustrated photos, and are only shown to real members when the
// API runs with SHOW_DEMO_PROFILES=true (refused in production).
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
	"image/png"
	"log"
	"math"
	mrand "math/rand/v2"
	"os"
	"strings"
	"time"

	"example.com/api/internal/platform/db"
	"example.com/api/internal/platform/imaging"
	"example.com/api/internal/platform/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

var names = map[string][]string{
	"woman":     {"Camille", "Léa", "Manon", "Inès", "Chloé", "Sarah", "Jade", "Louise", "Zoé", "Nina"},
	"man":       {"Lucas", "Hugo", "Nathan", "Karim", "Louis", "Théo", "Yanis", "Arthur", "Malik", "Paul"},
	"nonbinary": {"Sacha", "Alex", "Charlie", "Eden"},
}

var jobs = []string{"Architecte", "Infirmier·e", "Développeur·se", "Professeur·e", "Photographe", "Cheffe de projet", "Musicien·ne", "Libraire", ""}

func main() {
	count := flag.Int("count", 24, "number of demo members to create")
	lat := flag.Float64("lat", 48.8566, "latitude of the demo area centre")
	lng := flag.Float64("lng", 2.3522, "longitude of the demo area centre")
	likeEmail := flag.String("like-email", "", "make about half of the demo members like this existing account (to test matches)")
	reset := flag.Bool("reset", false, "delete existing demo members first")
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
	password := os.Getenv("DEMO_PASSWORD")
	if password == "" {
		password = "Demo-" + randomHex(6) + "9"
	}

	ctx := context.Background()
	pool, err := db.ConnectWithRetry(ctx, databaseURL, 30*time.Second, time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := db.RunMigrations(ctx, pool); err != nil {
		log.Fatal(err)
	}
	store, err := storage.NewLocalDisk(uploadDir)
	if err != nil {
		log.Fatal(err)
	}

	if *reset {
		if err := deleteDemo(ctx, pool, store); err != nil {
			log.Fatal(err)
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}

	var likeTarget string
	if *likeEmail != "" {
		if err := pool.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, strings.ToLower(strings.TrimSpace(*likeEmail))).Scan(&likeTarget); err != nil {
			log.Fatalf("account %s not found: register it in the app first", *likeEmail)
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

	rng := mrand.New(mrand.NewPCG(uint64(time.Now().UnixNano()), 7))
	genders := []string{"woman", "man", "woman", "man", "nonbinary"}
	created := 0
	for i := 0; i < *count; i++ {
		gender := genders[i%len(genders)]
		name := names[gender][rng.IntN(len(names[gender]))]
		email := fmt.Sprintf("demo-%s@demo.invalid", randomHex(5))
		age := 21 + rng.IntN(25)
		birth := time.Now().AddDate(-age, -rng.IntN(11), -rng.IntN(27))
		// Random point within ~15 km, rounded like real locations.
		dist := rng.Float64() * 15
		angle := rng.Float64() * 2 * math.Pi
		pLat := math.Round((*lat+dist/111*math.Cos(angle))*100) / 100
		pLng := math.Round((*lng+dist/(111*math.Cos(*lat*math.Pi/180))*math.Sin(angle))*100) / 100

		interested := []string{"woman", "man", "nonbinary"}
		switch rng.IntN(3) {
		case 0:
			interested = []string{"woman"}
		case 1:
			interested = []string{"man"}
		}
		if likeTarget != "" && i%2 == 0 {
			interested = []string{"woman", "man", "nonbinary"}
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			log.Fatal(err)
		}
		var userID string
		if err := tx.QueryRow(ctx, `INSERT INTO users (email, password_hash, is_demo) VALUES ($1, $2, TRUE) RETURNING id`, email, string(hash)).Scan(&userID); err != nil {
			log.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO profiles (user_id, first_name, birthdate, gender, bio, job_title, city, latitude, longitude, location_updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, 'Zone de démo', $7, $8, NOW())
		`, userID, name, birth, gender, "Profil de démonstration — ce compte n'appartient à personne.", jobs[rng.IntN(len(jobs))], pLat, pLng); err != nil {
			log.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO preferences (user_id, interested_in, age_min, age_max, max_distance_km) VALUES ($1, $2, 18, 99, 100)
		`, userID, interested); err != nil {
			log.Fatal(err)
		}
		picked := map[int]bool{}
		for len(picked) < 4 && len(interestIDs) > 0 {
			picked[interestIDs[rng.IntN(len(interestIDs))]] = true
		}
		for id := range picked {
			if _, err := tx.Exec(ctx, `INSERT INTO user_interests (user_id, interest_id) VALUES ($1, $2)`, userID, id); err != nil {
				log.Fatal(err)
			}
		}
		for pos := 0; pos < 2; pos++ {
			res, err := imaging.Process(demoPicture(name, i*7+pos))
			if err != nil {
				log.Fatal(err)
			}
			key := randomHex(16)
			if err := store.Put(key+".jpg", res.Full); err != nil {
				log.Fatal(err)
			}
			if err := store.Put(key+"_thumb.jpg", res.Thumb); err != nil {
				log.Fatal(err)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO photos (user_id, storage_key, position, width, height, size_bytes) VALUES ($1, $2, $3, $4, $5, $6)
			`, userID, key, pos, res.Width, res.Height, len(res.Full)); err != nil {
				log.Fatal(err)
			}
		}
		if likeTarget != "" && i%2 == 0 {
			if _, err := tx.Exec(ctx, `INSERT INTO swipes (swiper_id, target_id, action) VALUES ($1, $2, 'like')`, userID, likeTarget); err != nil {
				log.Fatal(err)
			}
		}
		if err := tx.Commit(ctx); err != nil {
			log.Fatal(err)
		}
		created++
	}

	fmt.Printf("Created %d demo members (e-mails *@demo.invalid, password: %s)\n", created, password)
	fmt.Println("Start the API with SHOW_DEMO_PROFILES=true to see them in discovery.")
}

func deleteDemo(ctx context.Context, pool *pgxpool.Pool, store storage.Store) error {
	rows, err := pool.Query(ctx, `SELECT p.storage_key FROM photos p JOIN users u ON u.id = p.user_id WHERE u.is_demo`)
	if err != nil {
		return err
	}
	var keys []string
	for rows.Next() {
		var k string
		_ = rows.Scan(&k)
		keys = append(keys, k)
	}
	rows.Close()
	tag, err := pool.Exec(ctx, `DELETE FROM users WHERE is_demo`)
	if err != nil {
		return err
	}
	for _, k := range keys {
		_ = store.Delete(k + ".jpg")
		_ = store.Delete(k + "_thumb.jpg")
	}
	fmt.Printf("Deleted %d previous demo members\n", tag.RowsAffected())
	return nil
}

// demoPicture renders an obviously synthetic portrait: a warm gradient with
// the member's initial and a "DEMO" label.
func demoPicture(name string, seed int) []byte {
	const w, h = 600, 800
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	palettes := [][2]color.RGBA{
		{{200, 85, 61, 255}, {91, 42, 76, 255}},
		{{233, 168, 96, 255}, {160, 70, 60, 255}},
		{{120, 90, 140, 255}, {40, 30, 60, 255}},
		{{90, 140, 120, 255}, {30, 60, 70, 255}},
	}
	p := palettes[seed%len(palettes)]
	for y := 0; y < h; y++ {
		t := float64(y) / h
		c := color.RGBA{
			uint8(float64(p[0].R)*(1-t) + float64(p[1].R)*t),
			uint8(float64(p[0].G)*(1-t) + float64(p[1].G)*t),
			uint8(float64(p[0].B)*(1-t) + float64(p[1].B)*t),
			255,
		}
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	drawScaledText(img, strings.ToUpper(string([]rune(name)[:1])), 24, w/2, h/2-40)
	drawScaledText(img, "DEMO", 6, w/2, h-120)
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func drawScaledText(dst *image.RGBA, text string, scale, cx, cy int) {
	face := basicfont.Face7x13
	small := image.NewAlpha(image.Rect(0, 0, 7*len(text), 13))
	d := &font.Drawer{Dst: small, Src: image.Opaque, Face: face, Dot: fixed.P(0, 11)}
	d.DrawString(text)
	sw, sh := small.Bounds().Dx()*scale, small.Bounds().Dy()*scale
	x0, y0 := cx-sw/2, cy-sh/2
	for y := 0; y < sh; y++ {
		for x := 0; x < sw; x++ {
			if small.AlphaAt(x/scale, y/scale).A > 0 {
				dst.SetRGBA(x0+x, y0+y, color.RGBA{255, 248, 240, 255})
			}
		}
	}
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

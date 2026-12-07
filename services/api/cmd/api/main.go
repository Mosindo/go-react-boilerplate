package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	authfeature "example.com/api/internal/features/auth"
	chatfeature "example.com/api/internal/features/chat"
	matchingfeature "example.com/api/internal/features/matching"
	notificationsfeature "example.com/api/internal/features/notifications"
	photosfeature "example.com/api/internal/features/photos"
	profilesfeature "example.com/api/internal/features/profiles"
	safetyfeature "example.com/api/internal/features/safety"
	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	platformhandlers "example.com/api/internal/platform/handlers"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"example.com/api/internal/platform/urlsign"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// deps groups the infrastructure shared by every feature.
type deps struct {
	cfg     config.Config
	pool    *pgxpool.Pool
	storage storage.Storage
	mailer  mailer.Mailer
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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

	var mail mailer.Mailer = mailer.Log{}
	if cfg.SMTP.Enabled() {
		mail = &mailer.SMTP{Host: cfg.SMTP.Host, Port: cfg.SMTP.Port, Username: cfg.SMTP.Username, Password: cfg.SMTP.Password, From: cfg.SMTP.From}
	} else {
		log.Printf(`{"event":"mailer_dev_mode","message":"SMTP_HOST not set: recovery codes are written to the server log"}`)
	}

	router, err := setupRouter(deps{cfg: cfg, pool: pool, storage: store, mailer: mail})
	if err != nil {
		log.Fatal(err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("api listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

func setupRouter(d deps) (*gin.Engine, error) {
	r := gin.New()
	// Only trust X-Forwarded-For from configured proxies; otherwise clients
	// could spoof their IP and dodge rate limits.
	if err := r.SetTrustedProxies(d.cfg.TrustedProxies); err != nil {
		return nil, err
	}
	r.MaxMultipartMemory = 12 << 20
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(d.cfg.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.RateLimitByIP(middleware.NewRateLimiter(600, time.Minute)))

	jwtSecret := []byte(d.cfg.JWTSecret)
	requireUser := middleware.RequireUser(jwtSecret)
	urls := media.NewURLs(urlsign.New(jwtSecret, time.Hour), d.cfg.PublicAPIURL)

	matchingRepo := matchingfeature.NewPGRepository(d.pool)
	hub := realtime.NewHub(func(token string) (string, time.Time, error) {
		claims, err := middleware.ParseAccessToken(jwtSecret, token)
		if err != nil {
			return "", time.Time{}, err
		}
		return claims.UserID, claims.ExpiresAt, nil
	}, func(userID string) {
		_ = matchingRepo.TouchActivity(context.Background(), userID)
	})

	notificationsService := notificationsfeature.NewService(notificationsfeature.NewPGRepository(d.pool), hub)
	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(d.pool))
	authService := authfeature.NewService(authfeature.NewPGRepository(d.pool), jwtSecret, d.mailer, d.storage, hub)
	photosService := photosfeature.NewService(photosfeature.NewPGRepository(d.pool), d.storage)
	matchingService := matchingfeature.NewService(matchingRepo, profilesService, notificationsService, hub)
	chatService := chatfeature.NewService(chatfeature.NewPGRepository(d.pool), notificationsService, hub)
	safetyService := safetyfeature.NewService(safetyfeature.NewPGRepository(d.pool), hub)

	perUser := func(events int, per time.Duration) gin.HandlerFunc {
		return middleware.RateLimitByUser(middleware.NewRateLimiter(events, per))
	}
	perIP := func(events int, per time.Duration) gin.HandlerFunc {
		return middleware.RateLimitByIP(middleware.NewRateLimiter(events, per))
	}

	r.GET("/health", platformhandlers.NewHealthHandler(d.pool))
	r.GET("/ws", hub.Handler())

	authfeature.RegisterRoutes(r, authfeature.NewHandler(authService), requireUser, perIP(20, time.Minute), perIP(5, 15*time.Minute))
	profilesfeature.RegisterRoutes(r, profilesfeature.NewHandler(profilesService, urls), requireUser)
	photosfeature.RegisterRoutes(r, photosfeature.NewHandler(photosService, urls), requireUser, perUser(30, 10*time.Minute))
	// Likes are unlimited by product design; this ceiling only stops bots.
	matchingfeature.RegisterRoutes(r, matchingfeature.NewHandler(matchingService, urls), requireUser, perUser(120, time.Minute))
	chatfeature.RegisterRoutes(r, chatfeature.NewHandler(chatService, urls, profilesService), requireUser, perUser(60, time.Minute))
	notificationsfeature.RegisterRoutes(r, notificationsfeature.NewHandler(notificationsService), requireUser)
	safetyfeature.RegisterRoutes(r, safetyfeature.NewHandler(safetyService, urls), requireUser, perUser(20, time.Hour))

	return r, nil
}

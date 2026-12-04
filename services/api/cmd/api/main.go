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
	realtimefeature "example.com/api/internal/features/realtime"
	safetyfeature "example.com/api/internal/features/safety"
	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	platformhandlers "example.com/api/internal/platform/handlers"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/ratelimit"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

const maxJSONBodyBytes = 1 << 20

// Deps are the shared infrastructure objects wired into every feature.
type Deps struct {
	Pool       *pgxpool.Pool
	Config     config.Config
	Store      storage.Store
	Hub        *realtime.Hub
	Mailer     mailer.Mailer
	Limits     ratelimit.Policy
	BcryptCost int
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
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

	store, err := storage.NewLocalStore(cfg.StorageDir)
	if err != nil {
		log.Fatal(err)
	}
	if cfg.IsProduction() && !cfg.SMTP.Enabled() {
		log.Printf(`{"event":"config_warning","message":"SMTP is not configured: password recovery e-mails cannot be delivered"}`)
	}

	router, err := setupRouter(Deps{
		Pool:   pool,
		Config: cfg,
		Store:  store,
		Hub:    realtime.NewHub(),
		Mailer: mailer.New(cfg),
	})
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("api listening on %s (env=%s)", server.Addr, cfg.Env)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

func setupRouter(d Deps) (*gin.Engine, error) {
	r := gin.New()
	// Only trust X-Forwarded-For from configured proxies so rate limits cannot
	// be bypassed by spoofing the header.
	if err := r.SetTrustedProxies(d.Config.TrustedProxies); err != nil {
		return nil, err
	}
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(d.Config.AllowedOrigins))
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.MaxBodyBytes(maxJSONBodyBytes, d.Config.MaxUploadBytes))
	r.Use(middleware.NoStore())

	jwtSecret := []byte(d.Config.JWTSecret)
	signer := storage.NewSigner(jwtSecret)

	notificationsService := notificationsfeature.NewService(notificationsfeature.NewPGRepository(d.Pool), d.Hub)
	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(d.Pool), signer)

	var perAccount *ratelimit.Limiter
	if !d.Limits.Disabled {
		// 10 credential attempts per e-mail per 15 minutes, whatever the IP.
		perAccount = ratelimit.New(10, 15*time.Minute)
	}
	authService := authfeature.NewService(authfeature.Dependencies{
		Repo:       authfeature.NewPGRepository(d.Pool),
		JWTSecret:  jwtSecret,
		Mailer:     d.Mailer,
		Store:      d.Store,
		Publisher:  d.Hub,
		Disconnect: d.Hub,
		BcryptCost: d.BcryptCost,
		PerAccount: perAccount,
	})
	requireUser := middleware.RequireUser(jwtSecret, authService)

	r.GET("/health", platformhandlers.NewHealthHandler(d.Pool))

	authfeature.RegisterRoutes(r, authfeature.NewHandler(authService), requireUser, d.Limits)
	profilesfeature.RegisterRoutes(r, profilesfeature.NewHandler(profilesService), requireUser, d.Limits)
	photosfeature.RegisterRoutes(r, photosfeature.NewHandler(
		photosfeature.NewService(photosfeature.NewPGRepository(d.Pool), d.Store, signer, d.Config.MaxUploadBytes),
	), requireUser, d.Limits)
	matchingfeature.RegisterRoutes(r, matchingfeature.NewHandler(
		matchingfeature.NewService(matchingfeature.NewPGRepository(d.Pool), profilesService, notificationsService, d.Hub, matchingfeature.ScoreRanker{}),
	), requireUser, d.Limits)
	chatfeature.RegisterRoutes(r, chatfeature.NewHandler(
		chatfeature.NewService(chatfeature.NewPGRepository(d.Pool), signer, d.Hub),
	), requireUser, d.Limits)
	safetyfeature.RegisterRoutes(r, safetyfeature.NewHandler(
		safetyfeature.NewService(safetyfeature.NewPGRepository(d.Pool), signer, d.Hub),
	), requireUser, d.Limits)
	notificationsfeature.RegisterRoutes(r, notificationsfeature.NewHandler(notificationsService), requireUser)
	realtimefeature.RegisterRoutes(r, realtimefeature.NewHandler(
		realtimefeature.NewService(d.Hub, jwtSecret, authService),
	), d.Limits)

	return r, nil
}

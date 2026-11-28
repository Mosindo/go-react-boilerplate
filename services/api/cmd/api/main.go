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
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// deps are the process-wide singletons wired into the router.
type deps struct {
	pool           *pgxpool.Pool
	jwtSecret      []byte
	allowedOrigins []string
	trustedProxies []string
	storage        storage.Storage
	signer         *storage.Signer
	mailer         mailer.Mailer
	hub            *realtime.Hub
	background     func(func()) // nil: goroutines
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

	var mail mailer.Mailer
	switch {
	case cfg.SMTP.Enabled():
		mail = mailer.SMTP{Host: cfg.SMTP.Host, Port: cfg.SMTP.Port, Username: cfg.SMTP.Username, Password: cfg.SMTP.Password, From: cfg.SMTP.From}
	case cfg.IsProduction():
		log.Printf(`{"event":"config_warning","message":"SMTP is not configured: account recovery is disabled"}`)
		mail = mailer.Disabled{}
	default:
		mail = mailer.Console{}
	}

	router := newRouter(deps{
		pool:           pool,
		jwtSecret:      []byte(cfg.JWTSecret),
		allowedOrigins: cfg.AllowedOrigins,
		trustedProxies: cfg.TrustedProxies,
		storage:        store,
		signer:         storage.NewSigner([]byte(cfg.JWTSecret), 6*time.Hour),
		mailer:         mail,
		hub:            realtime.NewHub(),
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("api listening on %s (env=%s)", srv.Addr, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

func newRouter(d deps) *gin.Engine {
	r := gin.New()
	// Only the configured reverse proxies may set X-Forwarded-For; otherwise
	// clients could spoof their IP and bypass rate limits.
	if err := r.SetTrustedProxies(d.trustedProxies); err != nil {
		log.Fatal(err)
	}
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(d.allowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.BodyLimit(1<<20, map[string]int64{
		"POST /profile/me/photos":         photosfeature.MaxRequestBytes,
		"PUT /profile/me/photos/:photoId": photosfeature.MaxRequestBytes,
	}))

	notificationsService := notificationsfeature.NewService(notificationsfeature.NewPGRepository(d.pool), d.hub)

	authService := authfeature.NewService(authfeature.NewPGRepository(d.pool), d.jwtSecret, authfeature.Options{
		Mailer:       d.mailer,
		Media:        d.storage,
		Disconnector: d.hub,
		Background:   d.background,
	})
	requireUser := middleware.RequireUser(d.jwtSecret, authService)

	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(d.pool), d.signer)
	photosService := photosfeature.NewService(photosfeature.NewPGRepository(d.pool), d.storage, d.signer)
	matchingService := matchingfeature.NewService(matchingfeature.NewPGRepository(d.pool), matchingfeature.HeuristicRanker{}, d.signer, notificationsService, d.hub)
	chatService := chatfeature.NewService(chatfeature.NewPGRepository(d.pool), notificationsService, d.hub)
	safetyService := safetyfeature.NewService(safetyfeature.NewPGRepository(d.pool), d.signer, d.hub)

	r.GET("/health", platformhandlers.NewHealthHandler(d.pool))
	r.GET("/ws", realtime.Handler(d.hub, d.jwtSecret, authService))

	authfeature.RegisterRoutes(r, authfeature.NewHandler(authService), requireUser)
	profilesfeature.RegisterRoutes(r, profilesfeature.NewHandler(profilesService), requireUser)
	photosfeature.RegisterRoutes(r, photosfeature.NewHandler(photosService), requireUser)
	matchingfeature.RegisterRoutes(r, matchingfeature.NewHandler(matchingService), requireUser)
	chatfeature.RegisterRoutes(r, chatfeature.NewHandler(chatService), requireUser)
	safetyfeature.RegisterRoutes(r, safetyfeature.NewHandler(safetyService), requireUser)
	notificationsfeature.RegisterRoutes(r, notificationsfeature.NewHandler(notificationsService), requireUser)
	return r
}

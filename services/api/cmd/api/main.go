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
	discoveryfeature "example.com/api/internal/features/discovery"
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
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// app groups the long-lived dependencies shared by all features.
type app struct {
	cfg     config.Config
	dbPool  *pgxpool.Pool
	store   storage.Store
	mailer  mailer.Mailer
	hub     *realtime.Hub
	tickets *realtime.Tickets
	// bcryptCost overrides the default cost (tests only).
	bcryptCost int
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

	store, err := storage.NewLocalDisk(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}

	a := &app{
		cfg:     cfg,
		dbPool:  pool,
		store:   store,
		mailer:  mailer.New(cfg),
		hub:     realtime.NewHub(),
		tickets: realtime.NewTickets(30 * time.Second),
	}
	r, err := setupRouter(a)
	if err != nil {
		log.Fatal(err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	go func() {
		log.Printf("api listening on %s (env=%s)", srv.Addr, cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Print("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

func setupRouter(a *app) (*gin.Engine, error) {
	r := gin.New()
	// Only trust X-Forwarded-For from configured proxies, otherwise clients
	// could spoof their IP and bypass rate limiting.
	if err := r.SetTrustedProxies(a.cfg.TrustedProxies); err != nil {
		return nil, err
	}
	r.MaxMultipartMemory = 12 << 20
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(a.cfg.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())

	jwtSecret := []byte(a.cfg.JWTSecret)
	signer := media.NewSigner(jwtSecret)

	// Realtime + notifications are shared infrastructure for other features.
	notificationsService := notificationsfeature.NewService(notificationsfeature.NewPGRepository(a.dbPool), a.hub)

	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(a.dbPool), signer)
	photosService := photosfeature.NewService(photosfeature.NewPGRepository(a.dbPool), a.store, signer)

	authService := authfeature.NewService(authfeature.NewPGRepository(a.dbPool), jwtSecret, a.mailer, authfeature.AccountHooks{
		BeforeDelete:    photosService.PrepareAccountDeletion,
		SessionsRevoked: a.hub.Disconnect,
	})
	if a.bcryptCost > 0 {
		authService.SetBcryptCost(a.bcryptCost)
	}

	discoveryService := discoveryfeature.NewService(
		discoveryfeature.NewPGRepository(a.dbPool),
		profilesService,
		discoveryfeature.DefaultRanker{},
		notificationsService,
		a.hub,
		a.cfg.ShowDemoProfiles,
	)
	chatService := chatfeature.NewService(chatfeature.NewPGRepository(a.dbPool), profilesService, a.hub)
	safetyService := safetyfeature.NewService(safetyfeature.NewPGRepository(a.dbPool), a.hub)

	requireUser := middleware.RequireUser(jwtSecret, authService.SessionActive)

	r.GET("/health", platformhandlers.NewHealthHandler(a.dbPool))
	authfeature.RegisterRoutes(r, authfeature.NewHandler(authService), requireUser)
	profilesfeature.RegisterRoutes(r, profilesfeature.NewHandler(profilesService), requireUser)
	photosfeature.RegisterRoutes(r, photosfeature.NewHandler(photosService), requireUser)
	discoveryfeature.RegisterRoutes(r, discoveryfeature.NewHandler(discoveryService), requireUser)
	chatfeature.RegisterRoutes(r, chatfeature.NewHandler(chatService), requireUser)
	notificationsfeature.RegisterRoutes(r, notificationsfeature.NewHandler(notificationsService), requireUser)
	safetyfeature.RegisterRoutes(r, safetyfeature.NewHandler(safetyService), requireUser)
	realtime.NewHandler(a.hub, a.tickets, authService.SessionActive).RegisterRoutes(r, requireUser)

	return r, nil
}

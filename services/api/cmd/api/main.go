package main

import (
	"context"
	"errors"
	"log"
	"net/http"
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
	"example.com/api/internal/platform/ratelimit"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type app struct {
	cfg     config.Config
	dbPool  *pgxpool.Pool
	storage storage.Storage
	mailer  mailer.Mailer
	hub     *realtime.Hub
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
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

	a := &app{cfg: cfg, dbPool: pool, storage: store, mailer: newMailer(cfg), hub: realtime.NewHub()}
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
	}
	go func() {
		log.Printf("api listening on %s (env=%s)", srv.Addr, cfg.Env)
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

func newMailer(cfg config.Config) mailer.Mailer {
	if cfg.SMTP.Enabled() {
		return mailer.NewSMTP(mailer.SMTPConfig(cfg.SMTP))
	}
	if cfg.IsProduction() {
		log.Printf("warning: SMTP is not configured; account recovery emails will not be delivered")
		return mailer.NoopMailer{}
	}
	return mailer.LogMailer{}
}

func setupRouter(a *app) (*gin.Engine, error) {
	r := gin.New()
	// Only trust X-Forwarded-For from explicitly configured proxies, otherwise
	// clients could spoof their IP and bypass rate limits.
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

	secret := []byte(a.cfg.JWTSecret)
	signer := media.NewSigner(secret)

	notificationsService := notificationsfeature.NewService(notificationsfeature.NewPGRepository(a.dbPool), a.hub)
	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(a.dbPool), signer)
	photosService := photosfeature.NewService(photosfeature.NewPGRepository(a.dbPool), a.storage, signer)
	matchingService := matchingfeature.NewService(matchingfeature.NewPGRepository(a.dbPool), profilesService, notificationsService, a.hub)
	safetyService := safetyfeature.NewService(safetyfeature.NewPGRepository(a.dbPool), matchingService)
	chatService := chatfeature.NewService(chatfeature.NewPGRepository(a.dbPool), signer, a.hub)
	authRepo := authfeature.NewPGRepository(a.dbPool)
	authService := authfeature.NewService(authRepo, secret, authfeature.Options{
		Mailer:     a.mailer,
		Purger:     photosService,
		Terminator: a.hub,
	})

	requireUser := middleware.RequireUser(secret, authRepo.SessionActive)

	// Abuse protection. Limits are generous for humans: the product never
	// restricts likes or messages artificially, these only stop scripts.
	authLimit := ratelimit.Middleware(ratelimit.New(20, 10*time.Minute), ratelimit.ByIP)
	swipeLimit := ratelimit.Middleware(ratelimit.New(120, time.Minute), ratelimit.ByUser)
	messageLimit := ratelimit.Middleware(ratelimit.New(40, time.Minute), ratelimit.ByUser)
	uploadLimit := ratelimit.Middleware(ratelimit.New(30, time.Hour), ratelimit.ByUser)
	reportLimit := ratelimit.Middleware(ratelimit.New(20, time.Hour), ratelimit.ByUser)
	ticketLimit := ratelimit.Middleware(ratelimit.New(30, time.Minute), ratelimit.ByUser)

	r.GET("/health", platformhandlers.NewHealthHandler(a.dbPool))
	r.POST("/realtime/ticket", requireUser, ticketLimit, a.hub.TicketHandler)
	r.GET("/realtime", a.hub.ServeWS)

	authfeature.RegisterRoutes(r, authfeature.NewHandler(authService), requireUser, authLimit)
	profilesfeature.RegisterRoutes(r, profilesfeature.NewHandler(profilesService), requireUser)
	photosfeature.RegisterRoutes(r, photosfeature.NewHandler(photosService), requireUser, uploadLimit)
	matchingfeature.RegisterRoutes(r, matchingfeature.NewHandler(matchingService), requireUser, swipeLimit)
	safetyfeature.RegisterRoutes(r, safetyfeature.NewHandler(safetyService), requireUser, reportLimit)
	chatfeature.RegisterRoutes(r, chatfeature.NewHandler(chatService), requireUser, messageLimit)
	notificationsfeature.RegisterRoutes(r, notificationsfeature.NewHandler(notificationsService), requireUser)
	return r, nil
}

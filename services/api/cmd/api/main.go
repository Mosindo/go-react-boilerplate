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
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type app struct {
	dbPool         *pgxpool.Pool
	jwtSecret      []byte
	allowedOrigins []string
	trustedProxies []string
	storage        media.Storage
	mailer         mailer.Mailer
	hub            *realtime.Hub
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

	storage, err := media.NewLocalStorage(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}

	var mail mailer.Mailer = mailer.LogMailer{}
	if cfg.SMTP.Enabled() {
		mail = mailer.NewSMTPMailer(mailer.SMTPConfig(cfg.SMTP))
	} else {
		log.Printf(`{"event":"mailer_fallback","message":"SMTP not configured: recovery codes are written to the server log (development only)"}`)
	}

	a := &app{
		dbPool:         pool,
		jwtSecret:      []byte(cfg.JWTSecret),
		allowedOrigins: cfg.AllowedOrigins,
		trustedProxies: cfg.TrustedProxies,
		storage:        storage,
		mailer:         mail,
		hub:            realtime.NewHub(),
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           setupRouter(a),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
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
		log.Printf("graceful shutdown: %v", err)
	}
}

func setupRouter(a *app) *gin.Engine {
	r := gin.New()
	if err := r.SetTrustedProxies(a.trustedProxies); err != nil {
		log.Fatal(err)
	}
	r.MaxMultipartMemory = 12 << 20
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(a.allowedOrigins))
	r.Use(middleware.BodyLimit(64<<10, 12<<20))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())

	hub := a.hub
	if hub == nil {
		hub = realtime.NewHub()
	}
	signer := media.NewSigner(a.jwtSecret, 2*time.Hour)

	// Abuse protection. Limits are generous for real use (likes are never
	// artificially capped) but stop scripted abuse.
	authLimit := ratelimit.Middleware(ratelimit.New(10, time.Minute), ratelimit.ByIP)
	refreshLimit := ratelimit.Middleware(ratelimit.New(60, time.Minute), ratelimit.ByIP)
	swipeLimit := ratelimit.Middleware(ratelimit.New(120, time.Minute), ratelimit.ByUser)
	messageLimit := ratelimit.Middleware(ratelimit.New(60, time.Minute), ratelimit.ByUser)
	uploadLimit := ratelimit.Middleware(ratelimit.New(30, 10*time.Minute), ratelimit.ByUser)
	reportLimit := ratelimit.Middleware(ratelimit.New(10, time.Hour), ratelimit.ByUser)
	realtimeLimit := ratelimit.Middleware(ratelimit.New(30, time.Minute), ratelimit.ByIP)

	notificationsService := notificationsfeature.NewService(notificationsfeature.NewPGRepository(a.dbPool), hub)
	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(a.dbPool), signer)
	photosService := photosfeature.NewService(photosfeature.NewPGRepository(a.dbPool), a.storage, signer)
	matchingService := matchingfeature.NewService(
		matchingfeature.NewPGRepository(a.dbPool),
		profilesService,
		matchingfeature.HeuristicRanker{},
		notificationsService,
		hub,
	)
	chatService := chatfeature.NewService(chatfeature.NewPGRepository(a.dbPool), hub)
	safetyService := safetyfeature.NewService(safetyfeature.NewPGRepository(a.dbPool), hub)
	authService := authfeature.NewService(authfeature.NewPGRepository(a.dbPool), a.jwtSecret).
		WithMailer(a.mailer).
		WithAccountHooks(photosService, hub)

	requireUser := middleware.RequireUser(a.jwtSecret, authService)

	r.GET("/health", platformhandlers.NewHealthHandler(a.dbPool))
	authfeature.RegisterRoutes(r, authfeature.NewHandler(authService), requireUser, authLimit, refreshLimit)
	profilesfeature.RegisterRoutes(r, profilesfeature.NewHandler(profilesService), requireUser)
	photosfeature.RegisterRoutes(r, photosfeature.NewHandler(photosService), requireUser, uploadLimit)
	matchingfeature.RegisterRoutes(r, matchingfeature.NewHandler(matchingService), requireUser, swipeLimit)
	chatfeature.RegisterRoutes(r, chatfeature.NewHandler(chatService), requireUser, messageLimit)
	safetyfeature.RegisterRoutes(r, safetyfeature.NewHandler(safetyService), requireUser, reportLimit)
	notificationsfeature.RegisterRoutes(r, notificationsfeature.NewHandler(notificationsService), requireUser)
	realtime.RegisterRoutes(r, realtime.NewHandler(hub, realtime.NewTicketStore()), requireUser, realtimeLimit)
	return r
}

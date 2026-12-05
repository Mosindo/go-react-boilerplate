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
	matchingfeature "example.com/api/internal/features/matching"
	notificationsfeature "example.com/api/internal/features/notifications"
	photosfeature "example.com/api/internal/features/photos"
	profilesfeature "example.com/api/internal/features/profiles"
	realtimefeature "example.com/api/internal/features/realtime"
	safetyfeature "example.com/api/internal/features/safety"
	"example.com/api/internal/platform/config"
	"example.com/api/internal/platform/db"
	platformhandlers "example.com/api/internal/platform/handlers"
	"example.com/api/internal/platform/imaging"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// deps are the shared singletons injected into every feature.
type deps struct {
	cfg     config.Config
	pool    *pgxpool.Pool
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

	ctx := context.Background()
	pool, err := db.ConnectWithRetry(ctx, cfg.DatabaseURL, 30*time.Second, time.Second)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool); err != nil {
		log.Fatal(err)
	}

	store, err := storage.NewLocalStorage(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}

	var m mailer.Mailer = mailer.LogMailer{RevealContent: !cfg.IsProduction()}
	if cfg.SMTP.Enabled() {
		m = mailer.NewSMTPMailer(cfg.SMTP.Host, cfg.SMTP.Port, cfg.SMTP.Username, cfg.SMTP.Password, cfg.SMTP.From)
	} else if cfg.IsProduction() {
		log.Printf(`{"event":"config_warning","message":"SMTP_HOST is not set: password recovery e-mails will not be delivered"}`)
	}

	router, err := setupRouter(deps{cfg: cfg, pool: pool, storage: store, mailer: m, hub: realtime.NewHub()})
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("api listening on %s (env=%s)", server.Addr, cfg.AppEnv)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

func setupRouter(d deps) (*gin.Engine, error) {
	r := gin.New()
	if err := r.SetTrustedProxies(d.cfg.TrustedProxies); err != nil {
		return nil, err
	}
	r.MaxMultipartMemory = imaging.MaxUploadBytes + (1 << 20)
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(d.cfg.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())

	signer := storage.NewSigner([]byte(d.cfg.JWTSecret), 6*time.Hour)
	tickets := realtime.NewTicketStore(30 * time.Second)

	// Services
	authService := authfeature.NewService(authfeature.NewPGRepository(d.pool), []byte(d.cfg.JWTSecret), d.mailer, d.storage, d.hub)
	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(d.pool), signer)
	photosService := photosfeature.NewService(photosfeature.NewPGRepository(d.pool), d.storage, signer)
	notificationsService := notificationsfeature.NewService(notificationsfeature.NewPGRepository(d.pool), d.hub)
	discoveryService := discoveryfeature.NewService(discoveryfeature.NewPGRepository(d.pool), profilesService)
	matchingService := matchingfeature.NewService(matchingfeature.NewPGRepository(d.pool), profilesService, notificationsService, d.hub)
	chatService := chatfeature.NewService(chatfeature.NewPGRepository(d.pool), profilesService, notificationsService, d.hub)
	safetyService := safetyfeature.NewService(safetyfeature.NewPGRepository(d.pool), profilesService, d.hub)
	realtimeService := realtimefeature.NewService(authService, d.hub, tickets, d.cfg.AllowedOrigins)

	// Guards. Limits are generous: they stop abuse and scripts, they never
	// ration normal usage (no artificial like limits).
	requireUser := middleware.RequireUser([]byte(d.cfg.JWTSecret), authService)
	perIP := func(limit int, window time.Duration) gin.HandlerFunc {
		return middleware.RateLimit(middleware.NewRateLimiter(limit, window), middleware.KeyByIP)
	}
	perUser := func(limit int, window time.Duration) gin.HandlerFunc {
		return middleware.RateLimit(middleware.NewRateLimiter(limit, window), middleware.KeyByUser)
	}

	r.GET("/health", platformhandlers.NewHealthHandler(d.pool))
	authfeature.RegisterRoutes(r, authfeature.NewHandler(authService), authfeature.RouteGuards{
		RequireUser:     requireUser,
		CredentialLimit: perIP(20, time.Minute),
		RecoveryLimit:   perIP(5, 15*time.Minute),
	})
	profilesfeature.RegisterRoutes(r, profilesfeature.NewHandler(profilesService), requireUser, perUser(20, time.Hour))
	photosfeature.RegisterRoutes(r, photosfeature.NewHandler(photosService), requireUser, perUser(30, time.Minute))
	discoveryfeature.RegisterRoutes(r, discoveryfeature.NewHandler(discoveryService), requireUser)
	matchingfeature.RegisterRoutes(r, matchingfeature.NewHandler(matchingService), requireUser, perUser(120, time.Minute))
	chatfeature.RegisterRoutes(r, chatfeature.NewHandler(chatService), requireUser, perUser(60, time.Minute))
	safetyfeature.RegisterRoutes(r, safetyfeature.NewHandler(safetyService), requireUser, perUser(20, time.Hour))
	notificationsfeature.RegisterRoutes(r, notificationsfeature.NewHandler(notificationsService), requireUser)
	realtimefeature.RegisterRoutes(r, realtimefeature.NewHandler(realtimeService), requireUser)

	return r, nil
}

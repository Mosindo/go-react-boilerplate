package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"example.com/api/internal/features/auth"
	"example.com/api/internal/features/chat"
	"example.com/api/internal/features/discovery"
	"example.com/api/internal/features/matching"
	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/photos"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/features/safety"
	"example.com/api/internal/platform/authn"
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

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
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

	store, err := storage.NewLocalStorage(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}

	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	router, err := newRouter(cfg, pool, store, buildMailer(cfg), realtime.NewHub())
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
		log.Printf("api listening on %s (env=%s)", server.Addr, cfg.AppEnv)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

func buildMailer(cfg config.Config) mailer.Mailer {
	switch {
	case cfg.SMTP.Enabled():
		return mailer.NewSMTPMailer(cfg.SMTP.Host, cfg.SMTP.Port, cfg.SMTP.Username, cfg.SMTP.Password, cfg.SMTP.From)
	case cfg.IsProduction():
		log.Printf("warning: SMTP_HOST is not set, password reset emails are disabled")
		return mailer.DisabledMailer{}
	default:
		return mailer.LogMailer{}
	}
}

// newRouter is the composition root: it wires repositories, services and handlers.
func newRouter(cfg config.Config, pool *pgxpool.Pool, store storage.Storage, mail mailer.Mailer, hub *realtime.Hub) (*gin.Engine, error) {
	r := gin.New()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, err
	}
	r.MaxMultipartMemory = 12 << 20
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(cfg.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.BodyLimit(1<<20, 12<<20))

	secret := []byte(cfg.JWTSecret)
	authenticator := authn.NewAuthenticator(secret, authn.NewPGSessionChecker(pool))
	signer := media.NewSigner(secret)
	requireUser := middleware.RequireUser(authenticator)

	// Abuse protection (per instance).
	credentialLimit := middleware.RateLimitByIP(middleware.NewRateLimiter(20, time.Minute), "credentials")
	recoveryLimit := middleware.RateLimitByIP(middleware.NewRateLimiter(5, 15*time.Minute), "recovery")
	swipeLimit := middleware.RateLimitByUser(middleware.NewRateLimiter(120, time.Minute), "swipes")
	messageLimit := middleware.RateLimitByUser(middleware.NewRateLimiter(40, time.Minute), "messages")
	uploadLimit := middleware.RateLimitByUser(middleware.NewRateLimiter(30, 10*time.Minute), "uploads")
	locationLimit := middleware.RateLimitByUser(middleware.NewRateLimiter(10, time.Hour), "location")
	reportLimit := middleware.RateLimitByUser(middleware.NewRateLimiter(10, time.Hour), "reports")

	notificationService := notifications.NewService(notifications.NewPGRepository(pool), hub)
	profileService := profiles.NewService(profiles.NewPGRepository(pool), signer)
	authService := auth.NewService(auth.NewPGRepository(pool), authenticator, mail, store, hub, secret)
	photoService := photos.NewService(photos.NewPGRepository(pool), store, signer, profileService)
	discoveryRepo := discovery.NewPGRepository(pool)
	discoveryService := discovery.NewService(discoveryRepo, profileService, discovery.DefaultRanker(), !cfg.IsProduction())
	matchingService := matching.NewService(matching.NewPGRepository(pool), profileService, notificationService, hub)
	chatService := chat.NewService(chat.NewPGRepository(pool), profileService, notificationService, hub, hub)
	safetyService := safety.NewService(safety.NewPGRepository(pool), hub)

	gateway := realtime.NewGateway(hub, authenticator, cfg.AllowedOrigins, func(ctx context.Context, userID string) {
		_ = discoveryRepo.TouchActivity(ctx, userID)
	})

	r.GET("/health", platformhandlers.NewHealthHandler(pool))
	r.GET("/ws", gateway.Handle)
	auth.RegisterRoutes(r, auth.NewHandler(authService), auth.RouteGuards{
		RequireUser:     requireUser,
		CredentialLimit: credentialLimit,
		RecoveryLimit:   recoveryLimit,
	})
	profiles.RegisterRoutes(r, profiles.NewHandler(profileService), requireUser, locationLimit)
	photos.RegisterRoutes(r, photos.NewHandler(photoService), requireUser, uploadLimit)
	discovery.RegisterRoutes(r, discovery.NewHandler(discoveryService), requireUser)
	matching.RegisterRoutes(r, matching.NewHandler(matchingService), requireUser, swipeLimit)
	chat.RegisterRoutes(r, chat.NewHandler(chatService), requireUser, messageLimit)
	safety.RegisterRoutes(r, safety.NewHandler(safetyService), requireUser, reportLimit)
	notifications.RegisterRoutes(r, notifications.NewHandler(notificationService), requireUser)
	return r, nil
}

package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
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
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RateLimits groups the abuse-protection budgets. They are generous enough
// never to limit normal use (likes are unlimited for humans) while stopping
// scripted abuse.
type RateLimits struct {
	Auth    *middleware.RateLimiter // per IP: register/login/refresh/recovery
	Decide  *middleware.RateLimiter // per user: like / pass
	Message *middleware.RateLimiter // per user: chat messages
	Report  *middleware.RateLimiter // per user: reports
	Upload  *middleware.RateLimiter // per user: photo uploads
}

func DefaultRateLimits() RateLimits {
	return RateLimits{
		Auth:    middleware.NewRateLimiter(20, time.Minute),
		Decide:  middleware.NewRateLimiter(120, time.Minute),
		Message: middleware.NewRateLimiter(60, time.Minute),
		Report:  middleware.NewRateLimiter(10, time.Hour),
		Upload:  middleware.NewRateLimiter(30, time.Hour),
	}
}

type app struct {
	dbPool         *pgxpool.Pool
	jwtSecret      []byte
	allowedOrigins []string
	trustedProxies []string
	store          storage.Storage
	mail           mailer.Mailer
	hub            *realtime.Hub
	limits         RateLimits
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if os.Getenv(gin.EnvGinMode) == "" {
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

	var mail mailer.Mailer = mailer.LogMailer{}
	if cfg.SMTP.Enabled() {
		mail = mailer.SMTPMailer{
			Host:     cfg.SMTP.Host,
			Port:     cfg.SMTP.Port,
			Username: cfg.SMTP.Username,
			Password: cfg.SMTP.Password,
			From:     cfg.SMTP.From,
		}
	} else {
		log.Printf(`{"event":"mailer_dev_mode","message":"SMTP not configured: recovery codes are written to the server log"}`)
	}

	a := &app{
		dbPool:         pool,
		jwtSecret:      []byte(cfg.JWTSecret),
		allowedOrigins: cfg.AllowedOrigins,
		trustedProxies: cfg.TrustedProxies,
		store:          store,
		mail:           mail,
		hub:            realtime.NewHub(),
		limits:         DefaultRateLimits(),
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           setupRouter(a),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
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

// bodyLimit allows larger bodies only for multipart photo uploads.
func bodyLimit() gin.HandlerFunc {
	jsonLimit := httpx.LimitBody(1 << 20)
	uploadLimit := httpx.LimitBody(photosfeature.MaxUploadBytes + 64<<10)
	return func(c *gin.Context) {
		if strings.HasPrefix(c.ContentType(), "multipart/") {
			uploadLimit(c)
			return
		}
		jsonLimit(c)
	}
}

func setupRouter(a *app) *gin.Engine {
	r := gin.New()
	if err := r.SetTrustedProxies(a.trustedProxies); err != nil {
		log.Fatalf("invalid TRUSTED_PROXIES: %v", err)
	}
	r.MaxMultipartMemory = 12 << 20
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(a.allowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())
	r.Use(bodyLimit())

	signer := media.NewSigner(a.jwtSecret, 6*time.Hour)

	notificationsService := notificationsfeature.NewService(notificationsfeature.NewPGRepository(a.dbPool), a.hub)
	photosService := photosfeature.NewService(photosfeature.NewPGRepository(a.dbPool), a.store, signer)
	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(a.dbPool), photosService)
	matchingService := matchingfeature.NewService(matchingfeature.NewPGRepository(a.dbPool), profilesService, notificationsService, a.hub)
	chatService := chatfeature.NewService(chatfeature.NewPGRepository(a.dbPool), a.hub)
	safetyService := safetyfeature.NewService(safetyfeature.NewPGRepository(a.dbPool), photosService, a.hub)
	authService := authfeature.NewService(authfeature.NewPGRepository(a.dbPool), a.jwtSecret).
		WithMailer(a.mail).
		WithAccountCleanup(photosService, a.hub)

	requireUser := middleware.RequireUser(a.jwtSecret, authService)
	perIP := middleware.KeyByIP
	perUser := middleware.KeyByUser

	r.GET("/health", platformhandlers.NewHealthHandler(a.dbPool))
	r.GET("/ws", realtime.Handler(a.hub, a.jwtSecret, authService))

	authfeature.RegisterRoutes(r, authfeature.NewHandler(authService), requireUser, middleware.RateLimit(a.limits.Auth, perIP))
	profilesfeature.RegisterRoutes(r, profilesfeature.NewHandler(profilesService), requireUser)
	photosfeature.RegisterRoutes(r, photosfeature.NewHandler(photosService), requireUser, middleware.RateLimit(a.limits.Upload, perUser))
	matchingfeature.RegisterRoutes(r, matchingfeature.NewHandler(matchingService), requireUser, middleware.RateLimit(a.limits.Decide, perUser))
	chatfeature.RegisterRoutes(r, chatfeature.NewHandler(chatService), requireUser, middleware.RateLimit(a.limits.Message, perUser))
	safetyfeature.RegisterRoutes(r, safetyfeature.NewHandler(safetyService), requireUser, middleware.RateLimit(a.limits.Report, perUser))
	notificationsfeature.RegisterRoutes(r, notificationsfeature.NewHandler(notificationsService), requireUser)

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, httpx.ErrorResponse{Error: "route not found", Code: "not_found"})
	})
	return r
}

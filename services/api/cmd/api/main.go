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
	discoveryfeature "example.com/api/internal/features/discovery"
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

// rateLimit is a token bucket configuration: requests per minute and burst.
type rateLimit struct{ perMinute, burst int }

// limits are abuse protections only: they are far above normal human usage
// and are not product limits (likes and messages are unlimited and free).
type limits struct {
	auth, upload, swipe, message, report rateLimit
}

func defaultLimits() limits {
	return limits{
		auth:    rateLimit{20, 10},
		upload:  rateLimit{30, 12},
		swipe:   rateLimit{120, 60},
		message: rateLimit{60, 30},
		report:  rateLimit{10, 5},
	}
}

// deps are the shared dependencies used to build the router.
type deps struct {
	cfg    config.Config
	pool   *pgxpool.Pool
	store  storage.Store
	broker *realtime.Broker
	mailer mailer.Mailer
	limits limits
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if !cfg.IsDevelopment() {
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

	store, err := storage.NewLocalStore(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}

	broker := realtime.NewBroker(pool)
	go broker.Run(ctx)

	router, err := setupRouter(deps{
		cfg:    cfg,
		pool:   pool,
		store:  store,
		broker: broker,
		mailer: mailer.New(mailer.SMTPConfig{Host: cfg.SMTPHost, Port: cfg.SMTPPort, Username: cfg.SMTPUsername, Password: cfg.SMTPPassword, From: cfg.SMTPFrom}),
		limits: defaultLimits(),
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
		MaxHeaderBytes:    1 << 20,
	}

	go func() {
		log.Printf("api listening on %s (env=%s)", server.Addr, cfg.Env)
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

func setupRouter(d deps) (*gin.Engine, error) {
	r := gin.New()
	if err := r.SetTrustedProxies(d.cfg.TrustedProxies); err != nil {
		return nil, err
	}
	r.MaxMultipartMemory = 10 << 20
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(d.cfg.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.LimitJSONBody(64 << 10))

	signer := photosfeature.NewSigner([]byte(d.cfg.JWTSecret))
	tickets := realtime.NewTickets([]byte(d.cfg.JWTSecret))

	authService := authfeature.NewService(authfeature.NewPGRepository(d.pool), authfeature.Options{
		JWTSecret:     []byte(d.cfg.JWTSecret),
		Mailer:        d.mailer,
		Store:         d.store,
		Publisher:     d.broker,
		Disconnector:  d.broker,
		ExposeDevCode: d.cfg.IsDevelopment(),
	})
	photoService := photosfeature.NewService(photosfeature.NewPGRepository(d.pool), d.store, signer)
	profileService := profilesfeature.NewService(profilesfeature.NewPGRepository(d.pool), photoService)
	chatService := chatfeature.NewService(chatfeature.NewPGRepository(d.pool), photoService, d.broker)
	discoveryService := discoveryfeature.NewService(discoveryfeature.NewPGRepository(d.pool), profileService, chatService, discoveryfeature.NewScoreRanker(), d.broker)
	safetyService := safetyfeature.NewService(safetyfeature.NewPGRepository(d.pool), d.broker)
	notificationsService := notificationsfeature.NewService(notificationsfeature.NewPGRepository(d.pool))

	requireUser := middleware.RequireUser([]byte(d.cfg.JWTSecret), authService)

	l := d.limits
	authLimiter := middleware.RateLimitByIP(middleware.NewRateLimiter(l.auth.perMinute, l.auth.burst))
	uploadLimiter := middleware.RateLimitByUser(middleware.NewRateLimiter(l.upload.perMinute, l.upload.burst))
	swipeLimiter := middleware.RateLimitByUser(middleware.NewRateLimiter(l.swipe.perMinute, l.swipe.burst))
	messageLimiter := middleware.RateLimitByUser(middleware.NewRateLimiter(l.message.perMinute, l.message.burst))
	reportLimiter := middleware.RateLimitByUser(middleware.NewRateLimiter(l.report.perMinute, l.report.burst))

	r.GET("/health", platformhandlers.NewHealthHandler(d.pool))
	authfeature.RegisterRoutes(r, authfeature.NewHandler(authService), requireUser, authLimiter)
	profilesfeature.RegisterRoutes(r, profilesfeature.NewHandler(profileService), requireUser)
	photosfeature.RegisterRoutes(r, photosfeature.NewHandler(photoService), requireUser, uploadLimiter)
	discoveryfeature.RegisterRoutes(r, discoveryfeature.NewHandler(discoveryService), requireUser, swipeLimiter)
	chatfeature.RegisterRoutes(r, chatfeature.NewHandler(chatService), requireUser, messageLimiter)
	safetyfeature.RegisterRoutes(r, safetyfeature.NewHandler(safetyService), requireUser, reportLimiter)
	notificationsfeature.RegisterRoutes(r, notificationsfeature.NewHandler(notificationsService), requireUser)
	realtime.RegisterRoutes(r, realtime.NewHandler(d.broker, tickets, authService), requireUser)

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "route not found", "code": "not_found"})
	})
	return r, nil
}

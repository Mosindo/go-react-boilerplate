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

	"example.com/api/internal/features/auth"
	"example.com/api/internal/features/chat"
	"example.com/api/internal/features/matching"
	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/photos"
	"example.com/api/internal/features/profiles"
	realtimefeature "example.com/api/internal/features/realtime"
	"example.com/api/internal/features/safety"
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

// deps groups the infrastructure the router is built from. Tests build it
// with their own pool, storage directory and mailer.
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

	store, err := storage.NewLocal(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}

	router, err := setupRouter(deps{cfg: cfg, pool: pool, storage: store, mailer: mailer.New(cfg), hub: realtime.NewHub()})
	if err != nil {
		log.Fatal(err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 16,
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
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

func setupRouter(d deps) (*gin.Engine, error) {
	r := gin.New()
	// Only trust X-Forwarded-For from configured proxies, otherwise the
	// per-IP rate limits could be bypassed by spoofing the header.
	if err := r.SetTrustedProxies(d.cfg.TrustedProxies); err != nil {
		return nil, err
	}
	r.MaxMultipartMemory = 1 << 20

	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(d.cfg.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.BodyLimit(1<<20, "/me/photos"))
	// Coarse per-IP ceiling (generous: mobile carriers share IPs behind NAT);
	// sensitive routes have their own tighter per-user or per-IP budgets.
	r.Use(ratelimit.Middleware(ratelimit.New(600, 50*time.Millisecond), "global", ratelimit.ByIP))

	jwtSecret := []byte(d.cfg.JWTSecret)
	signer := media.NewSigner(jwtSecret)
	tickets := realtime.NewTickets(30 * time.Second)

	// Services.
	authRepo := auth.NewPGRepository(d.pool)
	authService := auth.NewService(authRepo, jwtSecret, auth.Deps{Mailer: d.mailer, Storage: d.storage, Publisher: d.hub})
	notificationsService := notifications.NewService(notifications.NewPGRepository(d.pool), d.hub)
	profilesService := profiles.NewService(profiles.NewPGRepository(d.pool), signer)
	photosService := photos.NewService(photos.NewPGRepository(d.pool), d.storage, signer)
	matchingRepo := matching.NewPGRepository(d.pool)
	matchingService := matching.NewService(matchingRepo, profilesService, notificationsService, d.hub)
	chatService := chat.NewService(chat.NewPGRepository(d.pool), notificationsService, matchingRepo, d.hub)
	safetyService := safety.NewService(safety.NewPGRepository(d.pool), d.hub)

	// Guards.
	requireUser := middleware.RequireUser(jwtSecret, authService)
	limit := func(scope string, burst int, refill time.Duration, key ratelimit.KeyFunc) gin.HandlerFunc {
		return ratelimit.Middleware(ratelimit.New(burst, refill), scope, key)
	}

	r.GET("/health", platformhandlers.NewHealthHandler(d.pool))
	auth.RegisterRoutes(r, auth.NewHandler(authService), auth.RouteGuards{
		RequireUser:   requireUser,
		AuthLimit:     limit("auth", 10, 6*time.Second, ratelimit.ByIP),
		RecoveryLimit: limit("recovery", 5, time.Minute, ratelimit.ByIP),
	})
	profiles.RegisterRoutes(r, profiles.NewHandler(profilesService), requireUser,
		limit("profile-write", 30, 2*time.Second, ratelimit.ByUser),
		limit("location", 4, 30*time.Minute, ratelimit.ByUser))
	photos.RegisterRoutes(r, photos.NewHandler(photosService), requireUser,
		limit("photo-upload", 12, 5*time.Second, ratelimit.ByUser))
	matching.RegisterRoutes(r, matching.NewHandler(matchingService), requireUser,
		limit("swipe", 60, 500*time.Millisecond, ratelimit.ByUser))
	chat.RegisterRoutes(r, chat.NewHandler(chatService), requireUser,
		limit("message", 30, time.Second, ratelimit.ByUser))
	safety.RegisterRoutes(r, safety.NewHandler(safetyService), requireUser,
		limit("report", 5, 6*time.Minute, ratelimit.ByUser))
	notifications.RegisterRoutes(r, notifications.NewHandler(notificationsService), requireUser)
	realtimefeature.RegisterRoutes(r, realtimefeature.NewHandler(d.hub, tickets, authService, d.cfg.AllowedOrigins), requireUser)

	return r, nil
}

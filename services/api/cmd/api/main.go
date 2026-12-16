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
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/realtime"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// app holds the shared dependencies wired into every feature.
type app struct {
	cfg     config.Config
	pool    *pgxpool.Pool
	storage *media.Storage
	hub     *realtime.Hub
	broker  realtime.Publisher
	mailer  mailer.Mailer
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

	storage, err := media.NewStorage(cfg.UploadDir)
	if err != nil {
		log.Fatal(err)
	}

	hub := realtime.NewHub()
	broker := realtime.NewPGBroker(pool, hub)
	go broker.Run(ctx)

	a := &app{cfg: cfg, pool: pool, storage: storage, hub: hub, broker: broker, mailer: mailer.New(cfg)}
	router, err := setupRouter(a)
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

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

func setupRouter(a *app) (*gin.Engine, error) {
	r := gin.New()
	if err := r.SetTrustedProxies(a.cfg.TrustedProxies); err != nil {
		return nil, err
	}
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(a.cfg.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.BodyLimit(1<<20, "/profile/me/photos"))

	jwtSecret := []byte(a.cfg.JWTSecret)
	signer := media.NewSigner(jwtSecret)

	notificationsService := notificationsfeature.NewService(notificationsfeature.NewPGRepository(a.pool), a.broker)
	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(a.pool), signer)
	photosService := photosfeature.NewService(photosfeature.NewPGRepository(a.pool), a.storage, signer)
	matchingService := matchingfeature.NewService(matchingfeature.NewPGRepository(a.pool), notificationsService, a.broker, profilesService)
	chatService := chatfeature.NewService(chatfeature.NewPGRepository(a.pool), notificationsService, a.broker, profilesService)
	discoveryService := discoveryfeature.NewService(discoveryfeature.NewPGRepository(a.pool), profilesService)
	safetyService := safetyfeature.NewService(safetyfeature.NewPGRepository(a.pool), a.broker)
	realtimeService := realtimefeature.NewService(jwtSecret)
	authService := authfeature.NewService(
		authfeature.NewPGRepository(a.pool),
		jwtSecret,
		a.mailer,
		photosService,
		matchingService,
		disconnectHook{hub: a.hub},
	)

	requireUser := middleware.RequireUser(jwtSecret, authService)

	r.GET("/health", platformhandlers.NewHealthHandler(a.pool))
	authfeature.RegisterRoutes(r, authfeature.NewHandler(authService), requireUser)
	profilesfeature.RegisterRoutes(r, profilesfeature.NewHandler(profilesService), requireUser)
	photosfeature.RegisterRoutes(r, photosfeature.NewHandler(photosService, a.cfg.MaxUploadBytes), requireUser)
	discoveryfeature.RegisterRoutes(r, discoveryfeature.NewHandler(discoveryService), requireUser)
	matchingfeature.RegisterRoutes(r, matchingfeature.NewHandler(matchingService), requireUser)
	chatfeature.RegisterRoutes(r, chatfeature.NewHandler(chatService), requireUser)
	safetyfeature.RegisterRoutes(r, safetyfeature.NewHandler(safetyService), requireUser)
	notificationsfeature.RegisterRoutes(r, notificationsfeature.NewHandler(notificationsService), requireUser)
	realtimefeature.RegisterRoutes(r, realtimefeature.NewHandler(realtimeService, a.hub, authService, a.cfg.AllowedOrigins), requireUser)
	return r, nil
}

// disconnectHook closes the live sockets of a deleted account.
type disconnectHook struct {
	hub *realtime.Hub
}

func (h disconnectHook) PrepareAccountDeletion(_ context.Context, userID string) (func(), error) {
	return func() { h.hub.Disconnect(userID) }, nil
}

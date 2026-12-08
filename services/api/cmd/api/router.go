package main

import (
	"context"
	"time"

	authfeature "example.com/api/internal/features/auth"
	chatfeature "example.com/api/internal/features/chat"
	discoveryfeature "example.com/api/internal/features/discovery"
	notificationsfeature "example.com/api/internal/features/notifications"
	photosfeature "example.com/api/internal/features/photos"
	profilesfeature "example.com/api/internal/features/profiles"
	realtimefeature "example.com/api/internal/features/realtime"
	safetyfeature "example.com/api/internal/features/safety"
	platformhandlers "example.com/api/internal/platform/handlers"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type appDeps struct {
	pool           *pgxpool.Pool
	jwtSecret      []byte
	store          storage.Storage
	mailer         mailer.Mailer
	allowedOrigins []string
	trustedProxies []string
	// hub is optional; tests inject one to observe realtime events.
	hub *realtime.Hub
	// limitScale multiplies every rate limit (1 in production; tests raise it).
	limitScale float64
}

// accountCleaner glues the photo store and the realtime hub for account deletion.
type accountCleaner struct {
	photos *photosfeature.Service
	hub    *realtime.Hub
}

func (a accountCleaner) CollectUserMedia(ctx context.Context, userID string) ([]string, error) {
	return a.photos.CollectUserMedia(ctx, userID)
}

func (a accountCleaner) PurgeMedia(ctx context.Context, keys []string) {
	a.photos.PurgeMedia(ctx, keys)
}

func (a accountCleaner) DisconnectUser(userID string) {
	a.hub.DisconnectUser(userID)
}

func newRouter(d appDeps) (*gin.Engine, error) {
	r := gin.New()
	if err := r.SetTrustedProxies(d.trustedProxies); err != nil {
		return nil, err
	}
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(d.allowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.BodyLimit(1 << 20))

	// Abuse protection (per instance, see middleware.Limiter).
	scale := d.limitScale
	if scale <= 0 {
		scale = 1
	}
	limiter := func(perMinute float64, burst int) *middleware.Limiter {
		return middleware.NewLimiter(perMinute*scale, int(float64(burst)*scale))
	}
	r.Use(middleware.RateLimit(limiter(600, 200), "global", middleware.KeyByIP))
	credentials := middleware.RateLimit(limiter(10, 10), "credentials", middleware.KeyByIP)
	swipeLimit := middleware.RateLimit(limiter(120, 60), "swipe", middleware.KeyByUser)
	messageLimit := middleware.RateLimit(limiter(60, 20), "message", middleware.KeyByUser)
	uploadLimit := middleware.RateLimit(limiter(20, 10), "upload", middleware.KeyByUser)
	reportLimit := middleware.RateLimit(limiter(0.2, 5), "report", middleware.KeyByUser)

	hub := d.hub
	if hub == nil {
		hub = realtime.NewHub()
	}
	signer := storage.NewURLSigner(d.jwtSecret, time.Hour)

	notificationsService := notificationsfeature.NewService(notificationsfeature.NewPGRepository(d.pool), hub)
	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(d.pool), signer)
	photosService := photosfeature.NewService(photosfeature.NewPGRepository(d.pool), d.store, signer)
	authService := authfeature.NewService(authfeature.NewPGRepository(d.pool), d.jwtSecret, d.mailer, accountCleaner{photos: photosService, hub: hub})
	discoveryService := discoveryfeature.NewService(discoveryfeature.NewPGRepository(d.pool), profilesService, notificationsService, hub)
	chatService := chatfeature.NewService(chatfeature.NewPGRepository(d.pool), profilesService, notificationsService, hub)
	safetyService := safetyfeature.NewService(safetyfeature.NewPGRepository(d.pool), profilesService, hub)
	realtimeService := realtimefeature.NewService(hub, realtime.NewTickets(30*time.Second))

	requireUser := middleware.RequireUser(d.jwtSecret, authService)

	r.GET("/health", platformhandlers.NewHealthHandler(d.pool))
	authfeature.RegisterRoutes(r, authfeature.NewHandler(authService), authfeature.RouteGuards{RequireUser: requireUser, Credentials: credentials})
	profilesfeature.RegisterRoutes(r, profilesfeature.NewHandler(profilesService), requireUser)
	photosfeature.RegisterRoutes(r, photosfeature.NewHandler(photosService), requireUser, uploadLimit)
	discoveryfeature.RegisterRoutes(r, discoveryfeature.NewHandler(discoveryService), requireUser, swipeLimit)
	chatfeature.RegisterRoutes(r, chatfeature.NewHandler(chatService), requireUser, messageLimit)
	safetyfeature.RegisterRoutes(r, safetyfeature.NewHandler(safetyService), requireUser, reportLimit)
	notificationsfeature.RegisterRoutes(r, notificationsfeature.NewHandler(notificationsService), requireUser)
	realtimefeature.RegisterRoutes(r, realtimefeature.NewHandler(realtimeService), requireUser)
	return r, nil
}

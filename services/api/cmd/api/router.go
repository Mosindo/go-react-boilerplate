package main

import (
	"time"

	authfeature "example.com/api/internal/features/auth"
	chatfeature "example.com/api/internal/features/chat"
	discoveryfeature "example.com/api/internal/features/discovery"
	matchesfeature "example.com/api/internal/features/matches"
	moderationfeature "example.com/api/internal/features/moderation"
	notificationsfeature "example.com/api/internal/features/notifications"
	photosfeature "example.com/api/internal/features/photos"
	profilesfeature "example.com/api/internal/features/profiles"
	realtimefeature "example.com/api/internal/features/realtime"
	"example.com/api/internal/platform/config"
	platformhandlers "example.com/api/internal/platform/handlers"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/ratelimit"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type deps struct {
	cfg    config.Config
	pool   *pgxpool.Pool
	store  storage.Store
	mailer mailer.Mailer
	hub    *realtime.Hub
	// disableRateLimits is only used by integration tests that replay many
	// requests from the same client.
	disableRateLimits bool
}

// setupRouter is the composition root: it builds every feature and wires
// dependencies explicitly (no globals, no reflection).
func setupRouter(d deps) (*gin.Engine, error) {
	if d.cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	// Never trust X-Forwarded-For unless the proxy is explicitly configured,
	// otherwise clients could spoof their IP and bypass rate limits.
	if err := r.SetTrustedProxies(d.cfg.TrustedProxies); err != nil {
		return nil, err
	}
	r.MaxMultipartMemory = photosfeature.MultipartMemory
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(d.cfg.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())

	limit := func(perMinute, burst int, key ratelimit.KeyFunc) gin.HandlerFunc {
		if d.disableRateLimits {
			return func(c *gin.Context) { c.Next() }
		}
		return ratelimit.Middleware(ratelimit.New(perMinute, burst), key)
	}
	r.Use(limit(600, 200, ratelimit.ByIP))

	jwtSecret := []byte(d.cfg.JWTSecret)
	signer := storage.NewSigner([]byte(d.cfg.MediaSecret), time.Hour)

	notificationsService := notificationsfeature.NewService(notificationsfeature.NewPGRepository(d.pool), d.hub)
	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(d.pool), signer)
	photosService := photosfeature.NewService(photosfeature.NewPGRepository(d.pool), d.store, signer)
	authService := authfeature.NewService(authfeature.NewPGRepository(d.pool), jwtSecret, d.mailer, photosService, d.hub)
	matchesService := matchesfeature.NewService(matchesfeature.NewPGRepository(d.pool), profilesService, notificationsService, d.hub)
	chatService := chatfeature.NewService(chatfeature.NewPGRepository(d.pool), profilesService, notificationsService, d.hub)
	moderationService := moderationfeature.NewService(moderationfeature.NewPGRepository(d.pool), profilesService, notificationsService, d.hub)
	discoveryService := discoveryfeature.NewService(discoveryfeature.NewPGRepository(d.pool), discoveryfeature.HeuristicRanker{}, profilesService)

	requireUser := middleware.RequireUser(jwtSecret, authService)

	r.GET("/health", platformhandlers.NewHealthHandler(d.pool))
	authfeature.RegisterRoutes(r, authfeature.NewHandler(authService), requireUser, limit(10, 10, ratelimit.ByIP))
	profilesfeature.RegisterRoutes(r, profilesfeature.NewHandler(profilesService), requireUser)
	photosfeature.RegisterRoutes(r, photosfeature.NewHandler(photosService), requireUser, limit(20, 10, ratelimit.ByUser))
	discoveryfeature.RegisterRoutes(r, discoveryfeature.NewHandler(discoveryService), requireUser)
	// Swipes are not capped for normal use (the app is free and unlimited);
	// this only stops scripted abuse.
	matchesfeature.RegisterRoutes(r, matchesfeature.NewHandler(matchesService), requireUser, limit(120, 60, ratelimit.ByUser))
	chatfeature.RegisterRoutes(r, chatfeature.NewHandler(chatService), requireUser, limit(40, 20, ratelimit.ByUser))
	moderationfeature.RegisterRoutes(r, moderationfeature.NewHandler(moderationService), requireUser, limit(2, 5, ratelimit.ByUser))
	notificationsfeature.RegisterRoutes(r, notificationsfeature.NewHandler(notificationsService), requireUser)
	realtimefeature.RegisterRoutes(r, realtimefeature.NewHandler(d.hub), requireUser)
	return r, nil
}

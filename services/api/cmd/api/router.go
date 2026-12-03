package main

import (
	"time"

	"example.com/api/internal/features/auth"
	"example.com/api/internal/features/discovery"
	"example.com/api/internal/features/matches"
	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/photos"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/features/safety"
	"example.com/api/internal/platform/authn"
	platformhandlers "example.com/api/internal/platform/handlers"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type deps struct {
	pool           *pgxpool.Pool
	jwtSecret      []byte
	store          storage.Store
	mailer         mailer.Mailer
	hub            *realtime.Hub
	allowedOrigins []string
	trustedProxies []string
	// bcryptCost overrides the password hashing cost (tests only).
	bcryptCost int
	// limitScale multiplies every rate limit budget (tests only, 0 = 1).
	limitScale int
}

// limiter builds a rate-limit middleware with its own budget.

func newRouter(d deps) (*gin.Engine, error) {
	scale := d.limitScale
	if scale <= 0 {
		scale = 1
	}
	limiter := func(limit int, window time.Duration, key middleware.KeyFunc) gin.HandlerFunc {
		return middleware.RateLimit(middleware.NewRateLimiter(limit*scale, window), key)
	}

	r := gin.New()
	// Only trust X-Forwarded-For from explicitly configured proxies, so that
	// rate limiting by IP cannot be bypassed with a spoofed header.
	if err := r.SetTrustedProxies(d.trustedProxies); err != nil {
		return nil, err
	}
	r.MaxMultipartMemory = 12 << 20
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(d.allowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())

	verifier := authn.NewVerifier(d.jwtSecret, authn.NewPGSessionChecker(d.pool))
	requireUser := middleware.RequireUser(verifier)
	signer := storage.NewURLSigner(d.jwtSecret)

	notificationsService := notifications.NewService(notifications.NewPGRepository(d.pool), d.hub)
	profilesService := profiles.NewService(profiles.NewPGRepository(d.pool), signer)
	authService := auth.NewService(auth.NewPGRepository(d.pool), d.jwtSecret, d.mailer, d.store, d.hub)
	if d.bcryptCost > 0 {
		authService.WithBcryptCost(d.bcryptCost)
	}

	r.GET("/health", platformhandlers.NewHealthHandler(d.pool))
	r.GET("/ws", realtime.Handler(d.hub, verifier))

	auth.RegisterRoutes(r, auth.NewHandler(authService), requireUser,
		limiter(20, time.Minute, middleware.ByIP),
		limiter(5, 15*time.Minute, middleware.ByIP),
	)
	profiles.RegisterRoutes(r, profiles.NewHandler(profilesService), requireUser, limiter(20, time.Hour, middleware.ByUser))
	photos.RegisterRoutes(r,
		photos.NewHandler(photos.NewService(photos.NewPGRepository(d.pool), d.store, signer, profilesService)),
		requireUser,
		limiter(30, time.Hour, middleware.ByUser),
	)
	discovery.RegisterRoutes(r,
		discovery.NewHandler(discovery.NewService(discovery.NewPGRepository(d.pool), profilesService, notificationsService, d.hub)),
		requireUser,
		limiter(200, time.Minute, middleware.ByUser),
	)
	matches.RegisterRoutes(r,
		matches.NewHandler(matches.NewService(matches.NewPGRepository(d.pool), profilesService, d.hub)),
		requireUser,
		limiter(60, time.Minute, middleware.ByUser),
	)
	safety.RegisterRoutes(r,
		safety.NewHandler(safety.NewService(safety.NewPGRepository(d.pool), profilesService, d.hub)),
		requireUser,
		limiter(20, time.Hour, middleware.ByUser),
	)
	notifications.RegisterRoutes(r, notifications.NewHandler(notificationsService), requireUser)

	return r, nil
}

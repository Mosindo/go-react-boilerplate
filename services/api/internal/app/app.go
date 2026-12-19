// Package app is the composition root: it wires platform services and
// features into a single Gin engine.
package app

import (
	"net/http"
	"strings"
	"time"

	"example.com/api/internal/features/auth"
	"example.com/api/internal/features/discovery"
	"example.com/api/internal/features/matches"
	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/photos"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/features/safety"
	platformhandlers "example.com/api/internal/platform/handlers"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Options struct {
	Pool             *pgxpool.Pool
	JWTSecret        []byte
	AllowedOrigins   []string
	TrustedProxies   []string
	ShowDemoProfiles bool
	Storage          storage.Storage
	Mailer           mailer.Mailer
	Hub              *realtime.Hub
	// RateLimitScale multiplies every rate limit (tests use a large value).
	RateLimitScale int
}

const maxJSONBody = 1 << 20

func New(opts Options) (*gin.Engine, error) {
	scale := opts.RateLimitScale
	if scale <= 0 {
		scale = 1
	}

	r := gin.New()
	if len(opts.TrustedProxies) == 0 {
		if err := r.SetTrustedProxies(nil); err != nil {
			return nil, err
		}
	} else if err := r.SetTrustedProxies(opts.TrustedProxies); err != nil {
		return nil, err
	}
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(opts.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())
	r.Use(limitJSONBody())

	signer := media.NewSigner(opts.JWTSecret)
	pool := opts.Pool

	authService := auth.NewService(auth.NewPGRepository(pool), opts.JWTSecret, opts.Mailer, opts.Storage, opts.Hub)
	requireUser := middleware.RequireUser(opts.JWTSecret, authService)

	profilesService := profiles.NewService(profiles.NewPGRepository(pool), signer)
	photosService := photos.NewService(photos.NewPGRepository(pool), opts.Storage, signer)
	notificationsService := notifications.NewService(notifications.NewPGRepository(pool), opts.Hub)
	discoveryService := discovery.NewService(discovery.NewPGRepository(pool), profilesService, notificationsService, opts.Hub, opts.ShowDemoProfiles)
	matchesService := matches.NewService(matches.NewPGRepository(pool), profilesService, notificationsService, opts.Hub, signer)
	safetyService := safety.NewService(safety.NewPGRepository(pool), opts.Hub)

	limit := func(n int, window time.Duration) *middleware.RateLimiter {
		return middleware.NewRateLimiter(n*scale, window)
	}
	credentials := limit(10, time.Minute)
	recovery := limit(5, 15*time.Minute)
	swipes := limit(120, time.Minute)
	messages := limit(60, time.Minute)
	uploads := limit(30, time.Hour)
	reports := limit(20, time.Hour)

	r.GET("/health", platformhandlers.NewHealthHandler(pool))
	auth.RegisterRoutes(r, auth.NewHandler(authService), requireUser, auth.Limits{
		Credentials: credentials.ByIP("credentials"),
		Recovery:    recovery.ByIP("recovery"),
	})
	profiles.RegisterRoutes(r, profiles.NewHandler(profilesService), requireUser)
	photos.RegisterRoutes(r, photos.NewHandler(photosService), requireUser, uploads.ByUser("uploads"))
	discovery.RegisterRoutes(r, discovery.NewHandler(discoveryService), requireUser, swipes.ByUser("swipes"))
	matches.RegisterRoutes(r, matches.NewHandler(matchesService), requireUser, messages.ByUser("messages"))
	safety.RegisterRoutes(r, safety.NewHandler(safetyService), requireUser, reports.ByUser("reports"))
	notifications.RegisterRoutes(r, notifications.NewHandler(notificationsService), requireUser)
	realtime.RegisterRoutes(r, realtime.NewHandler(opts.Hub, opts.JWTSecret, authService, opts.AllowedOrigins), requireUser)

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found", "code": "not_found"})
	})
	return r, nil
}

// limitJSONBody caps non-multipart bodies; photo uploads apply their own cap.
func limitJSONBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil && !strings.HasPrefix(c.ContentType(), "multipart/") {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBody)
		}
		c.Next()
	}
}

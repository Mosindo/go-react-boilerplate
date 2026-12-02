// Package app is the composition root: it wires platform services and feature modules
// into a single Gin engine.
package app

import (
	"net/http"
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
	platformhandlers "example.com/api/internal/platform/handlers"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RateLimits groups the abuse-protection budgets. They are generous on purpose: Lueur never
// limits likes or messages for product reasons, only to stop scripts and brute force.
type RateLimits struct {
	Auth     middleware.RateLimit // per IP: login, register, password reset, account deletion
	Swipes   middleware.RateLimit // per user
	Messages middleware.RateLimit // per user
	Uploads  middleware.RateLimit // per user
	Reports  middleware.RateLimit // per user
	Location middleware.RateLimit // per user: location & preference changes (limits location probing)
	Feed     middleware.RateLimit // per user: discovery requests
	Tickets  middleware.RateLimit // per user: realtime connection tickets
}

func DefaultRateLimits() RateLimits {
	return RateLimits{
		Auth:     middleware.RateLimit{Requests: 20, Window: 15 * time.Minute},
		Swipes:   middleware.RateLimit{Requests: 120, Window: time.Minute},
		Messages: middleware.RateLimit{Requests: 60, Window: time.Minute},
		Uploads:  middleware.RateLimit{Requests: 30, Window: time.Hour},
		Reports:  middleware.RateLimit{Requests: 20, Window: time.Hour},
		Location: middleware.RateLimit{Requests: 20, Window: time.Hour},
		Feed:     middleware.RateLimit{Requests: 60, Window: time.Minute},
		Tickets:  middleware.RateLimit{Requests: 30, Window: time.Minute},
	}
}

type Options struct {
	DB             *pgxpool.Pool
	JWTSecret      []byte
	Store          storage.Store
	Mailer         mailer.Mailer
	Hub            *realtime.Hub
	AllowedOrigins []string
	TrustedProxies []string
	IncludeDemo    bool
	RateLimits     RateLimits
	// SessionCacheTTL bounds how long a revoked session may still be accepted (0 = check
	// the database on every request).
	SessionCacheTTL time.Duration
}

func NewRouter(opts Options) (*gin.Engine, error) {
	r := gin.New()
	if err := r.SetTrustedProxies(opts.TrustedProxies); err != nil {
		return nil, err
	}
	r.MaxMultipartMemory = 12 << 20
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(opts.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())

	hub := opts.Hub
	if hub == nil {
		hub = realtime.NewHub()
	}
	signer := media.NewSigner(opts.JWTSecret)
	authRepo := authfeature.NewPGRepository(opts.DB)
	requireUser := middleware.RequireUser(opts.JWTSecret, middleware.NewSessionCache(authRepo.SessionActive, opts.SessionCacheTTL))
	limit := func(name string, l middleware.RateLimit) gin.HandlerFunc {
		return middleware.NewRateLimiter(name, l).Middleware()
	}

	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(opts.DB), signer)

	r.GET("/health", platformhandlers.NewHealthHandler(opts.DB))
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Ressource introuvable.", "code": "not_found"})
	})

	authfeature.RegisterRoutes(r,
		authfeature.NewHandler(authfeature.NewService(authRepo, opts.JWTSecret, opts.Mailer, opts.Store, hub)),
		requireUser, limit("auth", opts.RateLimits.Auth))
	profilesfeature.RegisterRoutes(r, profilesfeature.NewHandler(profilesService), requireUser, limit("location", opts.RateLimits.Location))
	photosfeature.RegisterRoutes(r,
		photosfeature.NewHandler(photosfeature.NewService(photosfeature.NewPGRepository(opts.DB), opts.Store, signer)),
		requireUser, limit("uploads", opts.RateLimits.Uploads))
	discoveryfeature.RegisterRoutes(r,
		discoveryfeature.NewHandler(discoveryfeature.NewService(discoveryfeature.NewPGRepository(opts.DB), profilesService, discoveryfeature.DefaultRanker{}, opts.IncludeDemo)),
		requireUser, limit("feed", opts.RateLimits.Feed))
	matchingfeature.RegisterRoutes(r,
		matchingfeature.NewHandler(matchingfeature.NewService(matchingfeature.NewPGRepository(opts.DB), profilesService, hub)),
		requireUser, limit("swipes", opts.RateLimits.Swipes))
	chatfeature.RegisterRoutes(r,
		chatfeature.NewHandler(chatfeature.NewService(chatfeature.NewPGRepository(opts.DB), profilesService, hub)),
		requireUser, limit("messages", opts.RateLimits.Messages))
	safetyfeature.RegisterRoutes(r,
		safetyfeature.NewHandler(safetyfeature.NewService(safetyfeature.NewPGRepository(opts.DB), hub)),
		requireUser, limit("reports", opts.RateLimits.Reports))
	notificationsfeature.RegisterRoutes(r,
		notificationsfeature.NewHandler(notificationsfeature.NewService(notificationsfeature.NewPGRepository(opts.DB))),
		requireUser)
	realtimefeature.RegisterRoutes(r, realtimefeature.NewHandler(realtimefeature.NewService(hub)), requireUser, limit("tickets", opts.RateLimits.Tickets))

	return r, nil
}

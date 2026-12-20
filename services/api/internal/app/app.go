// Package app assembles the HTTP application from its features. It is used by
// cmd/api and by integration tests so both exercise the exact same wiring.
package app

import (
	"time"

	"example.com/api/internal/features/auth"
	"example.com/api/internal/features/chat"
	"example.com/api/internal/features/discovery"
	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/photos"
	"example.com/api/internal/features/profiles"
	"example.com/api/internal/features/safety"
	platformhandlers "example.com/api/internal/platform/handlers"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/mailer"
	"example.com/api/internal/platform/media"
	"example.com/api/internal/platform/middleware"
	"example.com/api/internal/platform/ratelimit"
	"example.com/api/internal/platform/realtime"
	"example.com/api/internal/platform/storage"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Limits configures per-scope rate limits.
type Limits struct {
	Auth    int // per IP per minute
	Swipes  int // per user per minute
	Message int // per user per minute
	Uploads int // per user per minute
	Reports int // per user per hour
}

// DefaultLimits are the production limits documented in docs/API.md.
func DefaultLimits() Limits {
	return Limits{Auth: 20, Swipes: 120, Message: 60, Uploads: 20, Reports: 10}
}

// Deps are the application's external dependencies.
type Deps struct {
	DB             *pgxpool.Pool
	JWTSecret      []byte
	MediaSecret    []byte
	PublicBaseURL  string
	Store          storage.Store
	Mailer         mailer.Mailer
	Hub            *realtime.Hub
	AllowedOrigins []string
	TrustedProxies []string
	Limits         Limits
}

// NewRouter builds the gin engine with every route registered.
func NewRouter(d Deps) (*gin.Engine, error) {
	r := gin.New()
	if err := r.SetTrustedProxies(d.TrustedProxies); err != nil {
		return nil, err
	}
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(d.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())

	requireUser := middleware.RequireUser(d.JWTSecret)
	jsonLimit := httpx.LimitBody(64 << 10)
	resolver := media.Resolver{Signer: media.NewSigner(d.MediaSecret), PublicBaseURL: d.PublicBaseURL}

	limit := func(n int, period time.Duration, key ratelimit.KeyFunc) gin.HandlerFunc {
		return ratelimit.Middleware(ratelimit.New(n, period), key)
	}

	var publisher realtime.Publisher = realtime.Nop{}
	if d.Hub != nil {
		publisher = d.Hub
	}

	authService := auth.NewService(auth.NewPGRepository(d.DB), d.JWTSecret, d.Mailer, d.Store, publisher)
	profilesService := profiles.NewService(profiles.NewPGRepository(d.DB))
	photosService := photos.NewService(photos.NewPGRepository(d.DB), d.Store)
	chatService := chat.NewService(chat.NewPGRepository(d.DB), publisher)
	discoveryService := discovery.NewService(discovery.NewPGRepository(d.DB), chatService, publisher)
	safetyService := safety.NewService(safety.NewPGRepository(d.DB), publisher)
	notificationsService := notifications.NewService(notifications.NewPGRepository(d.DB))

	r.GET("/health", platformhandlers.NewHealthHandler(d.DB))
	if d.Hub != nil {
		r.GET("/ws", d.Hub.Handler)
	}

	// Photo uploads set their own, larger body limit.
	photos.RegisterRoutes(r, photos.NewHandler(photosService, resolver, d.Store), requireUser,
		limit(d.Limits.Uploads, time.Minute, ratelimit.ByUser))

	api := r.Group("", jsonLimit)
	auth.RegisterRoutes(api, auth.NewHandler(authService), requireUser, limit(d.Limits.Auth, time.Minute, ratelimit.ByIP))
	profiles.RegisterRoutes(api, profiles.NewHandler(profilesService, resolver), requireUser)
	discovery.RegisterRoutes(api, discovery.NewHandler(discoveryService, resolver), requireUser,
		limit(d.Limits.Swipes, time.Minute, ratelimit.ByUser))
	chat.RegisterRoutes(api, chat.NewHandler(chatService, resolver), requireUser,
		limit(d.Limits.Message, time.Minute, ratelimit.ByUser))
	safety.RegisterRoutes(api, safety.NewHandler(safetyService), requireUser,
		limit(d.Limits.Reports, time.Hour, ratelimit.ByUser))
	notifications.RegisterRoutes(api, notifications.NewHandler(notificationsService), requireUser)

	r.NoRoute(func(c *gin.Context) {
		httpx.Fail(c, 404, httpx.CodeNotFound, "Not found.")
	})
	return r, nil
}

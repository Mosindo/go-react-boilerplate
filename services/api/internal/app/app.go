// Package app is the composition root shared by the API server, the seed
// command and integration tests.
package app

import (
	"time"

	"example.com/api/internal/features/auth"
	"example.com/api/internal/features/chat"
	"example.com/api/internal/features/matching"
	"example.com/api/internal/features/moderation"
	"example.com/api/internal/features/notifications"
	"example.com/api/internal/features/photos"
	"example.com/api/internal/features/profiles"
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
	Pool           *pgxpool.Pool
	JWTSecret      []byte
	Storage        storage.Storage
	Mailer         mailer.Mailer
	AllowedOrigins []string
	// IncludeDemoProfiles shows seed profiles to members (never in production).
	IncludeDemoProfiles bool
	// DisableRateLimits is only meant for automated tests.
	DisableRateLimits bool
	// BcryptCost lowers hashing cost in tests (0 = default).
	BcryptCost int
}

type Services struct {
	Auth          *auth.Service
	Profiles      *profiles.Service
	Photos        *photos.Service
	Matching      *matching.Service
	Chat          *chat.Service
	Notifications *notifications.Service
	Moderation    *moderation.Service
	Hub           *realtime.Hub
}

func NewServices(opts Options) *Services {
	authRepo := auth.NewPGRepository(opts.Pool)
	validator := middleware.NewTokenValidator(opts.JWTSecret, authRepo)
	hub := realtime.NewHub(validator)
	signer := media.NewSigner(opts.JWTSecret)

	profileService := profiles.NewService(profiles.NewPGRepository(opts.Pool), signer, opts.IncludeDemoProfiles)
	notificationService := notifications.NewService(notifications.NewPGRepository(opts.Pool), hub)

	return &Services{
		Auth: auth.NewService(authRepo, opts.JWTSecret, auth.Options{
			Mailer:     opts.Mailer,
			Storage:    opts.Storage,
			Cleaner:    hub,
			BcryptCost: opts.BcryptCost,
		}),
		Profiles:      profileService,
		Photos:        photos.NewService(photos.NewPGRepository(opts.Pool), opts.Storage, signer),
		Matching:      matching.NewService(matching.NewPGRepository(opts.Pool), profileService, matching.DefaultRanker{}, notificationService, hub),
		Chat:          chat.NewService(chat.NewPGRepository(opts.Pool), profileService, hub),
		Notifications: notificationService,
		Moderation:    moderation.NewService(moderation.NewPGRepository(opts.Pool), hub),
		Hub:           hub,
	}
}

func NewRouter(opts Options, svc *Services) *gin.Engine {
	r := gin.New()
	r.MaxMultipartMemory = 12 << 20
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(opts.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())

	validator := middleware.NewTokenValidator(opts.JWTSecret, svc.Auth)
	requireUser := middleware.RequireUser(validator)

	limit := func(n int, window time.Duration, key func(*gin.Context) string) gin.HandlerFunc {
		if opts.DisableRateLimits {
			return middleware.RateLimit(nil, key)
		}
		return middleware.RateLimit(middleware.NewRateLimiter(n, window), key)
	}

	r.GET("/health", platformhandlers.NewHealthHandler(opts.Pool))
	r.GET("/ws", limit(30, time.Minute, middleware.KeyByIP), svc.Hub.Handler())

	auth.RegisterRoutes(r, auth.NewHandler(svc.Auth), requireUser, auth.Limits{
		Credentials: limit(20, 15*time.Minute, middleware.KeyByIP),
		Recovery:    limit(10, 15*time.Minute, middleware.KeyByIP),
		Sensitive:   limit(10, time.Hour, middleware.KeyByUser),
	})
	profiles.RegisterRoutes(r, profiles.NewHandler(svc.Profiles), requireUser)
	photos.RegisterRoutes(r, photos.NewHandler(svc.Photos), requireUser, limit(30, time.Hour, middleware.KeyByUser))
	// Anti-abuse ceilings, far above human use: likes are never limited by product rules.
	matching.RegisterRoutes(r, matching.NewHandler(svc.Matching), requireUser, limit(120, time.Minute, middleware.KeyByUser))
	chat.RegisterRoutes(r, chat.NewHandler(svc.Chat), requireUser, limit(60, time.Minute, middleware.KeyByUser))
	notifications.RegisterRoutes(r, notifications.NewHandler(svc.Notifications), requireUser)
	moderation.RegisterRoutes(r, moderation.NewHandler(svc.Moderation), requireUser, limit(20, time.Hour, middleware.KeyByUser))
	return r
}

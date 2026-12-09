package main

import (
	"net/http"
	"strings"
	"time"

	authfeature "example.com/api/internal/features/auth"
	chatfeature "example.com/api/internal/features/chat"
	matchingfeature "example.com/api/internal/features/matching"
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

// RateLimits groups the abuse-protection limits so tests can relax them.
type RateLimits struct {
	Credentials *middleware.RateLimiter
	Recovery    *middleware.RateLimiter
	Uploads     *middleware.RateLimiter
	Swipes      *middleware.RateLimiter
	Messages    *middleware.RateLimiter
	Reports     *middleware.RateLimiter
	Realtime    *middleware.RateLimiter
	Location    *middleware.RateLimiter
}

func DefaultRateLimits() RateLimits {
	return RateLimits{
		Credentials: middleware.NewRateLimiter("credentials", 10, time.Minute),
		Recovery:    middleware.NewRateLimiter("recovery", 5, 15*time.Minute),
		Uploads:     middleware.NewRateLimiter("uploads", 40, time.Hour),
		// Swipe and message limits only stop scripts; they are far above
		// what a person can do and are not a product restriction.
		Swipes:   middleware.NewRateLimiter("swipes", 300, time.Minute),
		Messages: middleware.NewRateLimiter("messages", 60, time.Minute),
		Reports:  middleware.NewRateLimiter("reports", 20, time.Hour),
		Realtime: middleware.NewRateLimiter("realtime", 30, time.Minute),
		// Few location updates per hour: moving one's own position many times
		// would otherwise allow triangulating other members from distances.
		Location: middleware.NewRateLimiter("location", 10, time.Hour),
	}
}

type Deps struct {
	Pool           *pgxpool.Pool
	JWTSecret      []byte
	Store          *storage.LocalStore
	Mailer         mailer.Mailer
	Hub            *realtime.Hub
	Limits         RateLimits
	AllowedOrigins []string
	TrustedProxies []string
}

const maxJSONBodyBytes = 1 << 20

// limitJSONBodies caps request bodies everywhere except photo uploads, which
// enforce their own (larger) limit.
func limitJSONBodies() gin.HandlerFunc {
	return func(c *gin.Context) {
		isUpload := strings.HasPrefix(c.Request.URL.Path, "/photos") &&
			strings.HasPrefix(c.ContentType(), "multipart/form-data")
		if c.Request.Body != nil && !isUpload {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBodyBytes)
		}
		c.Next()
	}
}

func setupRouter(d Deps) (*gin.Engine, error) {
	r := gin.New()
	if err := r.SetTrustedProxies(d.TrustedProxies); err != nil {
		return nil, err
	}
	r.MaxMultipartMemory = photosfeature.MaxUploadBytes + 1<<20
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(d.AllowedOrigins))
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestStart())
	r.Use(middleware.RequestMetrics())
	r.Use(middleware.RequestLogger())
	r.Use(limitJSONBodies())

	signer := storage.NewURLSigner(d.JWTSecret)

	authService := authfeature.NewService(authfeature.NewPGRepository(d.Pool), d.JWTSecret, d.Mailer, d.Store)
	requireUser := middleware.RequireUser(d.JWTSecret, authService.SessionActive)

	profilesService := profilesfeature.NewService(profilesfeature.NewPGRepository(d.Pool), signer)
	notificationsService := notificationsfeature.NewService(notificationsfeature.NewPGRepository(d.Pool), profilesService, d.Hub)
	photosService := photosfeature.NewService(photosfeature.NewPGRepository(d.Pool), d.Store, signer)
	matchingService := matchingfeature.NewService(
		matchingfeature.NewPGRepository(d.Pool), profilesService, matchingfeature.SignalRanker{}, notificationsService, d.Hub,
	)
	chatService := chatfeature.NewService(chatfeature.NewPGRepository(d.Pool), profilesService, notificationsService, d.Hub)
	safetyService := safetyfeature.NewService(safetyfeature.NewPGRepository(d.Pool), d.Hub)

	r.GET("/health", platformhandlers.NewHealthHandler(d.Pool))
	authfeature.RegisterRoutes(r, authfeature.NewHandler(authService), authfeature.RouteGuards{
		RequireUser: requireUser,
		Credentials: d.Limits.Credentials.ByIP(),
		Recovery:    d.Limits.Recovery.ByIP(),
	})
	profilesfeature.RegisterRoutes(r, profilesfeature.NewHandler(profilesService), requireUser, d.Limits.Location.ByUser())
	photosfeature.RegisterRoutes(r, photosfeature.NewHandler(photosService), requireUser, d.Limits.Uploads.ByUser())
	matchingfeature.RegisterRoutes(r, matchingfeature.NewHandler(matchingService), requireUser, d.Limits.Swipes.ByUser())
	chatfeature.RegisterRoutes(r, chatfeature.NewHandler(chatService), requireUser, d.Limits.Messages.ByUser())
	safetyfeature.RegisterRoutes(r, safetyfeature.NewHandler(safetyService), requireUser, d.Limits.Reports.ByUser())
	notificationsfeature.RegisterRoutes(r, notificationsfeature.NewHandler(notificationsService), requireUser)
	realtimefeature.RegisterRoutes(r, realtimefeature.NewHandler(d.Hub, d.JWTSecret, authService.SessionActive), d.Limits.Realtime.ByIP())

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "ressource introuvable", "code": "not_found"})
	})
	return r, nil
}
